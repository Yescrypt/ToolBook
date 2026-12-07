// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package api_test

import (
	"testing"
)

func TestFavorites(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	body := func(id string) map[string]string { return map[string]string{"command_id": id} }

	if p := e.list("/api/v1/favorites"); p.Total != 0 {
		t.Fatalf("initial total = %d", p.Total)
	}
	var first, second struct {
		Added string `json:"added"`
	}
	if code, _ := e.do("POST", "/api/v1/favorites", body(idScan), &first); code != 201 || first.Added == "" {
		t.Fatalf("add = %d %+v", code, first)
	}
	// idempotent
	if code, _ := e.do("POST", "/api/v1/favorites", body(idScan), &second); code != 201 || second.Added != first.Added {
		t.Errorf("double add = %d added %q vs %q", code, second.Added, first.Added)
	}
	e.do("POST", "/api/v1/favorites", body(idCurl), nil)
	if r := e.row(`SELECT COUNT(*) FROM favorites`); r[0] != int64(2) {
		t.Errorf("favorites rows = %v, want 2", r[0])
	}

	p := e.list("/api/v1/favorites")
	if p.Total != 2 || len(p.Items) != 2 {
		t.Fatalf("list = total %d items %d", p.Total, len(p.Items))
	}
	for _, it := range p.Items {
		if it["tool_slug"] == nil || it["tool_name"] == nil || it["added"] == nil || it["command"] == nil {
			t.Errorf("incomplete item %v", it)
		}
	}

	tests := []struct {
		name   string
		method string
		path   string
		body   any
		want   int
	}{
		{"favorite nonexistent command", "POST", "/api/v1/favorites", body("01JNOPE"), 404},
		{"unknown field", "POST", "/api/v1/favorites", map[string]string{"command_id": idScan, "x": "y"}, 400},
		{"empty body id", "POST", "/api/v1/favorites", body(""), 404},
		{"remove not-a-favorite", "DELETE", "/api/v1/favorites/" + idSweep, nil, 404},
		{"remove", "DELETE", "/api/v1/favorites/" + idCurl, nil, 204},
		{"remove again", "DELETE", "/api/v1/favorites/" + idCurl, nil, 404},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if code, _ := e.do(tt.method, tt.path, tt.body, nil); code != tt.want {
				t.Errorf("code = %d, want %d", code, tt.want)
			}
		})
	}
	if p := e.list("/api/v1/favorites"); p.Total != 1 || p.Items[0]["id"] != idScan {
		t.Errorf("after remove: %v", p.ids())
	}

	// A deleted command is silently excluded from the listing.
	if code, _ := e.do("DELETE", "/api/v1/commands/"+idScan, nil, nil); code != 204 {
		t.Fatal("delete command")
	}
	if p := e.list("/api/v1/favorites"); p.Total != 0 || len(p.Items) != 0 {
		t.Errorf("deleted command still listed: %v", p.ids())
	}
	if code, _ := e.do("POST", "/api/v1/favorites", body(idScan), nil); code != 404 {
		t.Errorf("favorite deleted command = %d, want 404", code)
	}
}

func TestHistory(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	body := func(id string) map[string]string { return map[string]string{"command_id": id} }

	if p := e.list("/api/v1/history"); p.Total != 0 {
		t.Fatalf("initial total = %d", p.Total)
	}
	var h struct {
		HistoryID int64  `json:"history_id"`
		CommandID string `json:"command_id"`
		CopiedAt  string `json:"copied_at"`
	}
	if code, _ := e.do("POST", "/api/v1/history", body(idScan), &h); code != 201 || h.HistoryID == 0 || h.CommandID != idScan || h.CopiedAt == "" {
		t.Fatalf("add = %d %+v", code, h)
	}
	e.do("POST", "/api/v1/history", body(idScan), nil) // repeated copies are separate rows
	e.do("POST", "/api/v1/history", body(idCurl), nil)

	p := e.list("/api/v1/history")
	if p.Total != 3 || len(p.Items) != 3 {
		t.Fatalf("list total=%d items=%d", p.Total, len(p.Items))
	}
	if p.Items[0]["id"] != idCurl {
		t.Errorf("newest first: got %v", p.Items[0]["id"])
	}
	if p.Items[0]["history_id"] == nil || p.Items[0]["copied_at"] == nil || p.Items[0]["tool_slug"] != "curl" {
		t.Errorf("item = %v", p.Items[0])
	}

	if code, _ := e.do("POST", "/api/v1/history", body("01JNOPE"), nil); code != 404 {
		t.Errorf("history nonexistent = %d, want 404", code)
	}
	if code, _ := e.do("POST", "/api/v1/history", `{"command_id":"x","evil":1}`, nil); code != 400 {
		t.Errorf("unknown field = %d, want 400", code)
	}

	// Deleted commands vanish from the listing.
	e.do("DELETE", "/api/v1/commands/"+idCurl, nil, nil)
	if p := e.list("/api/v1/history"); p.Total != 2 {
		t.Errorf("total after delete = %d, want 2", p.Total)
	}

	if code, _ := e.do("DELETE", "/api/v1/history", nil, nil); code != 204 {
		t.Fatalf("clear = %d", code)
	}
	if r := e.row(`SELECT COUNT(*) FROM history`); r[0] != int64(0) {
		t.Errorf("history rows after clear = %v", r[0])
	}
	if p := e.list("/api/v1/history"); p.Total != 0 {
		t.Errorf("total after clear = %d", p.Total)
	}
	if code, _ := e.do("DELETE", "/api/v1/history", nil, nil); code != 204 {
		t.Errorf("clear when empty = %d, want 204", code)
	}
}
