// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package api_test

import (
	"testing"
)

func TestNotes(t *testing.T) {
	t.Parallel()
	e := newEnv(t)

	if p := e.list("/api/v1/notes"); p.Total != 0 {
		t.Fatalf("initial total = %d", p.Total)
	}

	var created struct {
		ID    int64    `json:"id"`
		Title string   `json:"title"`
		Body  string   `json:"body"`
		Tags  []string `json:"tags"`
	}
	in := map[string]any{"title": "Reflected XSS", "body": "<svg/onload=alert(1)>", "tags": []string{"xss", "bypass"}}
	if code, _ := e.do("POST", "/api/v1/notes", in, &created); code != 201 || created.ID == 0 || created.Title != "Reflected XSS" || len(created.Tags) != 2 {
		t.Fatalf("create = %d %+v", code, created)
	}

	tests := []struct {
		name string
		body any
		want int
	}{
		{"missing title", map[string]any{"body": "x"}, 422},
		{"missing body", map[string]any{"title": "x"}, 422},
		{"unknown field", map[string]any{"title": "x", "body": "y", "evil": 1}, 400},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if code, _ := e.do("POST", "/api/v1/notes", tt.body, nil); code != tt.want {
				t.Errorf("code = %d, want %d", code, tt.want)
			}
		})
	}

	if p := e.list("/api/v1/notes"); p.Total != 1 || len(p.Items) != 1 {
		t.Fatalf("list = total %d items %d", p.Total, len(p.Items))
	}

	var tags []string
	if code, _ := e.do("GET", "/api/v1/notes/tags", nil, &tags); code != 200 || len(tags) != 2 {
		t.Fatalf("tags = %d %v", code, tags)
	}

	if p := e.list("/api/v1/notes?tag=xss"); p.Total != 1 {
		t.Errorf("filter by tag: total = %d", p.Total)
	}
	if p := e.list("/api/v1/notes?tag=nope"); p.Total != 0 {
		t.Errorf("filter by missing tag: total = %d", p.Total)
	}
	if p := e.list("/api/v1/notes?q=svg"); p.Total != 1 {
		t.Errorf("filter by text: total = %d", p.Total)
	}

	idPath := "/api/v1/notes/1"
	var fetched struct {
		Title string `json:"title"`
	}
	if code, _ := e.do("GET", idPath, nil, &fetched); code != 200 || fetched.Title != "Reflected XSS" {
		t.Fatalf("get = %d %+v", code, fetched)
	}
	if code, _ := e.do("GET", "/api/v1/notes/99999", nil, nil); code != 404 {
		t.Errorf("get missing = %d, want 404", code)
	}

	var updated struct {
		Title string   `json:"title"`
		Tags  []string `json:"tags"`
	}
	upd := map[string]any{"title": "Reflected XSS v2", "body": "<img src=x onerror=alert(1)>", "tags": []string{"xss"}}
	if code, _ := e.do("PUT", idPath, upd, &updated); code != 200 || updated.Title != "Reflected XSS v2" || len(updated.Tags) != 1 {
		t.Fatalf("update = %d %+v", code, updated)
	}
	if code, _ := e.do("PUT", "/api/v1/notes/99999", upd, nil); code != 404 {
		t.Errorf("update missing = %d, want 404", code)
	}

	if code, _ := e.do("DELETE", idPath, nil, nil); code != 204 {
		t.Fatalf("delete = %d", code)
	}
	if code, _ := e.do("DELETE", idPath, nil, nil); code != 404 {
		t.Errorf("delete again = %d, want 404", code)
	}
	if p := e.list("/api/v1/notes"); p.Total != 0 {
		t.Errorf("after delete: total = %d", p.Total)
	}
}
