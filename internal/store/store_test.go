// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package store

import (
	"path/filepath"
	"testing"
)

func openTest(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func TestOpenAppliesMigrations(t *testing.T) {
	s := openTest(t)
	var count int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Errorf("got %d applied migrations, want 2", count)
	}
}

func TestOpenIsIdempotent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.db")
	s1, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := s1.Close(); err != nil {
		t.Fatal(err)
	}
	s2, err := Open(path)
	if err != nil {
		t.Fatalf("second Open failed: %v", err)
	}
	_ = s2.Close()
}

func TestCommandsFTSTriggers(t *testing.T) {
	s := openTest(t)

	_, err := s.db.Exec(`INSERT INTO tools (slug, name, section, source, created, updated)
		VALUES ('nmap', 'Nmap', 'scanning', 'core', '2026-01-01', '2026-01-01')`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.Exec(`INSERT INTO categories (tool_slug, slug, ord) VALUES ('nmap', 'scan', 10)`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.Exec(`INSERT INTO commands
		(id, tool_slug, category, title_uz, command, norm_hash, risk, source, created, updated)
		VALUES ('01JDZ8Q8K2V9X3T6N4M7P5R2CA', 'nmap', 'scan', 'Versiya aniqlash', 'nmap -sV {{IP}}', 'abc123', 1, 'core', '2026-01-01', '2026-01-01')`)
	if err != nil {
		t.Fatalf("insert command: %v", err)
	}

	var ftsCount int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM commands_fts WHERE commands_fts MATCH 'nmap'`).Scan(&ftsCount); err != nil {
		t.Fatalf("fts query: %v", err)
	}
	if ftsCount != 1 {
		t.Errorf("fts insert trigger: got %d matches, want 1", ftsCount)
	}

	if _, err := s.db.Exec(`DELETE FROM commands WHERE id = '01JDZ8Q8K2V9X3T6N4M7P5R2CA'`); err != nil {
		t.Fatalf("delete command: %v", err)
	}
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM commands_fts WHERE commands_fts MATCH 'nmap'`).Scan(&ftsCount); err != nil {
		t.Fatalf("fts query after delete: %v", err)
	}
	if ftsCount != 0 {
		t.Errorf("fts delete trigger: got %d matches, want 0", ftsCount)
	}
}

func TestCommandsDuplicateRejected(t *testing.T) {
	s := openTest(t)
	_, err := s.db.Exec(`INSERT INTO tools (slug, name, section, source, created, updated)
		VALUES ('nmap', 'Nmap', 'scanning', 'core', '2026-01-01', '2026-01-01')`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.Exec(`INSERT INTO categories (tool_slug, slug, ord) VALUES ('nmap', 'scan', 10)`)
	if err != nil {
		t.Fatal(err)
	}
	insert := `INSERT INTO commands
		(id, tool_slug, category, command, norm_hash, risk, source, created, updated)
		VALUES (?, 'nmap', 'scan', 'nmap -sV {{IP}}', 'samehash', 1, 'core', '2026-01-01', '2026-01-01')`
	if _, err := s.db.Exec(insert, "01JDZ8Q8K2V9X3T6N4M7P5R2CA"); err != nil {
		t.Fatalf("first insert: %v", err)
	}
	if _, err := s.db.Exec(insert, "01JDZ8Q8K2V9X3T6N4M7P5R2CB"); err == nil {
		t.Error("expected unique constraint violation for duplicate norm_hash, got nil error")
	}
}
