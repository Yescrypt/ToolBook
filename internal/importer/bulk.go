// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package importer

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/Yescrypt/ToolBook/internal/importer/repair"
	"github.com/Yescrypt/ToolBook/internal/model"
	"github.com/Yescrypt/ToolBook/internal/store"
	"github.com/Yescrypt/ToolBook/internal/validate"
)

// MaxItems is the most commands one import may hold (SPEC §14.1.1).
const MaxItems = 5000

// Status of one previewed command (SPEC §14.1.5).
const (
	StatusValid     = "valid"
	StatusFixed     = "fixed"
	StatusDuplicate = "duplicate"
	StatusWarning   = "warning"
	StatusError     = "error"
)

// Options are the choices made in the UI next to the pasted text.
type Options struct {
	Tool            string     // target tool slug (overrides the bundle's)
	DefaultCategory string     // used for commands without a category
	DefaultRisk     model.Risk // used for commands without a risk
}

// Item is one command in the preview.
type Item struct {
	Index       int           `json:"index"`
	Status      string        `json:"status"`
	Command     model.Command `json:"command"`
	Reasons     []string      `json:"reasons"`
	DuplicateOf string        `json:"duplicate_of,omitempty"`
}

// Summary counts items per status.
type Summary struct {
	Total     int `json:"total"`
	Valid     int `json:"valid"`
	Fixed     int `json:"fixed"`
	Duplicate int `json:"duplicate"`
	Warning   int `json:"warning"`
	Error     int `json:"error"`
}

// Parsed is the result of Parse — nothing has been saved.
type Parsed struct {
	Format        string           `json:"format"` // tool_file | bundle | array
	RepairedText  string           `json:"repaired_text"`
	Fixes         []repair.Fix     `json:"fixes"`
	Tool          string           `json:"tool"`
	ToolExists    bool             `json:"tool_exists"`
	ToolInfo      *model.Tool      `json:"tool_info,omitempty"`
	NewCategories []model.Category `json:"new_categories"`
	Items         []Item           `json:"items"`
	Summary       Summary          `json:"summary"`
}

// ParseError is a user-facing parse failure.
type ParseError struct {
	Msg     string
	Line    int
	Col     int
	Context string
}

func (e *ParseError) Error() string { return e.Msg }

func repairErr(err error) error {
	var re *repair.Error
	if errors.As(err, &re) {
		return &ParseError{Msg: re.Msg, Line: re.Line, Col: re.Col, Context: re.Context}
	}
	return &ParseError{Msg: err.Error()}
}

// Format repairs and pretty-prints text without validating anything
// (SPEC §14.1.4 "Formatlash").
func Format(text string) (formatted string, fixes []repair.Fix, err error) {
	res, err := repair.Repair(text)
	if err != nil {
		return "", nil, repairErr(err)
	}
	out, err := prettyJSON(res.JSON)
	if err != nil {
		return "", nil, &ParseError{Msg: err.Error()}
	}
	return out, res.Fixes, nil
}

// prettyJSON indents raw JSON, keeping the key order it already has.
func prettyJSON(raw []byte) (string, error) {
	var b bytes.Buffer
	if err := json.Indent(&b, raw, "", "  "); err != nil {
		return "", err
	}
	b.WriteByte('\n')
	return b.String(), nil
}

