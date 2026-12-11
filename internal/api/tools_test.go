// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

package api_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/Yescrypt/ToolBook/internal/model"
)

func TestSecurityGates(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	body := map[string]any{"slug": "x", "name": "X", "section": "web"}

	e.csrf = ""
	if code, _ := e.do("POST", "/api/v1/tools", body, nil); code != http.StatusForbidden {
		t.Errorf("missing CSRF = %d, want 403", code)
	}
	e.csrf = "wrong"
	if code, _ := e.do("DELETE", "/api/v1/tools/nmap", nil, nil); code != http.StatusForbidden {
		t.Errorf("bad CSRF = %d, want 403", code)
	}
	req, _ := http.NewRequest("GET", e.ts.URL+"/api/v1/tools", nil)
	req.Host = "evil.example"
	resp, err := e.ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusMisdirectedRequest {
		t.Errorf("bad Host = %d, want 421", resp.StatusCode)
	}
	if code, r := e.do("GET", "/api/v1/tools", nil, nil); code != 200 || r.Header.Get("Content-Security-Policy") == "" || r.Header.Get("Cache-Control") != "no-store" {
		t.Errorf("headers: code %d csp=%q cc=%q", code, r.Header.Get("Content-Security-Policy"), r.Header.Get("Cache-Control"))
	}
}

func TestSections(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	var secs []struct {
		Slug      string `json:"slug"`
		ToolCount int    `json:"tool_count"`
	}
	if code, _ := e.do("GET", "/api/v1/sections", nil, &secs); code != 200 {
		t.Fatalf("code %d", code)
	}
	if len(secs) != len(model.Sections) {
		t.Fatalf("sections = %d, want %d", len(secs), len(model.Sections))
	}
	counts := map[string]int{}
	for _, s := range secs {
		counts[s.Slug] = s.ToolCount
	}
	if counts["scanning"] != 1 || counts["web"] != 1 || counts["recon"] != 0 {
		t.Errorf("counts = %v", counts)
	}
}

func TestListTools(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	linux := map[string]any{
		"slug": "xargs", "name": "xargs", "section": "linux",
		"description": map[string]string{"uz": "Argumentlar ro'yxatini tuzadi", "en": "Builds an argument list"},
	}
	if code, _ := e.do("POST", "/api/v1/tools", linux, nil); code != http.StatusCreated {
		t.Fatalf("create Linux entry: status %d", code)
	}
	tests := []struct {
		name  string
		query string
		total int
	}{
		{"all", "", 3},
		{"section", "?section=scanning", 1},
		{"Linux section", "?section=linux", 1},
		{"all includes Linux matches", "?q=xargs", 1},
		{"English description", "?q=ARGUMENT%20LIST", 1},
		{"Uzbek description match", "?q=argumentlar", 1},
		{"description respects section filter", "?section=web&q=argumentlar", 0},
		{"unknown section is empty not error", "?section=nope", 0},
		{"q matches name", "?q=nma", 1},
		{"q no match", "?q=zzzz", 0},
		{"page beyond end", "?page=9", 3},
		{"bad page clamps", "?page=-3", 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var p struct {
				Items   []map[string]any `json:"items"`
				Total   int              `json:"total"`
				PerPage int              `json:"per_page"`
			}
			if code, _ := e.do("GET", "/api/v1/tools"+tt.query, nil, &p); code != 200 {
				t.Fatalf("code %d", code)
			}
			if p.Total != tt.total || p.PerPage != 100 {
				t.Errorf("total=%d per_page=%d, want %d/100", p.Total, p.PerPage, tt.total)
			}
			if p.Items == nil {
				t.Error("items is null")
			}
		})
	}
	// page beyond end has no items
	if p := e.list("/api/v1/tools?page=9"); len(p.Items) != 0 {
		t.Errorf("page 9 items = %d", len(p.Items))
	}
	p := e.list("/api/v1/tools?section=scanning")
	if p.Items[0]["slug"] != "nmap" || p.Items[0]["command_count"] != float64(3) {
		t.Errorf("item = %v", p.Items[0])
	}
}

