// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package importer_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Yescrypt/ToolBook/internal/importer"
	"github.com/Yescrypt/ToolBook/internal/model"
	"github.com/Yescrypt/ToolBook/internal/store"
)

func bulkStore(t *testing.T) *store.Store {
	t.Helper()
	s, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func seedTool(t *testing.T, s *store.Store) {
	t.Helper()
	ctx := context.Background()
	if _, err := s.CreateTool(ctx, model.Tool{Slug: "nmap", Name: "Nmap", Section: "scanning", OS: []model.OS{}}); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateCategory(ctx, "nmap", model.Category{Slug: "scan", Order: 10, Name: model.LangText{EN: "Scan"}}); err != nil {
		t.Fatal(err)
	}
}

func TestParseBareArrayWithMessyInput(t *testing.T) {
	s := bulkStore(t)
	seedTool(t, s)
	// markdown fence, single quotes, alias keys, trailing comma, bullet + $ prefix, {IP}
	text := "```json\n[\n {cmd: '$ nmap -sV {IP}', desc: 'Ping scan finds live hosts', risk: 'medium', tags: ['Easy','weird']},\n]\n```"
	p, err := importer.Parse(context.Background(), s, text, importer.Options{Tool: "nmap", DefaultCategory: "scan"})
	if err != nil {
		t.Fatal(err)
	}
	if p.Format != "array" || len(p.Items) != 1 {
		t.Fatalf("format=%s items=%d", p.Format, len(p.Items))
	}
	it := p.Items[0]
	c := it.Command
	if c.Command != "nmap -sV {{IP}}" {
		t.Errorf("command = %q", c.Command)
	}
	if c.Risk != model.RiskNoisy {
		t.Errorf("risk = %q, want noisy", c.Risk)
	}
	if len(c.Tags) != 1 || c.Tags[0] != model.TagBeginner {
		t.Errorf("tags = %v", c.Tags)
	}
	if len(c.Targets) != 1 || c.Targets[0] != model.TargetIP {
		t.Errorf("targets = %v, want [ip]", c.Targets)
	}
	if c.Title.IsEmpty() {
		t.Error("title should fall back to the summary")
	}
	if it.Status != importer.StatusWarning { // unknown tag dropped + single language
		t.Errorf("status = %s reasons=%v", it.Status, it.Reasons)
	}
	if len(p.Fixes) == 0 {
		t.Error("expected repair fixes to be reported")
	}
	if !strings.Contains(strings.Join(it.Reasons, "|"), `unknown tag "weird"`) {
		t.Errorf("reasons = %v", it.Reasons)
	}
}

func TestParseBundleNewToolNewCategory(t *testing.T) {
	s := bulkStore(t)
	text := `{"toolbook_import":1,"tool":"wireshark",
 "tool_info":{"name":"Wireshark","section":"scanning","description":{"en":"packet analyzer"}},
 "categories":[{"slug":"ip-filters","name":{"uz":"IP filtrlar","en":"IP filters"}}],
 "commands":[{"category":"IP Filters","title":{"en":"Host"},"command":"tshark -i eth0","explanation":{"en":{"summary":"s"}},"risk":"passive"}]}`
	p, err := importer.Parse(context.Background(), s, text, importer.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if p.Format != "bundle" || p.Tool != "wireshark" || p.ToolExists || p.ToolInfo == nil || p.ToolInfo.Name != "Wireshark" {
		t.Fatalf("parsed = %+v", p)
	}
	if len(p.NewCategories) != 1 || p.NewCategories[0].Slug != "ip-filters" || p.NewCategories[0].Name.UZ != "IP filtrlar" {
		t.Fatalf("new categories = %+v", p.NewCategories)
	}
	if p.Items[0].Command.Category != "ip-filters" {
		t.Errorf("category = %q", p.Items[0].Command.Category)
	}
}

func TestParseStatuses(t *testing.T) {
	s := bulkStore(t)
	seedTool(t, s)
	ctx := context.Background()
	existing := model.Command{ID: "01JDZ8Q8K2V9X3T6N4M7P5R2AA", Category: "scan", Command: "nmap -sn {{CIDR}}", Risk: model.RiskNoisy,
		Title: model.LangText{EN: "t"}, Explanation: model.Explanation{EN: &model.ExplanationBody{Summary: "s"}}, Created: "2026-01-01", Updated: "2026-01-01"}
	if err := s.CreateCommand(ctx, "nmap", existing); err != nil {
		t.Fatal(err)
	}
	text := `[
 {"command":"nmap -sn {{CIDR}}","risk":"noisy","title":{"en":"dup of db"},"explanation":{"en":{"summary":"s"}}},
 {"command":"nmap -Pn {{IP}}","risk":"noisy","targets":["ip"],"title":{"uz":"yaxshi","en":"ok"},"explanation":{"uz":{"summary":"x"},"en":{"summary":"s"}}},
 {"command":"nmap -Pn {{IP}}","risk":"noisy","title":{"en":"dup in batch"},"explanation":{"en":{"summary":"s"}}},
 {"command":"nmap 8.8.8.8","risk":"noisy","title":{"en":"real ip"},"explanation":{"en":{"summary":"s"}}},
 {"command":"nmap {{NOPE}}","risk":"noisy","title":{"en":"bad placeholder"},"explanation":{"en":{"summary":"s"}}},
 {"title":{"en":"no command"}},
 "not an object"
]`
	p, err := importer.Parse(ctx, s, text, importer.Options{Tool: "nmap", DefaultCategory: "scan"})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{importer.StatusDuplicate, importer.StatusValid, importer.StatusDuplicate, importer.StatusError,
		importer.StatusError, importer.StatusError, importer.StatusError}
	for i, it := range p.Items {
		if it.Status != want[i] {
			t.Errorf("item %d: status = %s, want %s (reasons %v)", i, it.Status, want[i], it.Reasons)
		}
	}
	if p.Items[0].DuplicateOf != existing.ID {
		t.Errorf("duplicate_of = %q", p.Items[0].DuplicateOf)
	}
	if p.Summary.Total != 7 || p.Summary.Valid != 1 || p.Summary.Duplicate != 2 || p.Summary.Error != 4 {
		t.Errorf("summary = %+v", p.Summary)
	}
}

func TestParseErrors(t *testing.T) {
	s := bulkStore(t)
	ctx := context.Background()
	for name, text := range map[string]string{
		"not json":        "hello world",
		"scalar":          `{"a": 1}`,
		"commands string": `{"commands": "x"}`,
	} {
		if _, err := importer.Parse(ctx, s, text, importer.Options{}); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestCommitAddsInOneTransactionAndRevalidates(t *testing.T) {
	s := bulkStore(t)
	seedTool(t, s)
	ctx := context.Background()
	good := model.Command{Category: "scan", Command: "nmap -sV {{IP}}", Risk: model.RiskNoisy, Title: model.LangText{EN: "Version"},
		Explanation: model.Explanation{EN: &model.ExplanationBody{Summary: "s"}}}
	forbidden := model.Command{Category: "scan", Command: "rm -rf /", Risk: model.RiskAttack, Title: model.LangText{EN: "bad"},
		Explanation: model.Explanation{EN: &model.ExplanationBody{Summary: "s"}}}
	badCat := model.Command{Category: "nope", Command: "nmap -p 1", Risk: model.RiskNoisy, Title: model.LangText{EN: "x"},
		Explanation: model.Explanation{EN: &model.ExplanationBody{Summary: "s"}}}
	res, err := importer.Commit(ctx, s, importer.CommitRequest{
		Tool: "nmap", Items: []model.Command{good, forbidden, badCat, good}, OnDuplicate: "skip", Author: "Omadbek Xusanboyev",
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Added != 1 || res.Skipped != 1 || len(res.Errors) != 2 {
		t.Fatalf("result = %+v", res)
	}
	dirty, _ := s.IsDirty(ctx)
	if !dirty {
		t.Error("tool should be dirty after an import")
	}
	// importing the same command again is skipped, or overwritten on request
	res, err = importer.Commit(ctx, s, importer.CommitRequest{Tool: "nmap", Items: []model.Command{good}, OnDuplicate: "skip"})
	if err != nil || res.Added != 0 || res.Skipped != 1 {
		t.Fatalf("second commit = %+v err=%v", res, err)
	}
	good.Title = model.LangText{EN: "Renamed"}
	res, err = importer.Commit(ctx, s, importer.CommitRequest{Tool: "nmap", Items: []model.Command{good}, OnDuplicate: "overwrite"})
	if err != nil || res.Overwritten != 1 {
		t.Fatalf("overwrite = %+v err=%v", res, err)
	}
}

func TestCommitCreatesToolAndCategories(t *testing.T) {
	s := bulkStore(t)
	ctx := context.Background()
	cmd := model.Command{Category: "ip-filters", Command: "tshark -i eth0 -f \"port 80\"", Risk: model.RiskPassive, Title: model.LangText{EN: "Host"},
		Explanation: model.Explanation{EN: &model.ExplanationBody{Summary: "s"}}}
	// without tool info a missing tool is refused
	if _, err := importer.Commit(ctx, s, importer.CommitRequest{Tool: "wireshark", Items: []model.Command{cmd}}); err == nil {
		t.Fatal("expected an error for a tool that does not exist and has no tool_info")
	}
	res, err := importer.Commit(ctx, s, importer.CommitRequest{
		Tool:       "wireshark",
		ToolInfo:   &model.Tool{Name: "Wireshark", Section: "scanning"},
		Categories: []model.Category{{Slug: "ip-filters", Order: 10, Name: model.LangText{EN: "IP filters"}}},
		Items:      []model.Command{cmd},
	})
	if err != nil || res.Added != 1 {
		t.Fatalf("commit = %+v err=%v", res, err)
	}
	if ok, _ := s.ActiveToolExists(ctx, "wireshark"); !ok {
		t.Fatal("tool was not created")
	}
}

func TestCommitRejectsBadSlugAndSection(t *testing.T) {
	s := bulkStore(t)
	ctx := context.Background()
	if _, err := importer.Commit(ctx, s, importer.CommitRequest{Tool: "Bad Slug!"}); err == nil {
		t.Error("bad slug accepted")
	}
	if _, err := importer.Commit(ctx, s, importer.CommitRequest{Tool: "x", ToolInfo: &model.Tool{Name: "X", Section: "nonsense"}}); err == nil {
		t.Error("bad section accepted")
	}
}

func TestFormatPrettyPrintsAndRepairs(t *testing.T) {
	out, fixes, err := importer.Format(`{a:1,}`)
	if err != nil || !strings.Contains(out, "\"a\": 1") || len(fixes) == 0 {
		t.Fatalf("out=%q fixes=%v err=%v", out, fixes, err)
	}
}

func TestParseInfersToolCategoryRiskAndSection(t *testing.T) {
	st := bulkStore(t)
	p, err := importer.Parse(context.Background(), st,
		`[{"title":"Scan","command":"nmap -sV {{IP}}","explanation":"Scans a host. Detects service versions."}]`, importer.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if p.Tool != "nmap" || p.ToolInfo == nil || p.ToolInfo.Section != "scanning" || p.ToolInfo.Name == "" {
		t.Fatalf("tool/section not inferred: %q %+v", p.Tool, p.ToolInfo)
	}
	if len(p.NewCategories) != 1 || p.NewCategories[0].Slug != "general" {
		t.Fatalf("categories: %+v", p.NewCategories)
	}
	if p.Items[0].Command.Risk == "" || p.Items[0].Status == importer.StatusError {
		t.Fatalf("item should not error: %+v", p.Items[0])
	}
}

func TestParseReasonsNeverNil(t *testing.T) {
	st := bulkStore(t)
	p, err := importer.Parse(context.Background(), st,
		`[{"title":"Scan","command":"nmap -sV {{IP}}","explanation":"Scans. Finds versions.","category":"scan","risk":"passive"}]`, importer.Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range p.Items {
		if it.Reasons == nil {
			t.Fatal("reasons must be [] not null (the UI reads .length)")
		}
	}
}