// Parse repairs text, detects its format, normalizes every command and
// validates it against the store. It never writes.
func Parse(ctx context.Context, st *store.Store, text string, opts Options) (*Parsed, error) {
	res, err := repair.Repair(text)
	if err != nil {
		return nil, repairErr(err)
	}
	var root any
	dec := json.NewDecoder(strings.NewReader(string(res.JSON)))
	if err := dec.Decode(&root); err != nil {
		return nil, &ParseError{Msg: err.Error()}
	}

	// The user only brings JSON: anything it leaves out is decided here.
	if opts.DefaultCategory == "" {
		opts.DefaultCategory = "general"
	}
	if opts.DefaultRisk == "" {
		opts.DefaultRisk = model.RiskNoisy
	}
	out := &Parsed{Fixes: res.Fixes, Tool: opts.Tool}
	var rawCmds []any
	var rawCats []any
	switch v := root.(type) {
	case []any:
		out.Format = "array"
		rawCmds = v
	case map[string]any:
		if _, ok := v["toolbook_import"]; ok {
			out.Format = "bundle"
		} else if _, ok := v["tool"].(map[string]any); ok {
			out.Format = "tool_file"
		} else {
			out.Format = "bundle"
		}
		rawCmds, _ = v["commands"].([]any)
		rawCats, _ = v["categories"].([]any)
		if rawCmds == nil {
			return nil, &ParseError{Msg: `no "commands" array found in the JSON object`}
		}
		out.absorbToolMeta(v, opts)
	default:
		return nil, &ParseError{Msg: "the JSON must be an object or an array of commands"}
	}
	if len(rawCmds) > MaxItems {
		return nil, &ParseError{Msg: fmt.Sprintf("too many commands (%d); the limit per import is %d", len(rawCmds), MaxItems)}
	}
	if out.Tool == "" {
		out.Tool = opts.Tool
	}
	if out.Tool == "" {
		out.Tool = inferToolSlug(rawCmds)
	}
	if opts.Tool != "" {
		out.Tool = opts.Tool
	}
	if out.Tool != "" {
		ok, err := st.ActiveToolExists(ctx, out.Tool)
		if err != nil {
			return nil, err
		}
		out.ToolExists = ok
	}

	known := map[string]bool{}
	if out.ToolExists {
		known, err = st.CategorySlugsForTool(ctx, out.Tool)
		if err != nil {
			return nil, err
		}
	}
	catNames := bundleCategoryNames(rawCats)
	validatorOpts, err := validate.DefaultOptions()
	if err != nil {
		return nil, err
	}

	newCats := map[string]model.Category{}
	var newCatOrder []string
	seenHash := map[string]int{}
	for i, rc := range rawCmds {
		it := Item{Index: i, Status: StatusValid}
		m, ok := rc.(map[string]any)
		if !ok {
			it.Status = StatusError
			it.Reasons = []string{"this entry is not an object"}
			out.Items = append(out.Items, it)
			continue
		}
		n := normalizeCommand(m, opts)
		it.Command, it.Reasons = n.cmd, n.fixed
		warn := n.warnings

		// category: unknown slugs become suggested new categories
		slug := it.Command.Category
		if slug != "" && !known[slug] {
			if _, seen := newCats[slug]; !seen {
				name := catNames[slug]
				if name.IsEmpty() {
					name = model.LangText{EN: n.rawCategory}
					if n.rawCategory == "" || n.rawCategory == slug {
						name = model.LangText{EN: titleFromSlug(slug)}
					}
				}
				newCats[slug] = model.Category{Slug: slug, Order: (len(newCats) + 1) * 10, Name: name}
				newCatOrder = append(newCatOrder, slug)
			}
		}

		catSet := map[string]bool{}
		for k := range known {
			catSet[k] = true
		}
		for k := range newCats {
			catSet[k] = true
		}
		var errs []string
		if it.Command.Command == "" {
			errs = append(errs, `no command text (expected "command", or an alias like "cmd"/"syntax"/"filter")`)
		}
		if it.Command.Category == "" {
			errs = append(errs, "no category — pick a default category")
		}
		if it.Command.Risk == "" {
			errs = append(errs, "no risk — pick a default risk")
		}
		if len(errs) == 0 {
			for _, f := range validate.ValidateCommand("", it.Command, catSet, validatorOpts) {
				switch f.Severity {
				case validate.SeverityError:
					errs = append(errs, fmt.Sprintf("%s: %s", f.Code, f.Message))
				case validate.SeverityWarn:
					warn = append(warn, fmt.Sprintf("%s: %s", f.Code, f.Message))
				default:
					if f.Code == validate.WTranslation {
						warn = append(warn, "only one language provided")
					}
				}
			}
		}
		switch {
		case len(errs) > 0:
			it.Status = StatusError
			it.Reasons = append(errs, it.Reasons...)
		default:
			hash := validate.NormHash(it.Command.Command)
			if prev, dup := seenHash[hash]; dup {
				it.Status = StatusDuplicate
				it.Reasons = append(it.Reasons, fmt.Sprintf("same command as #%d in this import", prev+1))
			} else if out.ToolExists {
				id, err := st.DuplicateID(ctx, out.Tool, it.Command.Command, "")
				if err != nil {
					return nil, err
				}
				if id != "" {
					it.Status, it.DuplicateOf = StatusDuplicate, id
					it.Reasons = append(it.Reasons, "already in this tool")
				}
			}
			seenHash[hash] = i
			if it.Status == StatusValid {
				switch {
				case len(warn) > 0:
					it.Status = StatusWarning
				case len(it.Reasons) > 0:
					it.Status = StatusFixed
				}
			}
			it.Reasons = append(it.Reasons, warn...)
		}
		if it.Reasons == nil {
			it.Reasons = []string{}
		}
		out.Items = append(out.Items, it)
	}
	for _, s := range newCatOrder {
		out.NewCategories = append(out.NewCategories, newCats[s])
	}
	if out.NewCategories == nil {
		out.NewCategories = []model.Category{}
	}
	for _, it := range out.Items {
		out.Summary.Total++
		switch it.Status {
		case StatusValid:
			out.Summary.Valid++
		case StatusFixed:
			out.Summary.Fixed++
		case StatusDuplicate:
			out.Summary.Duplicate++
		case StatusWarning:
			out.Summary.Warning++
		case StatusError:
			out.Summary.Error++
		}
	}
	pretty, _, _ := Format(string(res.JSON))
	out.RepairedText = pretty
	if !out.ToolExists && out.Tool != "" {
		if out.ToolInfo == nil {
			out.ToolInfo = &model.Tool{Slug: out.Tool}
		}
		if strings.TrimSpace(out.ToolInfo.Name) == "" {
			out.ToolInfo.Name = titleFromSlug(out.Tool)
		}
		if !model.ValidSection(out.ToolInfo.Section) {
			out.ToolInfo.Section = guessSection(out.Tool, out.Items)
		}
	}
	if out.Items == nil {
		out.Items = []Item{}
	}
	if out.Fixes == nil {
		out.Fixes = []repair.Fix{}
	}
	return out, nil
}