func TestCreateTool(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	tests := []struct {
		name  string
		body  any
		want  int
		field string
	}{
		{"ok", map[string]any{"slug": "ffuf", "name": "ffuf", "section": "web", "os": []string{"linux"}, "tags": []string{"real"}}, 201, ""},
		{"bad slug uppercase", map[string]any{"slug": "Bad Slug", "name": "X", "section": "web"}, 422, "slug"},
		{"bad slug leading dash", map[string]any{"slug": "-x", "name": "X", "section": "web"}, 422, "slug"},
		{"bad section", map[string]any{"slug": "okslug", "name": "X", "section": "nonsense"}, 422, "section"},
		{"duplicate core slug", map[string]any{"slug": "nmap", "name": "X", "section": "web"}, 422, "slug"},
		{"empty name", map[string]any{"slug": "noname", "name": "", "section": "web"}, 422, "name"},
		{"bad os", map[string]any{"slug": "bados", "name": "X", "section": "web", "os": []string{"amiga"}}, 422, "os"},
		{"bad tag", map[string]any{"slug": "badtag", "name": "X", "section": "web", "tags": []string{"cool"}}, 422, "tags"},
		{"unknown field", map[string]any{"slug": "uf", "name": "X", "section": "web", "evil": 1}, 400, ""},
		{"malformed json", "{nope", 400, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var prob struct {
				Errors []struct{ Field string } `json:"errors"`
			}
			code, resp := e.do("POST", "/api/v1/tools", tt.body, &prob)
			if code != tt.want {
				t.Fatalf("code = %d, want %d", code, tt.want)
			}
			if tt.want >= 400 && !strings.HasPrefix(resp.Header.Get("Content-Type"), "application/problem+json") {
				t.Errorf("content-type = %q", resp.Header.Get("Content-Type"))
			}
			if tt.field != "" {
				found := false
				for _, f := range prob.Errors {
					found = found || f.Field == tt.field
				}
				if !found {
					t.Errorf("no error on field %q: %+v", tt.field, prob.Errors)
				}
			}
		})
	}
	if r := e.row(`SELECT source, deleted FROM tools WHERE slug='ffuf'`); r == nil || r[0] != "local" {
		t.Errorf("created tool row = %v", r)
	}
	// Duplicate of the tool just created.
	if code, _ := e.do("POST", "/api/v1/tools", map[string]any{"slug": "ffuf", "name": "dup", "section": "web"}, nil); code != 422 {
		t.Errorf("duplicate local slug = %d, want 422", code)
	}
}

func TestGetTool(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	var d struct {
		Slug       string `json:"slug"`
		Categories []struct {
			Slug         string `json:"slug"`
			CommandCount int    `json:"command_count"`
		} `json:"categories"`
	}
	if code, _ := e.do("GET", "/api/v1/tools/nmap", nil, &d); code != 200 {
		t.Fatalf("code %d", code)
	}
	if d.Slug != "nmap" || len(d.Categories) != 3 || d.Categories[0].Slug != "scan" || d.Categories[0].CommandCount != 2 {
		t.Errorf("detail = %+v", d)
	}
	if code, _ := e.do("GET", "/api/v1/tools/missing", nil, nil); code != 404 {
		t.Errorf("missing = %d", code)
	}
}

