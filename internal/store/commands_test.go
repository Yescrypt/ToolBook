// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/Yescrypt/ToolBook/internal/model"
)

func cmdStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	ctx := context.Background()
	for _, slug := range []string{"nmap", "curl"} {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO tools (slug,name,section,icon_type,source,created,updated) VALUES (?,?,'recon','letter','core','t','t')`, slug, slug); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, `INSERT INTO categories (tool_slug,slug,ord) VALUES (?,'scan',0)`, slug); err != nil {
			t.Fatal(err)
		}
	}
	return s
}

func mkCmd(id, text string) model.Command {
	return model.Command{
		ID: id, Category: "scan", Title: model.LangText{EN: "title " + id}, Command: text,
		Targets: []model.TargetKind{model.TargetIP}, Tags: []model.Tag{model.TagReal},
		Risk: model.RiskNoisy, Created: "2026-01-01T00:00:00Z", Updated: "2026-01-01T00:00:00Z",
		Explanation: model.Explanation{EN: &model.ExplanationBody{Summary: "sum"}},
	}
}

func TestCommandsCRUDAndFilters(t *testing.T) {
	s := cmdStore(t)
	ctx := context.Background()
	a, b := mkCmd("01A", "nmap -sV 10.0.0.1"), mkCmd("01B", "nmap -p- 10.0.0.1")
	b.Risk, b.Tags, b.Targets = model.RiskAttack, []model.Tag{model.TagStealth}, []model.TargetKind{model.TargetURL}
	for _, c := range []model.Command{a, b} {
		if err := s.CreateCommand(ctx, "nmap", c); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.CreateCommand(ctx, "curl", mkCmd("01C", "nmap -sV 10.0.0.1")); err != nil {
		t.Fatalf("same text in another tool must be allowed: %v", err)
	}
	if err := s.CreateCommand(ctx, "nmap", mkCmd("01D", "nmap  -sV 10.0.0.1")); !errors.Is(err, ErrDuplicate) {
		t.Fatalf("want ErrDuplicate, got %v", err)
	}

	got, slug, err := s.GetCommand(ctx, "01A")
	if err != nil || slug != "nmap" || got.Command.Command != a.Command || got.Risk != model.RiskNoisy ||
		len(got.Tags) != 1 || got.Explanation.EN == nil || got.Explanation.UZ != nil {
		t.Fatalf("get: %+v %q %v", got, slug, err)
	}
	if _, _, err := s.GetCommand(ctx, "nope"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}

	risk := model.RiskAttack
	tests := []struct {
		name string
		f    CommandFilter
		want int
	}{
		{"all", CommandFilter{}, 2},
		{"category", CommandFilter{Category: "none"}, 0},
		{"tags any", CommandFilter{Tags: []model.Tag{model.TagStealth, model.TagBeginner}}, 1},
		{"risk", CommandFilter{Risk: &risk}, 1},
		{"target orders only", CommandFilter{Target: model.TargetURL}, 2},
		{"target match_only", CommandFilter{Target: model.TargetURL, MatchOnly: true}, 1},
		{"fts", CommandFilter{Query: "nmap -p-"}, 1},
		{"blank q ignored", CommandFilter{Query: "  "}, 2},
		{"adversarial q", CommandFilter{Query: `") OR title:x NEAR(`}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			items, total, err := s.ListCommands(ctx, "nmap", tt.f, 100, 0)
			if err != nil || total != tt.want || len(items) != tt.want {
				t.Fatalf("got %d/%d err=%v, want %d", len(items), total, err, tt.want)
			}
		})
	}

	// target match sorts first (01B is url; 01A would win on id alone).
	if items, _, err := s.ListCommands(ctx, "nmap", CommandFilter{Target: model.TargetURL}, 100, 0); err != nil || items[0].ID != "01B" {
		t.Fatalf("target order: %v %v", items, err)
	}
	if hits, _, err := s.Search(ctx, CommandFilter{Query: "nmap", Target: model.TargetURL}, 100, 0); err != nil || len(hits) == 0 {
		t.Fatalf("search with target: %v", err)
	}

	hits, total, err := s.Search(ctx, CommandFilter{Query: "nmap"}, 100, 0)
	if err != nil || total != 3 || len(hits) != 3 || hits[0].ToolName == "" {
		t.Fatalf("search: %d %d %v", len(hits), total, err)
	}
	if _, _, err := s.Search(ctx, CommandFilter{Query: " "}, 10, 0); !errors.Is(err, ErrEmptyQuery) {
		t.Fatalf("want ErrEmptyQuery, got %v", err)
	}
	if _, total, _ = s.Search(ctx, CommandFilter{Query: "nmap", Tool: "curl"}, 10, 0); total != 1 {
		t.Fatalf("tool filter: %d", total)
	}
}

func TestCommandUpdateDelete(t *testing.T) {
	s := cmdStore(t)
	ctx := context.Background()
	if err := s.CreateCommand(ctx, "nmap", mkCmd("01L", "nmap local")); err != nil {
		t.Fatal(err)
	}
	// Make a core row directly.
	if _, err := s.db.ExecContext(ctx, `UPDATE commands SET source='core', dirty=0 WHERE id='01L'`); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateCommand(ctx, "nmap", mkCmd("01M", "nmap other")); err != nil {
		t.Fatal(err)
	}

	cd, _, _ := s.GetCommand(ctx, "01L")
	c := cd.Command
	c.Command, c.Title.EN = "nmap changed", "new"
	if err := s.UpdateCommand(ctx, c); err != nil {
		t.Fatal(err)
	}
	var src string
	var dirty int
	_ = s.db.QueryRow(`SELECT source,dirty FROM commands WHERE id='01L'`).Scan(&src, &dirty)
	if src != "override" || dirty != 1 {
		t.Fatalf("source=%s dirty=%d", src, dirty)
	}
	if _, total, _ := s.Search(ctx, CommandFilter{Query: "changed"}, 10, 0); total != 1 {
		t.Fatalf("FTS not updated: %d", total)
	}
	c.Command = "nmap other"
	if err := s.UpdateCommand(ctx, c); !errors.Is(err, ErrDuplicate) {
		t.Fatalf("want ErrDuplicate, got %v", err)
	}
	if id, _ := s.DuplicateID(ctx, "nmap", "nmap other", "01M"); id != "" {
		t.Fatalf("exclude failed: %q", id)
	}

	// override -> tombstone; local -> hard delete.
	for _, id := range []string{"01L", "01M"} {
		if err := s.DeleteCommand(ctx, id); err != nil {
			t.Fatal(err)
		}
		if err := s.DeleteCommand(ctx, id); !errors.Is(err, ErrNotFound) {
			t.Fatalf("second delete: %v", err)
		}
	}
	var n int
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM commands WHERE id='01L' AND deleted=1`).Scan(&n)
	if n != 1 {
		t.Fatal("core row should be tombstoned")
	}
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM commands WHERE id='01M'`).Scan(&n)
	if n != 0 {
		t.Fatal("local row should be hard-deleted")
	}
	if _, total, _ := s.Search(ctx, CommandFilter{Query: "nmap"}, 10, 0); total != 0 {
		t.Fatalf("deleted rows searchable: %d", total)
	}
}
