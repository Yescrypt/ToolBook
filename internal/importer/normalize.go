// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package importer

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/Yescrypt/ToolBook/internal/model"
)

// normalized is one raw imported command after meaning-level fixes
// (SPEC §14.1.3). fixed lists what was changed; warnings what was dropped
// or is worth a second look.
type normalized struct {
	cmd         model.Command
	fixed       []string
	warnings    []string
	rawCategory string
}

// key aliases, in priority order (SPEC §14.1.3 alias table).
var (
	commandKeys = []string{"command", "cmd", "syntax", "filter", "query", "usage", "code"}
	titleKeys   = []string{"title", "name", "label", "heading"}
	summaryKeys = []string{"summary", "desc", "description", "explanation", "meaning", "what"}
)

var riskAliases = map[string]model.Risk{
	"passive": model.RiskPassive, "low": model.RiskPassive, "safe": model.RiskPassive, "info": model.RiskPassive,
	"informational": model.RiskPassive, "none": model.RiskPassive, "read-only": model.RiskPassive,
	"noisy": model.RiskNoisy, "medium": model.RiskNoisy, "active": model.RiskNoisy, "moderate": model.RiskNoisy,
	"attack": model.RiskAttack, "high": model.RiskAttack, "exploit": model.RiskAttack, "dangerous": model.RiskAttack,
	"critical": model.RiskAttack, "intrusive": model.RiskAttack,
}

var tagAliases = map[string]model.Tag{
	"real": model.TagReal, "beginner": model.TagBeginner, "easy": model.TagBeginner, "basic": model.TagBeginner,
	"noisy": model.TagNoisy, "loud": model.TagNoisy, "stealth": model.TagStealth, "quiet": model.TagStealth,
	"stealthy": model.TagStealth, "silent": model.TagStealth,
}

// placeholderTarget maps a placeholder to the target kind it implies.
var placeholderTarget = map[string]model.TargetKind{
	"IP": model.TargetIP, "CIDR": model.TargetCIDR, "DOMAIN": model.TargetDomain,
	"SUBDOMAIN": model.TargetSubdomain, "URL": model.TargetURL, "FILE": model.TargetFile,
}

func firstString(m map[string]any, keys []string) (string, string) {
	for _, k := range keys {
		if s, ok := m[k].(string); ok && strings.TrimSpace(s) != "" {
			return s, k
		}
	}
	return "", ""
}

func normalizeCommand(m map[string]any, opts Options) normalized {
	var n normalized
	c := &n.cmd

	text, key := firstString(m, commandKeys)
	if key != "" && key != "command" {
		n.fixed = append(n.fixed, fmt.Sprintf("renamed %q to \"command\"", key))
	}
	text, did := cleanCommandText(text)
	if did != "" {
		n.fixed = append(n.fixed, did)
	}
	text, subs := fixPlaceholders(text)
	n.fixed = append(n.fixed, subs...)
	c.Command = text

	// title
	var titleLang model.LangText
	if raw, k := firstAny(m, titleKeys); raw != nil {
		if k != "title" {
			n.fixed = append(n.fixed, fmt.Sprintf("renamed %q to \"title\"", k))
		}
		var note string
		titleLang, note = langValue(raw)
		if note != "" {
			n.fixed = append(n.fixed, "title: "+note)
		}
	}
	c.Title = titleLang

	// explanation
	c.Explanation = normalizeExplanation(m, &n)

	// title fallback from the summary
	if c.Title.IsEmpty() {
		for _, b := range []*model.ExplanationBody{c.Explanation.UZ, c.Explanation.EN} {
			if b != nil && b.Summary != "" {
				t := []rune(b.Summary)
				if len(t) > 80 {
					t = t[:80]
				}
				if b == c.Explanation.UZ {
					c.Title.UZ = string(t)
				} else {
					c.Title.EN = string(t)
				}
				n.fixed = append(n.fixed, "no title: used the start of the summary")
				break
			}
		}
	}

	// risk
	if rs, _ := m["risk"].(string); rs != "" {
		if r, ok := riskAliases[strings.ToLower(strings.TrimSpace(rs))]; ok {
			c.Risk = r
			if string(r) != rs {
				n.fixed = append(n.fixed, fmt.Sprintf("risk %q → %q", rs, r))
			}
		} else {
			n.warnings = append(n.warnings, fmt.Sprintf("unknown risk %q — default used", rs))
		}
	}
	if c.Risk == "" {
		c.Risk = opts.DefaultRisk
	}

	// tags
	for _, t := range stringList(m["tags"]) {
		if tag, ok := tagAliases[strings.ToLower(strings.TrimSpace(t))]; ok {
			c.Tags = appendUniqueTag(c.Tags, tag)
			if string(tag) != t {
				n.fixed = append(n.fixed, fmt.Sprintf("tag %q → %q", t, tag))
			}
		} else {
			n.warnings = append(n.warnings, fmt.Sprintf("unknown tag %q was removed", t))
		}
	}

	// targets: given, else inferred from placeholders
	for _, t := range stringList(m["targets"]) {
		k := model.TargetKind(strings.ToLower(strings.TrimSpace(t)))
		if model.ValidTargetKind(k) {
			c.Targets = appendUniqueTarget(c.Targets, k)
		} else {
			n.warnings = append(n.warnings, fmt.Sprintf("unknown target %q was removed", t))
		}
	}
	if len(c.Targets) == 0 {
		for _, tok := range model.PlaceholderPattern.FindAllString(c.Command, -1) {
			if k, ok := placeholderTarget[strings.Trim(tok, "{}")]; ok {
				c.Targets = appendUniqueTarget(c.Targets, k)
			}
		}
		if len(c.Targets) > 0 {
			n.fixed = append(n.fixed, "targets detected from the placeholders")
		}
	}
	for _, o := range stringList(m["os"]) {
		if k := model.OS(strings.ToLower(o)); model.ValidOS(k) {
			c.OS = append(c.OS, k)
		}
	}

	// category
	rawCat, _ := m["category"].(string)
	n.rawCategory = strings.TrimSpace(rawCat)
	if n.rawCategory == "" {
		c.Category = opts.DefaultCategory
	} else {
		c.Category = slugify(n.rawCategory)
		if c.Category != n.rawCategory {
			n.fixed = append(n.fixed, fmt.Sprintf("category %q → slug %q", n.rawCategory, c.Category))
		}
	}
	if c.Category == "" {
		c.Category = opts.DefaultCategory
	}
	return n
}