func (p *Parsed) absorbToolMeta(v map[string]any, opts Options) {
	switch t := v["tool"].(type) {
	case string:
		p.Tool = t
	case map[string]any: // full tool file
		var tool model.Tool
		raw, _ := json.Marshal(t)
		_ = json.Unmarshal(raw, &tool)
		p.Tool = tool.Slug
		p.ToolInfo = &tool
	}
	if info, ok := v["tool_info"].(map[string]any); ok && p.ToolInfo == nil {
		var tool model.Tool
		raw, _ := json.Marshal(info)
		_ = json.Unmarshal(raw, &tool)
		tool.Slug = p.Tool
		p.ToolInfo = &tool
	}
}

func bundleCategoryNames(raw []any) map[string]model.LangText {
	out := map[string]model.LangText{}
	for _, rc := range raw {
		m, ok := rc.(map[string]any)
		if !ok {
			continue
		}
		slug, _ := m["slug"].(string)
		if slug == "" {
			continue
		}
		out[slugify(slug)] = toLangText(m["name"], "")
	}
	return out
}

var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.NewReplacer("'", "", "’", "", "ʻ", "", "‘", "").Replace(s)
	s = nonSlug.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}

func titleFromSlug(slug string) string {
	w := strings.Split(slug, "-")
	for i := range w {
		if w[i] != "" {
			w[i] = strings.ToUpper(w[i][:1]) + w[i][1:]
		}
	}
	return strings.Join(w, " ")
}

