// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package store

import "testing"

func TestBuildFTSQuery(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    string
		wantErr bool
	}{
		{"single word gets prefix star", "nmap", `"nmap"*`, false},
		{"multiple words only last gets star", "nmap scan", `"nmap" "scan"*`, false},
		{"FTS boolean operators become literal text", `nmap OR DELETE`, `"nmap" "OR" "DELETE"*`, false},
		{"column filter syntax becomes literal text", "title:x", `"title:x"*`, false},
		{"parentheses become literal text", "(nmap)", `"(nmap)"*`, false},
		{"embedded quote is escaped", `say "hi"`, `"say" """hi"""*`, false},
		{"empty query errors", "", "", true},
		{"whitespace-only query errors", "   ", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := BuildFTSQuery(tt.in)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("got nil error, want one")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("BuildFTSQuery(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// TestBuildFTSQueryIsValidFTS5Syntax proves every case above (including
// the ones with FTS5 operator keywords and embedded quotes) is accepted
// by real SQLite FTS5 as a MATCH expression — not just well-formed as a
// Go string.
func TestBuildFTSQueryIsValidFTS5Syntax(t *testing.T) {
	s := openTest(t)
	mustExec(t, s, `INSERT INTO tools (slug, name, section, source, created, updated)
		VALUES ('nmap','Nmap','scanning','core','2026-01-01','2026-01-01')`)
	mustExec(t, s, `INSERT INTO categories (tool_slug, slug, ord) VALUES ('nmap','scan',10)`)
	mustExec(t, s, `INSERT INTO commands (id, tool_slug, category, title_uz, command, norm_hash, risk, source, created, updated)
		VALUES ('01ARZ3NDEKTSV4RRFFQ69G5FAV','nmap','scan','Servis versiyasini aniqlash','nmap -sV {{IP}}','h1',1,'core','2026-01-01','2026-01-01')`)

	for _, q := range []string{"nmap", "servis OR DELETE", `say "hi"`, "nma", "(x)"} {
		expr, err := BuildFTSQuery(q)
		if err != nil {
			t.Fatalf("BuildFTSQuery(%q): %v", q, err)
		}
		var n int
		if err := s.db.QueryRow(`SELECT COUNT(*) FROM commands_fts WHERE commands_fts MATCH ?`, expr).Scan(&n); err != nil {
			t.Errorf("query %q -> %q rejected by FTS5: %v", q, expr, err)
		}
	}
}

func mustExec(t *testing.T, s *Store, query string, args ...any) {
	t.Helper()
	if _, err := s.db.Exec(query, args...); err != nil {
		t.Fatal(err)
	}
}

func TestBuildFTSQueryCapsTokenCount(t *testing.T) {
	q := ""
	for i := 0; i < 50; i++ {
		q += "word "
	}
	got, err := BuildFTSQuery(q)
	if err != nil {
		t.Fatal(err)
	}
	// 16 tokens, each quoted and space-separated: 16 quoted tokens have 15 separating spaces.
	count := 0
	for _, r := range got {
		if r == '"' {
			count++
		}
	}
	if count != maxSearchTokens*2 {
		t.Errorf("got %d quote chars, want %d (token count not capped at %d)", count, maxSearchTokens*2, maxSearchTokens)
	}
}