func firstAny(m map[string]any, keys []string) (any, string) {
	for _, k := range keys {
		if v, ok := m[k]; ok && v != nil {
			return v, k
		}
	}
	return nil, ""
}

func appendUniqueTag(s []model.Tag, t model.Tag) []model.Tag {
	for _, x := range s {
		if x == t {
			return s
		}
	}
	return append(s, t)
}

func appendUniqueTarget(s []model.TargetKind, t model.TargetKind) []model.TargetKind {
	for _, x := range s {
		if x == t {
			return s
		}
	}
	return append(s, t)
}

func stringList(v any) []string {
	switch x := v.(type) {
	case []any:
		var out []string
		for _, e := range x {
			if s, ok := e.(string); ok {
				out = append(out, s)
			}
		}
		return out
	case string:
		if x == "" {
			return nil
		}
		return strings.Split(x, ",")
	}
	return nil
}

var promptPrefix = regexp.MustCompile(`^(?:[$#>]\s+|[•\-*]\s+)`)

// cleanCommandText trims whitespace, a "$ " prompt prefix and bullet marks.
func cleanCommandText(s string) (string, string) {
	t := strings.TrimSpace(s)
	changed := t != s
	if loc := promptPrefix.FindStringIndex(t); loc != nil && !strings.HasPrefix(t, "--") {
		t = strings.TrimSpace(t[loc[1]:])
		return t, "removed a leading prompt/bullet mark"
	}
	if changed {
		return t, ""
	}
	return t, ""
}

var allowedNames = func() []string {
	var out []string
	for tok := range model.AllowedPlaceholders {
		out = append(out, strings.Trim(tok, "{}"))
	}
	sort.Slice(out, func(i, j int) bool { return len(out[i]) > len(out[j]) })
	return out
}()

// $NAME is only rewritten for target-like names — $USER and friends are
// ordinary shell variables.
var dollarSafe = map[string]bool{"IP": true, "CIDR": true, "DOMAIN": true, "SUBDOMAIN": true, "URL": true}

// fixPlaceholders rewrites {IP}, <IP>, $IP, [ip] and {{ ip }} to {{IP}}.
func fixPlaceholders(s string) (string, []string) {
	var notes []string
	for _, name := range allowedNames {
		canon := "{{" + name + "}}"
		patterns := []*regexp.Regexp{
			regexp.MustCompile(`\{\{\s*(?i:` + name + `)\s*\}\}`),
			regexp.MustCompile(`(^|[^{])\{(?i:` + name + `)\}($|[^}])`),
			regexp.MustCompile(`<(?i:` + name + `)>`),
			regexp.MustCompile(`\[(?i:` + name + `)\]`),
		}
		if dollarSafe[name] {
			patterns = append(patterns, regexp.MustCompile(`\$`+name+`\b`))
		}
		for i, re := range patterns {
			if i == 1 {
				for re.MatchString(s) {
					s = re.ReplaceAllString(s, "${1}"+canon+"${2}")
					notes = append(notes, fmt.Sprintf("placeholder {%s} → %s", name, canon))
				}
				continue
			}
			if re.MatchString(s) {
				if loc := re.FindString(s); loc != canon {
					notes = append(notes, fmt.Sprintf("placeholder %s → %s", loc, canon))
				}
				s = re.ReplaceAllString(s, canon)
			}
		}
	}
	return s, dedupe(notes)
}

