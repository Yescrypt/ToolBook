// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package store

import (
	"context"
	"testing"

	"github.com/Yescrypt/ToolBook/internal/model"
)

// A tool the user edited (override) must still follow the built-in section when an
// update moves it, otherwise it stays stranded in the old section forever.
func TestOverrideToolFollowsCoreSection(t *testing.T) {
	ctx := context.Background()
	s := openTest(t)
	v1 := model.ToolFile{Tool: model.Tool{Slug: "hashcat", Name: "Hashcat", Section: "exploitation", OS: []model.OS{}},
		Categories: []model.Category{{Slug: "basic", Order: 1, Name: model.LangText{EN: "Basic"}}}}
	if err := s.UpsertToolFile(ctx, v1); err != nil {
		t.Fatal(err)
	}
	tool, err := s.GetTool(ctx, "hashcat")
	if err != nil {
		t.Fatal(err)
	}
	tool.Description = model.LangText{EN: "my edit"}
	if err := s.UpdateTool(ctx, tool); err != nil { // becomes an override
		t.Fatal(err)
	}
	v2 := v1
	v2.Tool.Section = "passwords"
	if err := s.UpsertToolFile(ctx, v2); err != nil {
		t.Fatal(err)
	}
	got, err := s.GetTool(ctx, "hashcat")
	if err != nil {
		t.Fatal(err)
	}
	if got.Section != "passwords" || got.Description.EN != "my edit" {
		t.Errorf("section=%q desc=%q, want passwords + the user's edit kept", got.Section, got.Description.EN)
	}
}
