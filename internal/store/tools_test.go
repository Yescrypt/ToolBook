// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package store

import (
	"context"
	"errors"
	"testing"

	"github.com/Yescrypt/ToolBook/internal/model"
)

func TestToolLifecycle(t *testing.T) {
	ctx := context.Background()
	s := openTest(t)
	core := model.ToolFile{Tool: model.Tool{Slug: "nmap", Name: "Nmap", Section: "scanning", OS: []model.OS{}},
		Categories: []model.Category{{Slug: "basic", Order: 1, Name: model.LangText{EN: "Basic"}}},
		Commands:   []model.Command{{ID: "nmap-1", Category: "basic", Command: "nmap example.com", Created: "2026-01-01T00:00:00Z", Updated: "2026-01-01T00:00:00Z"}}}
	if err := s.UpsertToolFile(ctx, core); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateTool(ctx, model.Tool{Slug: "mine", Name: "Mine", Section: "web", Tags: []model.Tag{model.TagReal}}); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateCategory(ctx, "mine", model.Category{Slug: "c", Order: 1, Name: model.LangText{UZ: "C"}}); err != nil {
		t.Fatal(err)
	}

	secs, _ := s.ListSections(ctx)
	if len(secs) != len(model.Sections) || secs[2].ToolCount != 1 || secs[3].ToolCount != 1 {
		t.Errorf("sections = %+v", secs)
	}
	items, total, err := s.ListTools(ctx, "", "NMA", 100, 0)
	if err != nil || total != 1 || items[0].CommandCount != 1 {
		t.Errorf("list = %+v %d %v", items, total, err)
	}
	if _, total, _ := s.ListTools(ctx, "web", "", 100, 0); total != 1 {
		t.Errorf("section filter total = %d", total)
	}

	// PATCH on a core tool flips it to override.
	got, _ := s.GetTool(ctx, "nmap")
	got.Name = "Nmap2"
	if err := s.UpdateTool(ctx, got); err != nil {
		t.Fatal(err)
	}
	var src string
	_ = s.db.QueryRow(`SELECT source FROM tools WHERE slug='nmap'`).Scan(&src)
	if src != "override" {
		t.Errorf("source = %q", src)
	}

	// Category with commands cannot be removed silently.
	if has, _ := s.CategoryHasCommands(ctx, "nmap", "basic"); !has {
		t.Error("expected category to have commands")
	}
	cats, _ := s.ListCategories(ctx, "nmap")
	if len(cats) != 1 || cats[0].CommandCount != 1 {
		t.Errorf("cats = %+v", cats)
	}
	if err := s.UpdateCategory(ctx, "mine", model.Category{Slug: "c", Order: 5, Name: model.LangText{EN: "X"}}); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteCategory(ctx, "mine", "c"); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteCategory(ctx, "mine", "c"); !errors.Is(err, ErrNotFound) {
		t.Errorf("second delete err = %v", err)
	}

	// A tombstoned (not hard-deleted) command still blocks category
	// deletion — its FK row survives, so CategoryHasCommands must count it
	// too, or DeleteCategory would hit a FOREIGN KEY constraint and 500
	// instead of reporting 409 (regression for the review finding).
	if err := s.DeleteCommand(ctx, "nmap-1"); err != nil {
		t.Fatal(err)
	}
	if has, err := s.CategoryHasCommands(ctx, "nmap", "basic"); err != nil || !has {
		t.Errorf("expected tombstoned command to still block deletion, has=%v err=%v", has, err)
	}

	// Delete: local is hard-deleted, override is tombstoned.
	for _, slug := range []string{"mine", "nmap"} {
		if err := s.DeleteTool(ctx, slug); err != nil {
			t.Fatal(err)
		}
		if _, err := s.GetTool(ctx, slug); !errors.Is(err, ErrNotFound) {
			t.Errorf("%s still visible: %v", slug, err)
		}
		if err := s.DeleteTool(ctx, slug); !errors.Is(err, ErrNotFound) {
			t.Errorf("%s second delete: %v", slug, err)
		}
	}
	if ok, _ := s.ToolExists(ctx, "mine"); ok {
		t.Error("local tool should be hard-deleted")
	}
	if ok, _ := s.ToolExists(ctx, "nmap"); !ok {
		t.Error("core tool should be tombstoned")
	}
}

// TestCategoryEditSurvivesReimport locks in a review finding: editing a
// core tool's category must flip the tool to override (SPEC §6.8), and
// a later core-data re-import of the *unedited* category must not
// overwrite the user's edit.
func TestCategoryEditSurvivesReimport(t *testing.T) {
	ctx := context.Background()
	s := openTest(t)
	core := model.ToolFile{
		Tool:       model.Tool{Slug: "ffuf", Name: "ffuf", Section: "web", OS: []model.OS{}},
		Categories: []model.Category{{Slug: "fuzz", Order: 1, Name: model.LangText{EN: "Fuzzing"}}},
	}
	if err := s.UpsertToolFile(ctx, core); err != nil {
		t.Fatal(err)
	}
	if err := s.UpdateCategory(ctx, "ffuf", model.Category{Slug: "fuzz", Order: 9, Name: model.LangText{EN: "Renamed"}}); err != nil {
		t.Fatal(err)
	}
	var src string
	_ = s.db.QueryRow(`SELECT source FROM tools WHERE slug='ffuf'`).Scan(&src)
	if src != "override" {
		t.Fatalf("editing a category should flip the tool to override, got %q", src)
	}
	// Re-import the ORIGINAL (unedited) core data.
	if err := s.UpsertToolFile(ctx, core); err != nil {
		t.Fatal(err)
	}
	cats, err := s.ListCategories(ctx, "ffuf")
	if err != nil || len(cats) != 1 || cats[0].Name.EN != "Renamed" || cats[0].Order != 9 {
		t.Errorf("re-import overwrote the user's category edit: %+v, err=%v", cats, err)
	}
}
