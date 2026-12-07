// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package api_test

import (
	"slices"
	"testing"
)

func TestSearch(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	tests := []struct {
		name  string
		query string
		want  []string // ids, order-insensitive
	}{
		{"q across tools", "?q=probe", []string{idScan, idSweep, idCurl}},
		{"section", "?q=probe&section=web", []string{idCurl}},
		{"tool", "?q=probe&tool=nmap", []string{idScan, idSweep}},
		{"tags", "?q=probe&tags=beginner", []string{idSweep}},
		{"risk", "?q=probe&risk=noisy", []string{idScan}},
		{"target filters only with match_only", "?q=probe&target=url&match_only=1", []string{idCurl}},
		{"command text token", "?q=curl", []string{idCurl}},
		{"prefix", "?q=vulnera", []string{idVuln}},
		{"no match", "?q=zzzzzz", []string{}},
		{"unknown section yields nothing", "?q=probe&section=nope", []string{}},
		{"fts syntax is literal, no crash", `?q=%22+OR+(%2A+NEAR`, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := e.list("/api/v1/search" + tt.query)
			if tt.want == nil {
				return
			}
			got := p.ids()
			slices.Sort(got)
			want := slices.Clone(tt.want)
			slices.Sort(want)
			if !slices.Equal(got, want) || p.Total != len(want) {
				t.Errorf("ids = %v total=%d, want %v", got, p.Total, want)
			}
		})
	}
}

func TestSearchRequiresQuery(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	for _, q := range []string{"", "?q=", "?q=%20%20", "?section=web", "?tool=nmap&risk=noisy"} {
		if code, resp := e.do("GET", "/api/v1/search"+q, nil, nil); code != 400 || resp.Header.Get("Content-Type") != "application/problem+json" {
			t.Errorf("GET search%s = %d (%s), want 400 problem", q, code, resp.Header.Get("Content-Type"))
		}
	}
}

func TestSearchResultShapeAndRanking(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	p := e.list("/api/v1/search?q=curl")
	if len(p.Items) != 1 {
		t.Fatalf("items = %d", len(p.Items))
	}
	it := p.Items[0]
	if it["tool_slug"] != "curl" || it["tool_name"] != "curl" || it["id"] != idCurl || it["command"] != "curl -sI https://example.com" {
		t.Errorf("item = %v", it)
	}
	// Most relevant first: only the title+command match for "vuln" ranks vulnerability script on top.
	p = e.list("/api/v1/search?q=vuln")
	if len(p.Items) == 0 || p.Items[0]["id"] != idVuln {
		t.Errorf("top hit for vuln = %v", p.ids())
	}
	if p.Truncated || p.PerPage != 100 || p.Page != 1 {
		t.Errorf("envelope = %+v", p)
	}
	// Deleted commands and tools drop out of search.
	e.do("DELETE", "/api/v1/commands/"+idCurl, nil, nil)
	if p := e.list("/api/v1/search?q=curl"); p.Total != 0 {
		t.Errorf("deleted command still searchable: %v", p.ids())
	}
	e.do("DELETE", "/api/v1/tools/nmap", nil, nil)
	if p := e.list("/api/v1/search?q=probe"); p.Total != 0 {
		t.Errorf("commands of deleted tool still searchable: %v", p.ids())
	}
	// Edits are reflected in the index.
	e2 := newEnv(t)
	e2.do("PATCH", "/api/v1/commands/"+idScan, map[string]any{"title": map[string]string{"en": "Zanzibar", "uz": "Zanzibar"}}, nil)
	if p := e2.list("/api/v1/search?q=zanzibar"); len(p.Items) != 1 || p.Items[0]["id"] != idScan {
		t.Errorf("patched title not searchable: %v", p.ids())
	}
}