func TestPatchTool(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	var got struct {
		Name string `json:"name"`
	}
	code, _ := e.do("PATCH", "/api/v1/tools/nmap", map[string]any{"name": "Nmap Renamed", "tags": []string{"real"}}, &got)
	if code != 200 || got.Name != "Nmap Renamed" {
		t.Fatalf("patch = %d %+v", code, got)
	}
	r := e.row(`SELECT name, source, dirty FROM tools WHERE slug='nmap'`)
	if r[0] != "Nmap Renamed" || r[1] != "override" || r[2] != int64(1) {
		t.Errorf("row after patch = %v, want renamed/override/dirty", r)
	}
	var d struct {
		Name string `json:"name"`
	}
	e.do("GET", "/api/v1/tools/nmap", nil, &d)
	if d.Name != "Nmap Renamed" {
		t.Errorf("GET after patch name = %q", d.Name)
	}

	tests := []struct {
		name string
		slug string
		body any
		want int
	}{
		{"section is immutable (unknown field)", "nmap", map[string]any{"section": "web"}, 400},
		{"slug is immutable (unknown field)", "nmap", map[string]any{"slug": "x"}, 400},
		{"empty name", "nmap", map[string]any{"name": ""}, 422},
		{"bad os", "nmap", map[string]any{"os": []string{"amiga"}}, 422},
		{"extra section equals primary", "nmap", map[string]any{"extra_sections": []string{"scanning"}}, 422},
		{"missing tool", "nope", map[string]any{"name": "x"}, 404},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if code, _ := e.do("PATCH", "/api/v1/tools/"+tt.slug, tt.body, nil); code != tt.want {
				t.Errorf("code = %d, want %d", code, tt.want)
			}
		})
	}
}

func TestDeleteTool(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	if code, _ := e.do("POST", "/api/v1/tools", map[string]any{"slug": "mine", "name": "Mine", "section": "web"}, nil); code != 201 {
		t.Fatalf("create = %d", code)
	}

	// local: hard delete
	if code, _ := e.do("DELETE", "/api/v1/tools/mine", nil, nil); code != 204 {
		t.Fatalf("delete local = %d", code)
	}
	if r := e.row(`SELECT 1 FROM tools WHERE slug='mine'`); r != nil {
		t.Errorf("local tool row still exists: %v", r)
	}
	// core: tombstone
	if code, _ := e.do("DELETE", "/api/v1/tools/nmap", nil, nil); code != 204 {
		t.Fatalf("delete core = %d", code)
	}
	if r := e.row(`SELECT deleted, dirty FROM tools WHERE slug='nmap'`); r == nil || r[0] != int64(1) || r[1] != int64(1) {
		t.Errorf("core tombstone row = %v, want deleted=1 dirty=1", r)
	}
	// override (patched core): tombstone as well
	e.do("PATCH", "/api/v1/tools/curl", map[string]any{"name": "curl2"}, nil)
	if code, _ := e.do("DELETE", "/api/v1/tools/curl", nil, nil); code != 204 {
		t.Fatalf("delete override = %d", code)
	}
	if r := e.row(`SELECT source, deleted FROM tools WHERE slug='curl'`); r == nil || r[0] != "override" || r[1] != int64(1) {
		t.Errorf("override tombstone row = %v", r)
	}

	for _, slug := range []string{"nmap", "mine"} {
		if code, _ := e.do("GET", "/api/v1/tools/"+slug, nil, nil); code != 404 {
			t.Errorf("GET deleted %s = %d, want 404", slug, code)
		}
		if code, _ := e.do("DELETE", "/api/v1/tools/"+slug, nil, nil); code != 404 {
			t.Errorf("re-DELETE %s = %d, want 404", slug, code)
		}
	}
	if p := e.list("/api/v1/tools"); p.Total != 0 {
		t.Errorf("tools total after deleting all = %d", p.Total)
	}
	if code, _ := e.do("GET", "/api/v1/tools/nmap/commands", nil, nil); code != 404 {
		t.Errorf("commands of deleted tool = %d, want 404", code)
	}
}

