// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package store

import (
	"context"
	"testing"
)

func TestDirtyTrackingAndClear(t *testing.T) {
	s := cmdStore(t)
	ctx := context.Background()

	if dirty, err := s.IsDirty(ctx); err != nil || dirty {
		t.Fatalf("expected clean store, dirty=%v err=%v", dirty, err)
	}

	added := mkCmd("01ADD00000000000000000000", "echo added")
	if err := s.CreateCommand(ctx, "nmap", added); err != nil {
		t.Fatal(err)
	}
	edited := mkCmd("01EDT00000000000000000000", "echo edited")
	if err := s.CreateCommand(ctx, "nmap", edited); err != nil {
		t.Fatal(err)
	}
	// clear dirty from the two creates so the counts below reflect only
	// the edit/delete made next.
	if err := s.ClearDirty(ctx); err != nil {
		t.Fatal(err)
	}
	if dirty, err := s.IsDirty(ctx); err != nil || dirty {
		t.Fatalf("expected clean after ClearDirty, dirty=%v err=%v", dirty, err)
	}

	edited.Updated = "2026-02-02T00:00:00Z"
	if err := s.UpdateCommand(ctx, edited); err != nil {
		t.Fatal(err)
	}
	// DeleteCommand hard-deletes source='local' rows (no tombstone needed —
	// they never existed upstream), so "removed" only shows up in
	// SyncDirtyCounts for a core/override row; insert one directly.
	removedID := "01DEL00000000000000000000"
	if _, err := s.db.ExecContext(ctx, `
INSERT INTO commands (id,tool_slug,category,command,norm_hash,risk,source,dirty,created,updated)
VALUES (?,?,?,?,?,?,?,?,?,?)`,
		removedID, "nmap", "scan", "echo removed", "h", 0, "core", 0, "2026-01-01T00:00:00Z", "2026-01-01T00:00:00Z"); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteCommand(ctx, removedID); err != nil {
		t.Fatal(err)
	}
	freshAdd := mkCmd("01NEW00000000000000000000", "echo new")
	if err := s.CreateCommand(ctx, "nmap", freshAdd); err != nil {
		t.Fatal(err)
	}

	if dirty, err := s.IsDirty(ctx); err != nil || !dirty {
		t.Fatalf("expected dirty rows, dirty=%v err=%v", dirty, err)
	}
	counts, err := s.SyncDirtyCounts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if counts.Added != 1 || counts.Edited != 1 || counts.Removed != 1 {
		t.Fatalf("counts = %+v, want {1,1,1}", counts)
	}

	if err := s.ClearDirty(ctx); err != nil {
		t.Fatal(err)
	}
	if dirty, err := s.IsDirty(ctx); err != nil || dirty {
		t.Fatalf("expected clean after ClearDirty, dirty=%v err=%v", dirty, err)
	}
}

func TestSyncLog(t *testing.T) {
	s := cmdStore(t)
	ctx := context.Background()

	if _, ok, err := s.LatestSyncLog(ctx); ok || err != nil {
		t.Fatalf("expected no log yet, ok=%v err=%v", ok, err)
	}
	if err := s.InsertSyncLog(ctx, SyncLogEntry{Started: "t1", Finished: "t1", Status: "error", Message: "boom"}); err != nil {
		t.Fatal(err)
	}
	if err := s.InsertSyncLog(ctx, SyncLogEntry{
		Started: "t2", Finished: "t2", Status: "success", CommitSHA: "abc123", PRURL: "https://example.com/pr/1",
	}); err != nil {
		t.Fatal(err)
	}
	last, ok, err := s.LatestSyncLog(ctx)
	if err != nil || !ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
	if last.Status != "success" || last.CommitSHA != "abc123" || last.PRURL != "https://example.com/pr/1" {
		t.Fatalf("latest = %+v", last)
	}
}

func TestSyncSettings(t *testing.T) {
	s := cmdStore(t)
	ctx := context.Background()

	def, err := s.GetSyncSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if def.Enabled || def.Remote != "origin" || def.Base != "main" || def.Branch != "data-sync" ||
		def.Upstream != "Yescrypt/ToolBook" || def.Time != "21:00" || def.RepoPath != "" {
		t.Fatalf("defaults = %+v", def)
	}

	if err := s.SetSyncSettings(ctx, map[string]string{
		"enabled": "1", "repo_path": "/home/user/ToolBook", "time": "22:30",
	}); err != nil {
		t.Fatal(err)
	}
	got, err := s.GetSyncSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Enabled || got.RepoPath != "/home/user/ToolBook" || got.Time != "22:30" || got.Remote != "origin" {
		t.Fatalf("after patch = %+v", got)
	}

	if err := s.SetSyncSettings(ctx, map[string]string{"bogus": "1"}); err == nil {
		t.Fatal("unknown key accepted")
	}
}
