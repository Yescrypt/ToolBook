// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package validate

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/oklog/ulid/v2"

	"github.com/Yescrypt/ToolBook/internal/model"
)

// Options carries the shared, loaded-once inputs every file is checked
// against (SPEC §15.3).
type Options struct {
	// AllowedDomains is ci/allowed-domains.txt, lower-cased.
	AllowedDomains map[string]bool
	// Forbidden is ci/forbidden-patterns.txt, compiled.
	Forbidden []ForbiddenPattern
	// KnownCommands maps every command ID seen across data/tools/*.json to
	// its risk, for workflow step references (E_WORKFLOW_REF) and the
	// workflow risk-ordering rule. Built by the caller after validating
	// all tool files — see Dir.
	KnownCommands map[string]model.Risk
}

// maxFileSize triggers W_FILE_SIZE (SPEC §6.3 "20 MB dan oshsa").
const maxFileSize = 20 * 1024 * 1024

// ValidateToolFile validates one data/tools/<slug>.json file in isolation:
// JSON Schema (E_SCHEMA) plus every per-file business rule. filename is the
// base name, e.g. "nmap.json" (for E_SLUG_FILE). Cross-file checks (global
// ID uniqueness, workflow references) are the caller's job — see Dir.
func ValidateToolFile(filename string, raw []byte, opts Options) (*model.ToolFile, []Finding) {
	var findings []Finding

	if len(raw) > maxFileSize {
		findings = append(findings, newFinding(filename, "/", WFileSize,
			"fayl %d bayt, 20 MB limitidan katta", len(raw)))
	}

	var generic any
	if err := json.Unmarshal(raw, &generic); err != nil {
		findings = append(findings, newFinding(filename, "/", ESchema, "JSON parse qilinmadi: %s", err))
		return nil, findings
	}
	findings = append(findings, validateSchema(toolSchema, generic, filename)...)

	var file model.ToolFile
	if err := json.Unmarshal(raw, &file); err != nil {
		findings = append(findings, newFinding(filename, "/", ESchema, "struktura mos emas: %s", err))
		return nil, findings
	}

	expectedSlug := strings.TrimSuffix(filename, ".json")
	if file.Tool.Slug != "" && file.Tool.Slug != expectedSlug {
		findings = append(findings, newFinding(filename, "/tool/slug", ESlugFile,
			"tool.slug (%q) fayl nomiga (%q) teng emas", file.Tool.Slug, expectedSlug))
	}

	findings = append(findings, validateSections(filename, file.Tool)...)
	findings = append(findings, validateCategories(filename, file.Categories)...)

	catSlugs := map[string]bool{}
	for _, c := range file.Categories {
		catSlugs[c.Slug] = true
	}

	opts = withOwnHosts(opts, file.Tool)
	seenNormHash := map[string]string{}  // norm_hash -> first command id
	seenTokenHash := map[string]string{} // sorted-token hash -> first command id

	for i, cmd := range file.Commands {
		ptr := fmt.Sprintf("/commands/%d", i)
		findings = append(findings, validateCommand(filename, ptr, cmd, catSlugs, opts)...)

		normHash := NormHash(cmd.Command)
		if firstID, dup := seenNormHash[normHash]; dup {
			findings = append(findings, newFinding(filename, ptr, EDuplicate,
				"buyruq %q bilan bir xil (norm_hash mos keladi)", firstID))
		} else {
			seenNormHash[normHash] = cmd.ID
		}

		tokenHash := SortedTokenHash(cmd.Command)
		if firstID, dup := seenTokenHash[tokenHash]; dup && firstID != cmd.ID {
			findings = append(findings, newFinding(filename, ptr, WNearDup,
				"buyruq %q ga juda o'xshash (flaglar tartibi boshqacha)", firstID))
		} else {
			seenTokenHash[tokenHash] = cmd.ID
		}
	}

	return &file, findings
}

func validateSections(filename string, tool model.Tool) []Finding {
	var findings []Finding
	if tool.Section != "" && !model.ValidSection(tool.Section) {
		findings = append(findings, newFinding(filename, "/tool/section", ESection, "noma'lum section: %q", tool.Section))
	}
	for i, extra := range tool.ExtraSections {
		ptr := fmt.Sprintf("/tool/extra_sections/%d", i)
		if !model.ValidSection(extra) {
			findings = append(findings, newFinding(filename, ptr, ESection, "noma'lum section: %q", extra))
		} else if extra == tool.Section {
			findings = append(findings, newFinding(filename, ptr, ESection, "extra_sections ichida asosiy section (%q) takrorlangan", extra))
		}
	}
	return findings
}

