// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package store

import (
	"context"
	"errors"
	"fmt"
	"testing"
)

const favCmd = "01ARZ3NDEKTSV4RRFFQ69G5FAV"

func favSetup(t *testing.T) *Store {
	t.Helper()
	s := openTest(t)
	mustExec(t, s, `INSERT INTO tools (slug, name, section, source, created, updated) VALUES ('nmap','Nmap','scanning','core','2026-01-01','2026-01-01')`)
	mustExec(t, s, `INSERT INTO categories (tool_slug, slug, ord) VALUES ('nmap','scan',10)`)
	mustExec(t, s, `INSERT INTO commands (id, tool_slug, category, title_en, command, norm_hash, risk, source, created, updated)
		VALUES (?, 'nmap','scan','Version scan','nmap -sV {{IP}}','h1',1,'core','2026-01-01','2026-01-01')`, favCmd)
	return s
}

func count(t *testing.T, s *Store, table string) int {
	t.Helper()
	var n int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestFavorites(t *testing.T) {
	ctx := context.Background()
	s := favSetup(t)

	if _, err := s.AddFavorite(ctx, "missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("add missing: got %v, want ErrNotFound", err)
	}
	first, err := s.AddFavorite(ctx, favCmd)
	if err != nil {
		t.Fatal(err)
	}
	mustExec(t, s, `UPDATE favorites SET added='2020-01-01T00:00:00Z'`)
	again, err := s.AddFavorite(ctx, favCmd)
	if err != nil || again != "2020-01-01T00:00:00Z" || first == again {
		t.Fatalf("double add: again=%q err=%v (must keep original)", again, err)
	}
	if n := count(t, s, "favorites"); n != 1 {
		t.Fatalf("favorites rows = %d, want 1", n)
	}
	rows, total, err := s.ListFavorites(ctx, 1)
	if err != nil || total != 1 || len(rows) != 1 || rows[0].ToolSlug != "nmap" || rows[0].ToolName != "Nmap" || rows[0].ID != favCmd {
		t.Fatalf("list: %+v total=%d err=%v", rows, total, err)
	}
	// Deleted commands are hidden but the row is kept.
	mustExec(t, s, `UPDATE commands SET deleted=1`)
	if rows, total, _ = s.ListFavorites(ctx, 1); len(rows) != 0 || total != 0 {
		t.Fatalf("deleted command still listed")
	}
	mustExec(t, s, `UPDATE commands SET deleted=0`)
	if err := s.RemoveFavorite(ctx, favCmd); err != nil {
		t.Fatal(err)
	}
	if err := s.RemoveFavorite(ctx, favCmd); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second remove: got %v, want ErrNotFound", err)
	}
}

func TestHistory(t *testing.T) {
	ctx := context.Background()
	s := favSetup(t)

	if _, _, err := s.AddHistory(ctx, "missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("add missing: got %v", err)
	}
	id1, _, err := s.AddHistory(ctx, favCmd)
	if err != nil {
		t.Fatal(err)
	}
	id2, _, err := s.AddHistory(ctx, favCmd)
	if err != nil || id2 == id1 {
		t.Fatalf("each copy must be its own row: %d %d %v", id1, id2, err)
	}
	rows, total, err := s.ListHistory(ctx, 1)
	if err != nil || total != 2 || rows[0].HistoryID != id2 || rows[0].ToolSlug != "nmap" {
		t.Fatalf("list: %+v total=%d err=%v", rows, total, err)
	}
	if err := s.ClearHistory(ctx); err != nil {
		t.Fatal(err)
	}
	if n := count(t, s, "history"); n != 0 {
		t.Fatalf("history rows after clear = %d", n)
	}
}

func TestHistoryCap(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct{ name string }{{"real cap"}} {
		t.Run(tc.name, func(t *testing.T) {
			s := favSetup(t)
			// 4999 old rows; the oldest has a distinct id we can look for.
			if _, err := s.db.Exec(`WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i+1 FROM n WHERE i<4999)
				INSERT INTO history (command_id, copied_at) SELECT ?, printf('2020-01-01T00:%02d:%02dZ', i/60%60, i%60) FROM n`, favCmd); err != nil {
				t.Fatal(err)
			}
			var oldest int64
			_ = s.db.QueryRow(`SELECT id FROM history ORDER BY copied_at ASC, id ASC LIMIT 1`).Scan(&oldest)
			if _, _, err := s.AddHistory(ctx, favCmd); err != nil {
				t.Fatal(err)
			}
			if n := count(t, s, "history"); n != HistoryCap {
				t.Fatalf("after 5000th: %d", n)
			}
			if _, _, err := s.AddHistory(ctx, favCmd); err != nil {
				t.Fatal(err)
			}
			if n := count(t, s, "history"); n != HistoryCap {
				t.Fatalf("after 5001st: %d, want %d", n, HistoryCap)
			}
			var gone int
			_ = s.db.QueryRow(`SELECT COUNT(*) FROM history WHERE id=?`, oldest).Scan(&gone)
			if gone != 0 {
				t.Fatal("oldest row not evicted")
			}
		})
	}
	t.Run("small limit", func(t *testing.T) {
		s := favSetup(t)
		for i := 0; i < 5; i++ {
			if _, _, err := s.addHistory(ctx, favCmd, 3); err != nil {
				t.Fatal(fmt.Sprint(err))
			}
		}
		if n := count(t, s, "history"); n != 3 {
			t.Fatalf("rows = %d, want 3", n)
		}
	})
}