// CommitRequest is what the UI sends back after the preview.
type CommitRequest struct {
	Tool        string           `json:"tool"`
	ToolInfo    *model.Tool      `json:"tool_info"`
	Categories  []model.Category `json:"categories"`
	Items       []model.Command  `json:"items"`
	OnDuplicate string           `json:"on_duplicate"` // skip | overwrite
	Author      string           `json:"-"`
}

// CommitResult is the import report.
type CommitResult struct {
	Added       int            `json:"added"`
	Overwritten int            `json:"overwritten"`
	Skipped     int            `json:"skipped"`
	Errors      []CommitProbem `json:"errors"`
	Tool        string         `json:"tool"`
}

// CommitProbem is one rejected item.
type CommitProbem struct {
	Index   int    `json:"index"`
	Message string `json:"message"`
}

var slugRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)

// Commit re-validates everything server-side (never trusting the preview)
// and writes the accepted commands in one transaction.
func Commit(ctx context.Context, st *store.Store, req CommitRequest) (*CommitResult, error) {
	res := &CommitResult{Tool: req.Tool, Errors: []CommitProbem{}}
	if !slugRe.MatchString(req.Tool) {
		return nil, &ParseError{Msg: "invalid tool slug"}
	}
	if len(req.Items) > MaxItems {
		return nil, &ParseError{Msg: fmt.Sprintf("too many commands; the limit per import is %d", MaxItems)}
	}
	exists, err := st.ActiveToolExists(ctx, req.Tool)
	if err != nil {
		return nil, err
	}
	batch := store.ImportBatch{ToolSlug: req.Tool}
	var cats map[string]bool
	if exists {
		if cats, err = st.CategorySlugsForTool(ctx, req.Tool); err != nil {
			return nil, err
		}
	} else {
		info := req.ToolInfo
		if info == nil || strings.TrimSpace(info.Name) == "" || !model.ValidSection(info.Section) {
			return nil, &ParseError{Msg: "this tool does not exist yet: provide its name and a valid section"}
		}
		t := SanitizeTool(model.ToolFile{Tool: *info}).Tool
		t.Slug = req.Tool
		if t.OS == nil {
			t.OS = []model.OS{}
		}
		if fs := validate.ValidateToolMeta(t); hasErr(fs) {
			return nil, &ParseError{Msg: fmt.Sprintf("tool: %s", fs[0].Message)}
		}
		batch.NewTool = &t
		cats = map[string]bool{}
	}
	for _, c := range SanitizeTool(model.ToolFile{Categories: req.Categories}).Categories {
		if !slugRe.MatchString(c.Slug) {
			continue
		}
		if !cats[c.Slug] {
			batch.Categories = append(batch.Categories, c)
		}
		cats[c.Slug] = true
	}

	opts, err := validate.DefaultOptions()
	if err != nil {
		return nil, err
	}
	clean := SanitizeTool(model.ToolFile{Commands: req.Items}).Commands
	seen := map[string]bool{}
	ts := time.Now().UTC().Format(time.RFC3339)
	for i, c := range clean {
		if msg := checkItem(c, cats, opts); msg != "" {
			res.Errors = append(res.Errors, CommitProbem{Index: i, Message: msg})
			continue
		}
		hash := validate.NormHash(c.Command)
		if seen[hash] {
			res.Skipped++
			continue
		}
		seen[hash] = true
		dupID := ""
		if exists {
			if dupID, err = st.DuplicateID(ctx, req.Tool, c.Command, ""); err != nil {
				return nil, err
			}
		}
		c.Author = sanitizeAuthor(req.Author)
		c.Updated = ts
		if dupID != "" {
			if req.OnDuplicate != "overwrite" {
				res.Skipped++
				continue
			}
			c.ID = dupID
			batch.Overwrite = append(batch.Overwrite, c)
			continue
		}
		id, err := ulid.New(ulid.Timestamp(time.Now()), rand.Reader)
		if err != nil {
			return nil, err
		}
		c.ID, c.Created = id.String(), ts
		batch.Add = append(batch.Add, c)
	}
	if len(batch.Add) == 0 && len(batch.Overwrite) == 0 && batch.NewTool == nil {
		return res, nil
	}
	r, err := st.ImportBatch(ctx, batch)
	if err != nil {
		return nil, err
	}
	res.Added, res.Overwritten = r.Added, r.Overwritten
	return res, nil
}