func validateCategories(filename string, categories []model.Category) []Finding {
	var findings []Finding
	seen := map[string]bool{}
	for i, c := range categories {
		ptr := fmt.Sprintf("/categories/%d", i)
		if seen[c.Slug] {
			findings = append(findings, newFinding(filename, ptr, ECategory, "kategoriya %q takrorlangan", c.Slug))
		}
		seen[c.Slug] = true
	}
	return findings
}

func validateCommand(filename, ptr string, cmd model.Command, catSlugs map[string]bool, opts Options) []Finding {
	var findings []Finding

	if cmd.ID != "" {
		if _, err := ulid.ParseStrict(cmd.ID); err != nil {
			findings = append(findings, newFinding(filename, ptr+"/id", EID, "ULID noto'g'ri: %s", err))
		}
	}

	if cmd.Category != "" && !catSlugs[cmd.Category] {
		findings = append(findings, newFinding(filename, ptr+"/category", ECategory, "kategoriya %q mavjud emas", cmd.Category))
	}

	if cmd.Risk != "" && !model.ValidRisk(cmd.Risk) {
		findings = append(findings, newFinding(filename, ptr+"/risk", ESchema, "noma'lum risk: %q", cmd.Risk))
	}

	titleEmpty := cmd.Title.IsEmpty()
	explEmpty := cmd.Explanation.UZ == nil && cmd.Explanation.EN == nil
	if titleEmpty || explEmpty {
		findings = append(findings, newFinding(filename, ptr, EDescription,
			"sarlavha yoki tushuntirish hech qaysi tilda yo'q"))
	} else {
		if cmd.Title.UZ == "" || cmd.Title.EN == "" {
			findings = append(findings, newFinding(filename, ptr+"/title", WTranslation, "sarlavha faqat bitta tilda bor"))
		}
		if cmd.Explanation.UZ == nil || cmd.Explanation.EN == nil {
			findings = append(findings, newFinding(filename, ptr+"/explanation", WTranslation, "tushuntirish faqat bitta tilda bor"))
		}
	}

	for _, text := range allTextOf(cmd) {
		if !model.PlaceholderPattern.MatchString(text) {
			continue
		}
		for _, token := range model.PlaceholderPattern.FindAllString(text, -1) {
			if !model.AllowedPlaceholders[token] {
				findings = append(findings, newFinding(filename, ptr+"/command", EPlaceholder, "noma'lum placeholder: %s", token))
			}
		}
	}

	for _, text := range allTextOf(cmd) {
		for _, ip := range FindDisallowedIPs(text) {
			findings = append(findings, newFinding(filename, ptr, ERealIP, "ruxsat etilmagan IP: %s", ip))
		}
		for _, domain := range FindDisallowedDomains(text, opts.AllowedDomains) {
			findings = append(findings, newFinding(filename, ptr, ERealDomain, "ruxsat etilmagan domen: %s", domain))
		}
		for _, secret := range FindSecrets(text) {
			findings = append(findings, newFinding(filename, ptr, ESecret, "maxfiy ma'lumotga o'xshash qiymat topildi: %s", redact(secret)))
		}
		if fp := FindForbidden(text, opts.Forbidden); fp != nil {
			findings = append(findings, newFinding(filename, ptr, EForbidden,
				"bu buyruq xavfli yoki zararli deb belgilangan (%s); agar o'quv maqsadida kerak bo'lsa, issue oching", fp.Comment))
		}
		if ContainsHTML(text) {
			findings = append(findings, newFinding(filename, ptr, EHTML, "matnda HTML teg yoki javascript: havola bor"))
		}
	}

	if len(cmd.Command) > 4000 {
		findings = append(findings, newFinding(filename, ptr+"/command", ELength, "buyruq 4000 belgidan uzun"))
	}

	return findings
}