func TestCategories(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	base := "/api/v1/tools/nmap/categories"

	tests := []struct {
		name string
		body any
		want int
	}{
		{"ok", map[string]any{"slug": "post", "order": 9, "name": map[string]string{"en": "Post"}}, 201},
		{"duplicate slug", map[string]any{"slug": "scan", "order": 1, "name": map[string]string{"en": "Again"}}, 422},
		{"bad slug", map[string]any{"slug": "Bad_Slug", "order": 1, "name": map[string]string{"en": "x"}}, 422},
		{"empty name", map[string]any{"slug": "noname", "order": 1}, 422},
		{"unknown field", map[string]any{"slug": "uf", "evil": true}, 400},
	}
	for _, tt := range tests {
		t.Run("create "+tt.name, func(t *testing.T) {
			if code, _ := e.do("POST", base, tt.body, nil); code != tt.want {
				t.Errorf("code = %d, want %d", code, tt.want)
			}
		})
	}
	if code, _ := e.do("POST", "/api/v1/tools/nope/categories", map[string]any{"slug": "a", "name": map[string]string{"en": "A"}}, nil); code != 404 {
		t.Errorf("create on missing tool = %d", code)
	}
	if r := e.row(`SELECT dirty FROM tools WHERE slug='nmap'`); r[0] != int64(1) {
		t.Errorf("tool not marked dirty after category create: %v", r)
	}

	t.Run("patch", func(t *testing.T) {
		var got struct {
			Order int `json:"order"`
		}
		if code, _ := e.do("PATCH", base+"/post", map[string]any{"order": 42, "name": map[string]string{"en": "Post2"}}, &got); code != 200 || got.Order != 42 {
			t.Fatalf("patch = %d %+v", code, got)
		}
		if r := e.row(`SELECT ord, name_en FROM categories WHERE tool_slug='nmap' AND slug='post'`); r[0] != int64(42) || r[1] != "Post2" {
			t.Errorf("row = %v", r)
		}
		if code, _ := e.do("PATCH", base+"/ghost", map[string]any{"order": 1}, nil); code != 404 {
			t.Errorf("patch missing category = %d", code)
		}
		if code, _ := e.do("PATCH", base+"/post", map[string]any{"name": map[string]string{}}, nil); code != 422 {
			t.Errorf("patch empty name = %d, want 422", code)
		}
	})

	t.Run("delete", func(t *testing.T) {
		if code, resp := e.do("DELETE", base+"/scan", nil, nil); code != 409 || !strings.HasPrefix(resp.Header.Get("Content-Type"), "application/problem+json") {
			t.Errorf("delete non-empty = %d, want 409 problem", code)
		}
		if r := e.row(`SELECT 1 FROM categories WHERE tool_slug='nmap' AND slug='scan'`); r == nil {
			t.Error("non-empty category was deleted despite 409")
		}
		if code, _ := e.do("DELETE", base+"/empty", nil, nil); code != 204 {
			t.Errorf("delete empty = %d", code)
		}
		if r := e.row(`SELECT 1 FROM categories WHERE tool_slug='nmap' AND slug='empty'`); r != nil {
			t.Error("empty category still exists")
		}
		if code, _ := e.do("DELETE", base+"/empty", nil, nil); code != 404 {
			t.Errorf("re-delete = %d, want 404", code)
		}
		if code, _ := e.do("DELETE", "/api/v1/tools/nope/categories/x", nil, nil); code != 404 {
			t.Errorf("delete on missing tool = %d", code)
		}
	})
}

func TestToolInstall(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	tests := []struct {
		name, body string
		want       int
	}{
		{"ok", `{"install":[{"method":"apt","command":"apt install nmap"}]}`, 200},
		{"bad method", `{"install":[{"method":"curlbash","command":"x"}]}`, 422},
	}
	for _, tt := range tests {
		if code, _ := e.do("PATCH", "/api/v1/tools/nmap", tt.body, nil); code != tt.want {
			t.Fatalf("%s: got %d", tt.name, code)
		}
	}
	var got struct {
		Install []map[string]string `json:"install"`
	}
	e.do("GET", "/api/v1/tools/nmap", nil, &got)
	if len(got.Install) != 1 || got.Install[0]["method"] != "apt" {
		t.Fatalf("install = %v", got.Install)
	}
	body := `{"slug":"mine","name":"Mine","section":"web","install":[{"method":"go","command":"go install x@latest"}]}`
	if code, _ := e.do("POST", "/api/v1/tools", body, nil); code != 201 {
		t.Fatalf("create = %d", code)
	}
	e.do("GET", "/api/v1/tools/mine", nil, &got)
	if len(got.Install) != 1 || got.Install[0]["method"] != "go" {
		t.Fatalf("created install = %v", got.Install)
	}
}
