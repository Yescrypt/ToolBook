// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package store

import (
	"context"
	"testing"

	"github.com/Yescrypt/ToolBook/internal/model"
)

func TestReplaceFavorites(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	in := []RawFavorite{{CommandID: "a", Added: "2026-01-01T00:00:00Z"}, {CommandID: "b", Added: "2026-01-02T00:00:00Z"}}
	if err := s.ReplaceFavorites(ctx, in); err != nil {
		t.Fatal(err)
	}
	out, err := s.AllFavoritesRaw(ctx)
	if err != nil || len(out) != 2 {
		t.Fatalf("AllFavoritesRaw: %v %v", out, err)
	}
	// Replacing again must clear the previous set, not append.
	if err := s.ReplaceFavorites(ctx, []RawFavorite{{CommandID: "c", Added: "2026-01-03T00:00:00Z"}}); err != nil {
		t.Fatal(err)
	}
	out, err = s.AllFavoritesRaw(ctx)
	if err != nil || len(out) != 1 || out[0].CommandID != "c" {
		t.Fatalf("AllFavoritesRaw after replace: %v %v", out, err)
	}
}

func TestReplaceHistory(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	in := []RawHistory{{CommandID: "a", CopiedAt: "2026-01-01T00:00:00Z"}}
	if err := s.ReplaceHistory(ctx, in); err != nil {
		t.Fatal(err)
	}
	out, err := s.AllHistoryRaw(ctx)
	if err != nil || len(out) != 1 {
		t.Fatalf("AllHistoryRaw: %v %v", out, err)
	}
}

func TestReplaceTargets(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	in := []TargetRow{{ID: 1, Kind: model.TargetIP, Value: "10.0.0.1", Active: true, Created: "2026-01-01T00:00:00Z"}}
	if err := s.ReplaceTargets(ctx, in); err != nil {
		t.Fatal(err)
	}
	out, err := s.ListTargets(ctx)
	if err != nil || len(out) != 1 || !out[0].Active || out[0].Value != "10.0.0.1" {
		t.Fatalf("ListTargets: %v %v", out, err)
	}
}

func TestReplaceSettings(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	in := map[string]string{"placeholder.port": "80", "lang": "uz"}
	if err := s.ReplaceSettings(ctx, in); err != nil {
		t.Fatal(err)
	}
	out, err := s.AllSettings(ctx)
	if err != nil || len(out) != 2 || out["lang"] != "uz" {
		t.Fatalf("AllSettings: %v %v", out, err)
	}
}
