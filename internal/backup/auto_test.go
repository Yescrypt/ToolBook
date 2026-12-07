// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package backup_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Yescrypt/ToolBook/internal/backup"
	"github.com/Yescrypt/ToolBook/internal/store"
)

func TestAutoSnapshotRotatesAndSkipsRecent(t *testing.T) {
	dir := t.TempDir()
	s, err := store.Open(filepath.Join(dir, "toolbook.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	ctx := context.Background()
	t0 := time.Date(2026, 1, 1, 10, 0, 0, 0, time.Local)

	if p, err := backup.AutoSnapshot(ctx, s, dir, t0); err != nil || p == "" {
		t.Fatalf("first snapshot: %q %v", p, err)
	}
	if p, _ := backup.AutoSnapshot(ctx, s, dir, t0.Add(time.Hour)); p != "" {
		t.Fatal("a snapshot taken an hour ago must suppress a new one")
	}
	for i := 1; i <= 7; i++ {
		if _, err := backup.AutoSnapshot(ctx, s, dir, t0.Add(time.Duration(i)*25*time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	ents, _ := os.ReadDir(filepath.Join(dir, "backups"))
	if len(ents) != 5 {
		t.Fatalf("want the newest 5 kept, got %d", len(ents))
	}
	// the copy is a real, openable database
	snap := filepath.Join(dir, "backups", ents[len(ents)-1].Name())
	c, err := store.Open(snap)
	if err != nil {
		t.Fatalf("snapshot must open: %v", err)
	}
	_ = c.Close()
}