// allTextOf collects every free-text field of a command that user-authored
// prose or shell text can appear in, for the IP/domain/secret/forbidden/HTML
// scans (SPEC §15.3 applies them to "buyruq, misol va eslatmalar").
func allTextOf(cmd model.Command) []string {
	texts := []string{cmd.Command, cmd.Title.UZ, cmd.Title.EN}
	for _, body := range []*model.ExplanationBody{cmd.Explanation.UZ, cmd.Explanation.EN} {
		if body == nil {
			continue
		}
		texts = append(texts, body.Summary, body.Example, body.Notes)
		for _, f := range body.Flags {
			texts = append(texts, f.Flag, f.Desc)
		}
	}
	return texts
}

// redact keeps a secret finding's message useful without echoing the full
// value into logs/CI output.
func redact(secret string) string {
	if len(secret) <= 8 {
		return strings.Repeat("*", len(secret))
	}
	return secret[:4] + strings.Repeat("*", len(secret)-8) + secret[len(secret)-4:]
}

// ValidateCommand runs every per-command business rule (description,
// placeholder, real IP/domain/secret/forbidden/HTML, length — everything
// rules_tool.go checks per command except the file-level duplicate scan,
// which needs sibling commands) against a single command. The live API's
// POST/PATCH command handlers call this before writing to the store, so a
// submission through the app is held to the same bar as a data/ PR.
// pointer is a JSON-pointer-ish label for the Finding (e.g. the command's
// id, or "/command" for a not-yet-saved one).
func ValidateCommand(pointer string, cmd model.Command, catSlugs map[string]bool, opts Options) []Finding {
	return validateCommand("api", pointer, cmd, catSlugs, opts)
}

// ValidateToolMeta runs the tool-level section rules against a single
// tool (SPEC §6.1) for the live API's POST/PATCH tool handlers. It does
// not check slug-vs-filename (there is no file) or categories (checked
// separately via ValidateCategory).
func ValidateToolMeta(tool model.Tool) []Finding {
	return append(validateSections("api", tool), validateToolFields("api", tool)...)
}

// validateToolFields mirrors the tool JSON Schema rules the editors could
// otherwise break (https-only links, non-empty install rows), so the app
// refuses them on save instead of failing later in the sync/CI check.
func validateToolFields(filename string, tool model.Tool) []Finding {
	var out []Finding
	for ptr, link := range map[string]string{"/tool/homepage": tool.Homepage, "/tool/repo": tool.Repo} {
		if link != "" && !strings.HasPrefix(link, "https://") {
			out = append(out, newFinding(filename, ptr, ESchema, "havola https:// bilan boshlanishi kerak: %s", link))
		}
	}
	for i, in := range tool.Install {
		if strings.TrimSpace(string(in.Method)) == "" {
			out = append(out, newFinding(filename, fmt.Sprintf("/tool/install/%d/method", i), ESchema, "o'rnatish usuli bo'sh"))
		}
		if strings.TrimSpace(in.Command) == "" {
			out = append(out, newFinding(filename, fmt.Sprintf("/tool/install/%d/command", i), ESchema, "o'rnatish buyrug'i bo'sh"))
		}
	}
	return out
}

// ValidateCategory checks one category for duplication against the
// tool's existing category slugs (SPEC §15.3 E_CATEGORY), for the live
// API's POST /tools/{slug}/categories handler. existingSlugs must not
// already contain cat.Slug when adding a new category.
func ValidateCategory(cat model.Category, existingSlugs map[string]bool) []Finding {
	if existingSlugs[cat.Slug] {
		return []Finding{newFinding("api", "/category", ECategory, "kategoriya %q allaqachon mavjud", cat.Slug)}
	}
	return nil
}

// withOwnHosts adds the tool's own homepage/repo host to the allowed domains,
// as ci/allowed-domains.txt promises: a web service's commands may open its
// own site. The caller's map is not modified.
func withOwnHosts(opts Options, tool model.Tool) Options {
	extra := make(map[string]bool, len(opts.AllowedDomains)+2)
	for d := range opts.AllowedDomains {
		extra[d] = true
	}
	for _, link := range []string{tool.Homepage, tool.Repo} {
		if u, err := url.Parse(link); err == nil && u.Hostname() != "" {
			extra[strings.ToLower(u.Hostname())] = true
		}
	}
	opts.AllowedDomains = extra
	return opts
}