func dedupe(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// langValue turns a string or {uz,en} object into a LangText; a plain
// string gets a language guess.
func langValue(v any) (model.LangText, string) {
	switch x := v.(type) {
	case string:
		lang := detectLang(x)
		if lang == "uz" {
			return model.LangText{UZ: strings.TrimSpace(x)}, "language not given: detected Uzbek"
		}
		return model.LangText{EN: strings.TrimSpace(x)}, "language not given: assumed English"
	case map[string]any:
		return toLangText(x, ""), ""
	}
	return model.LangText{}, ""
}

func toLangText(v any, _ string) model.LangText {
	m, ok := v.(map[string]any)
	if !ok {
		if s, ok := v.(string); ok {
			t, _ := langValue(s)
			return t
		}
		return model.LangText{}
	}
	uz, _ := m["uz"].(string)
	en, _ := m["en"].(string)
	return model.LangText{UZ: strings.TrimSpace(uz), EN: strings.TrimSpace(en)}
}

var uzWords = map[string]bool{
	"va": true, "uchun": true, "bilan": true, "qilish": true, "ni": true, "ning": true, "dagi": true, "lar": true,
	"ko'rsatadi": true, "topadi": true, "orqali": true, "yoki": true, "bu": true, "har": true, "barcha": true,
	"qiladi": true, "boshqa": true, "faqat": true, "ham": true, "kerak": true, "uchun,": true, "da": true,
}

// detectLang guesses Uzbek (Latin) vs English from word and letter clues.
func detectLang(s string) string {
	l := strings.ToLower(strings.NewReplacer("‘", "'", "’", "'", "ʻ", "'", "`", "'").Replace(s))
	score := strings.Count(l, "o'") + strings.Count(l, "g'") + strings.Count(l, "sh") + strings.Count(l, "ch")
	for _, w := range strings.Fields(l) {
		if uzWords[strings.Trim(w, ".,;:!?()")] {
			score += 2
		}
	}
	if score >= 2 {
		return "uz"
	}
	return "en"
}

func normalizeExplanation(m map[string]any, n *normalized) model.Explanation {
	var ex model.Explanation
	if raw, ok := m["explanation"].(map[string]any); ok {
		if b := bodyFrom(raw["uz"]); b != nil {
			ex.UZ = b
		}
		if b := bodyFrom(raw["en"]); b != nil {
			ex.EN = b
		}
		if ex.UZ != nil || ex.EN != nil {
			return ex
		}
	}
	raw, key := firstAny(m, summaryKeys)
	if raw == nil {
		return ex
	}
	if key != "explanation" {
		n.fixed = append(n.fixed, fmt.Sprintf("renamed %q to explanation summary", key))
	}
	var lt model.LangText
	var note string
	if obj, ok := raw.(map[string]any); ok {
		lt = toLangText(obj, "")
	} else {
		lt, note = langValue(raw)
	}
	if note != "" {
		n.fixed = append(n.fixed, "summary: "+note)
	}
	if lt.UZ != "" {
		ex.UZ = &model.ExplanationBody{Summary: lt.UZ}
	}
	if lt.EN != "" {
		ex.EN = &model.ExplanationBody{Summary: lt.EN}
	}
	// flat example/notes belong to whichever language the summary landed in
	target := ex.EN
	if target == nil {
		target = ex.UZ
	}
	if target != nil {
		if s, _ := m["example"].(string); s != "" {
			target.Example = s
		}
		if s, _ := m["notes"].(string); s != "" {
			target.Notes = s
		}
	}
	return ex
}

func bodyFrom(v any) *model.ExplanationBody {
	switch x := v.(type) {
	case string:
		if strings.TrimSpace(x) == "" {
			return nil
		}
		return &model.ExplanationBody{Summary: strings.TrimSpace(x)}
	case map[string]any:
		b := &model.ExplanationBody{}
		b.Summary, _ = firstString(x, summaryKeys)
		b.Example, _ = x["example"].(string)
		b.Notes, _ = x["notes"].(string)
		switch f := x["flags"].(type) {
		case []any:
			for _, e := range f {
				if fm, ok := e.(map[string]any); ok {
					flag, _ := fm["flag"].(string)
					desc, _ := firstString(fm, []string{"desc", "description", "meaning"})
					if flag != "" {
						b.Flags = append(b.Flags, model.Flag{Flag: flag, Desc: desc})
					}
				}
			}
		case map[string]any:
			keys := make([]string, 0, len(f))
			for k := range f {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				d, _ := f[k].(string)
				b.Flags = append(b.Flags, model.Flag{Flag: k, Desc: d})
			}
		}
		if b.Summary == "" && b.Example == "" && b.Notes == "" && len(b.Flags) == 0 {
			return nil
		}
		return b
	}
	return nil
}