func sanitizeAuthor(a string) string {
	a = strings.TrimSpace(a)
	if a == "" {
		return "local"
	}
	return a
}

func hasErr(fs []validate.Finding) bool {
	for _, f := range fs {
		if f.Severity == validate.SeverityError {
			return true
		}
	}
	return false
}

// checkItem is the server-side gate every committed command passes.
func checkItem(c model.Command, cats map[string]bool, opts validate.Options) string {
	if strings.TrimSpace(c.Command) == "" {
		return "no command text"
	}
	if !cats[c.Category] {
		return fmt.Sprintf("category %q does not exist", c.Category)
	}
	if !model.ValidRisk(c.Risk) {
		return "risk must be passive, noisy or attack"
	}
	for _, t := range c.Targets {
		if !model.ValidTargetKind(t) {
			return "unknown target " + string(t)
		}
	}
	for _, t := range c.Tags {
		if !model.ValidTag(t) {
			return "unknown tag " + string(t)
		}
	}
	for _, o := range c.OS {
		if !model.ValidOS(o) {
			return "unknown os " + string(o)
		}
	}
	for _, f := range validate.ValidateCommand("", c, cats, opts) {
		if f.Severity == validate.SeverityError {
			return fmt.Sprintf("%s: %s", f.Code, f.Message)
		}
	}
	return ""
}

// inferToolSlug takes the program name (first word) of the first command.
func inferToolSlug(raw []any) string {
	for _, rc := range raw {
		m, _ := rc.(map[string]any)
		v, _ := firstAny(m, []string{"command", "cmd", "syntax", "filter"})
		str, _ := v.(string)
		w := strings.Fields(strings.TrimPrefix(strings.TrimSpace(str), "sudo "))
		if len(w) > 0 {
			if sl := slugify(w[0]); sl != "" && slugRe.MatchString(sl) {
				return sl
			}
		}
	}
	return ""
}

var sectionHints = []struct {
	section string
	words   []string
}{
	{"wireless", []string{"wifi", "wlan", "bluetooth", "aircrack"}},
	{"recon", []string{"subdomain", "dns", "whois", "osint", "recon", "enum", "wayback", "harvest"}},
	{"scanning", []string{"nmap", "masscan", "port", "scan", "syn"}},
	{"web", []string{"http", "web", "ffuf", "gobuster", "dirb", "sqlmap", "xss", "curl", "nikto"}},
	{"exploitation", []string{"exploit", "payload", "shell", "msf", "reverse", "privesc", "hydra", "brute", "hashcat", "john"}},
	{"wordlists", []string{"wordlist", "seclists", "payloads"}},
}

// guessSection picks the closest fixed section from the tool slug and the
// imported commands; "basic" when nothing matches.
func guessSection(slug string, items []Item) string {
	var sb strings.Builder
	sb.WriteString(slug)
	for _, it := range items {
		sb.WriteString(" " + strings.ToLower(it.Command.Command))
	}
	hay := sb.String()
	for _, h := range sectionHints {
		for _, w := range h.words {
			if strings.Contains(hay, w) {
				return h.section
			}
		}
	}
	return "basic"
}
