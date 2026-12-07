// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package api_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestListCommands(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	tests := []struct {
		name  string
		query string
		want  []string
	}{
		{"all", "", []string{idScan, idSweep, idVuln}},
		{"category", "?category=enum", []string{idVuln}},
		{"q", "?q=vulnerability", []string{idVuln}},
		{"tags", "?tags=beginner", []string{idSweep}},
		{"tags any-of", "?tags=beginner,noisy", []string{idSweep, idVuln}},
		{"invalid tag ignored", "?tags=bogus", []string{idScan, idSweep, idVuln}},
		{"risk", "?risk=attack", []string{idVuln}},
		{"invalid risk ignored", "?risk=bogus", []string{idScan, idSweep, idVuln}},
		{"target without match_only does not filter", "?target=cidr", []string{idScan, idSweep, idVuln}},
		{"target with match_only", "?target=cidr&match_only=true", []string{idSweep}},
		{"target with match_only=1", "?target=ip&match_only=1", []string{idScan}},
		{"combined", "?category=scan&risk=noisy", []string{idScan}},
		{"no match", "?q=zzzz", []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := e.list("/api/v1/tools/nmap/commands" + tt.query)
			got := p.ids()
			slices.Sort(got)
			if !slices.Equal(got, tt.want) {
				t.Errorf("ids = %v, want %v", got, tt.want)
			}
			if p.Total != len(tt.want) {
				t.Errorf("total = %d", p.Total)
			}
		})
	}
	if code, _ := e.do("GET", "/api/v1/tools/nope/commands", nil, nil); code != 404 {
		t.Errorf("missing tool = %d", code)
	}
}

func TestListCommandsPagination(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	for i := 0; i < 105; i++ {
		c := seedCmd(fmt.Sprintf("01K%023d", i), "scan", "bulk", fmt.Sprintf("nmap -p %d 10.0.0.1", i+1000), "noisy", "ip", "real")
		if err := e.st.CreateCommand(t.Context(), "nmap", c); err != nil {
			t.Fatal(err)
		}
	}
	p1 := e.list("/api/v1/tools/nmap/commands")
	p2 := e.list("/api/v1/tools/nmap/commands?page=2")
	p3 := e.list("/api/v1/tools/nmap/commands?page=3")
	if p1.Total != 108 || p1.Pages != 2 || len(p1.Items) != 100 || p1.PerPage != 100 {
		t.Errorf("page1 total=%d pages=%d items=%d", p1.Total, p1.Pages, len(p1.Items))
	}
	if len(p2.Items) != 8 || p2.Page != 2 || len(p3.Items) != 0 {
		t.Errorf("page2 items=%d page3 items=%d", len(p2.Items), len(p3.Items))
	}
	seen := map[string]bool{}
	for _, id := range append(p1.ids(), p2.ids()...) {
		if seen[id] {
			t.Fatalf("id %s on two pages", id)
		}
		seen[id] = true
	}
	// per_page from the client is ignored.
	if p := e.list("/api/v1/tools/nmap/commands?per_page=5"); len(p.Items) != 100 {
		t.Errorf("per_page honored: %d items", len(p.Items))
	}
}

func TestCreateCommand(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	path := "/api/v1/tools/nmap/commands"

	var created struct {
		ID, Command string
	}
	code, _ := e.do("POST", path, validCommandBody("scan", "nmap -sS -p 80 10.0.0.1"), &created)
	if code != 201 || len(created.ID) != 26 {
		t.Fatalf("create = %d %+v", code, created)
	}
	if r := e.row(`SELECT source, tool_slug, dirty FROM commands WHERE id=?`, created.ID); r == nil || r[0] != "local" || r[1] != "nmap" {
		t.Errorf("row = %v", r)
	}
	var got struct{ Command string }
	if code, _ := e.do("GET", "/api/v1/commands/"+created.ID, nil, &got); code != 200 || got.Command != "nmap -sS -p 80 10.0.0.1" {
		t.Errorf("GET created = %d %+v", code, got)
	}

	bad := func(mut func(map[string]any)) map[string]any {
		b := validCommandBody("scan", "nmap -sT -p 22 10.0.0.1")
		mut(b)
		return b
	}
	tests := []struct {
		name string
		path string
		body any
		want int
	}{
		{"unknown category", path, bad(func(b map[string]any) { b["category"] = "ghost" }), 422},
		{"HTML in title", path, bad(func(b map[string]any) { b["title"] = map[string]string{"en": "<script>alert(1)</script>", "uz": "x"} }), 422},
		{"real IP", path, bad(func(b map[string]any) { b["command"] = "nmap 8.8.8.8" }), 422},
		{"real domain", path, bad(func(b map[string]any) { b["command"] = "nmap realtarget.org" }), 422},
		{"unknown placeholder", path, bad(func(b map[string]any) { b["command"] = "nmap {{BOGUS}}" }), 422},
		{"no title or explanation", path, bad(func(b map[string]any) { delete(b, "title"); delete(b, "explanation") }), 422},
		{"invalid risk", path, bad(func(b map[string]any) { b["risk"] = "extreme" }), 422},
		{"unknown field", path, bad(func(b map[string]any) { b["id"] = "x"; b["evil"] = 1 }), 400},
		{"duplicate exact", path, validCommandBody("scan", "nmap -sV -Pn 10.0.0.1"), 409},
		{"duplicate whitespace-normalized", path, validCommandBody("enum", "nmap   -sV\t-Pn  10.0.0.1 "), 409},
		{"duplicate of just-created", path, validCommandBody("scan", "nmap -sS -p 80 10.0.0.1"), 409},
		{"same text in another tool is fine", "/api/v1/tools/curl/commands", validCommandBody("http", "nmap -sV -Pn 10.0.0.1"), 201},
		{"missing tool", "/api/v1/tools/nope/commands", validCommandBody("scan", "x"), 404},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if code, resp := e.do("POST", tt.path, tt.body, nil); code != tt.want {
				t.Errorf("code = %d, want %d (%s)", code, tt.want, resp.Header.Get("Content-Type"))
			}
		})
	}
}

func TestCreateCommandSingleLanguage(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	b := validCommandBody("scan", "nmap -sU -p 53 10.0.0.1")
	b["title"] = map[string]string{"en": "English only"}
	b["explanation"] = map[string]any{"en": map[string]string{"summary": "s"}}
	// SPEC §11: one language is enough (missing translation is only a warning).
	if code, _ := e.do("POST", "/api/v1/tools/nmap/commands", b, nil); code != 201 {
		t.Errorf("single-language command = %d, want 201", code)
	}
}

func TestSanitizeOnWrite(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	b := validCommandBody("scan", "nmap -sT -p 25 10.0.0.1\x00\x1b[31m")
	var created struct{ ID, Command string }
	code, _ := e.do("POST", "/api/v1/tools/nmap/commands", b, &created)
	if code == 201 && strings.ContainsAny(created.Command, "\x00\x1b") {
		t.Errorf("control characters survived sanitization: %q", created.Command)
	}
}

func TestGetCommand(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	var c struct {
		ID, Command, Category, Risk string
	}
	if code, _ := e.do("GET", "/api/v1/commands/"+idScan, nil, &c); code != 200 || c.ID != idScan || c.Risk != "noisy" || c.Category != "scan" {
		t.Errorf("get = %d %+v", code, c)
	}
	if code, _ := e.do("GET", "/api/v1/commands/01JNOPE", nil, nil); code != 404 {
		t.Errorf("missing = %d", code)
	}
}

func TestPatchCommand(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	path := "/api/v1/commands/" + idScan

	var got struct {
		Risk    string
		Updated string
		Title   struct{ EN string }
	}
	code, _ := e.do("PATCH", path, map[string]any{"risk": "attack", "title": map[string]string{"en": "Renamed", "uz": "Nomi"}}, &got)
	if code != 200 || got.Risk != "attack" || got.Title.EN != "Renamed" {
		t.Fatalf("patch = %d %+v", code, got)
	}
	r := e.row(`SELECT source, dirty, risk, title_en FROM commands WHERE id=?`, idScan)
	if r[0] != "override" || r[1] != int64(1) || r[2] != int64(2) || r[3] != "Renamed" {
		t.Errorf("row = %v, want override/dirty/risk=2", r)
	}
	// Untouched fields survive a partial patch.
	var after struct{ Command string }
	e.do("GET", path, nil, &after)
	if after.Command != "nmap -sV -Pn 10.0.0.1" {
		t.Errorf("command changed by unrelated patch: %q", after.Command)
	}
	// A local command stays local.
	var created struct{ ID string }
	e.do("POST", "/api/v1/tools/nmap/commands", validCommandBody("scan", "nmap -sT 10.0.0.1"), &created)
	e.do("PATCH", "/api/v1/commands/"+created.ID, map[string]any{"risk": "passive"}, nil)
	if r := e.row(`SELECT source FROM commands WHERE id=?`, created.ID); r[0] != "local" {
		t.Errorf("local command source after patch = %v", r[0])
	}

	tests := []struct {
		name string
		id   string
		body any
		want int
	}{
		{"conflicting command text", idScan, map[string]any{"command": "nmap -sn 10.0.0.0/24"}, 409},
		{"unknown category", idScan, map[string]any{"category": "ghost"}, 422},
		{"bad risk", idScan, map[string]any{"risk": "x"}, 422},
		{"real IP", idScan, map[string]any{"command": "nmap 1.1.1.1"}, 422},
		{"unknown field", idScan, map[string]any{"evil": 1}, 400},
		{"missing", "01JNOPE", map[string]any{"risk": "noisy"}, 404},
		{"self-same command text ok", idSweep, map[string]any{"command": "nmap -sn 10.0.0.0/24"}, 200},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if code, _ := e.do("PATCH", "/api/v1/commands/"+tt.id, tt.body, nil); code != tt.want {
				t.Errorf("code = %d, want %d", code, tt.want)
			}
		})
	}
}

func TestDeleteCommand(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	var created struct{ ID string }
	e.do("POST", "/api/v1/tools/nmap/commands", validCommandBody("scan", "nmap -sT 10.0.0.1"), &created)

	if code, _ := e.do("DELETE", "/api/v1/commands/"+created.ID, nil, nil); code != 204 {
		t.Fatalf("delete local = %d", code)
	}
	if r := e.row(`SELECT 1 FROM commands WHERE id=?`, created.ID); r != nil {
		t.Errorf("local command row still present")
	}
	if code, _ := e.do("DELETE", "/api/v1/commands/"+idScan, nil, nil); code != 204 {
		t.Fatalf("delete core = %d", code)
	}
	if r := e.row(`SELECT deleted, dirty FROM commands WHERE id=?`, idScan); r == nil || r[0] != int64(1) || r[1] != int64(1) {
		t.Errorf("core tombstone = %v", r)
	}
	for _, id := range []string{idScan, created.ID} {
		if code, _ := e.do("GET", "/api/v1/commands/"+id, nil, nil); code != 404 {
			t.Errorf("GET deleted %s = %d", id, code)
		}
		if code, _ := e.do("DELETE", "/api/v1/commands/"+id, nil, nil); code != 404 {
			t.Errorf("re-DELETE %s = %d", id, code)
		}
	}
	if p := e.list("/api/v1/tools/nmap/commands"); p.Total != 2 {
		t.Errorf("list total after delete = %d, want 2", p.Total)
	}
	// Tombstoned command text can be re-added (unique index is partial on deleted=0).
	if code, _ := e.do("POST", "/api/v1/tools/nmap/commands", validCommandBody("scan", "nmap -sV -Pn 10.0.0.1"), nil); code != 201 {
		t.Errorf("re-create after tombstone = %d, want 201", code)
	}
}

func TestCheckDuplicate(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	type resp struct {
		Duplicate *string  `json:"duplicate"`
		Near      []string `json:"near"`
	}
	tests := []struct {
		name     string
		tool     string
		command  string
		wantCode int
		wantDup  string
		wantNear []string
	}{
		{"exact", "nmap", "nmap -sV -Pn 10.0.0.1", 200, idScan, []string{}},
		{"exact with whitespace", "nmap", "  nmap  -sV   -Pn 10.0.0.1\n", 200, idScan, []string{}},
		{"near: flags reordered", "nmap", "nmap -Pn -sV 10.0.0.1", 200, "", []string{idScan}},
		{"none", "nmap", "nmap -A 10.0.0.9", 200, "", []string{}},
		{"other tool has no dup", "curl", "nmap -sV -Pn 10.0.0.1", 200, "", []string{}},
		{"missing tool", "nope", "x", 404, "", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var r resp
			code, _ := e.do("POST", "/api/v1/commands/check-duplicate", map[string]string{"tool": tt.tool, "command": tt.command}, &r)
			if code != tt.wantCode {
				t.Fatalf("code = %d", code)
			}
			if tt.wantCode != 200 {
				return
			}
			if tt.wantDup == "" && r.Duplicate != nil || tt.wantDup != "" && (r.Duplicate == nil || *r.Duplicate != tt.wantDup) {
				t.Errorf("duplicate = %v, want %q", r.Duplicate, tt.wantDup)
			}
			if !slices.Equal(r.Near, tt.wantNear) {
				t.Errorf("near = %v, want %v", r.Near, tt.wantNear)
			}
		})
	}
	if code, _ := e.do("POST", "/api/v1/commands/check-duplicate", `{"tool":"nmap","x":1}`, nil); code != 400 {
		t.Errorf("unknown field = %d, want 400", code)
	}
	// check-duplicate must not be shadowed by /commands/{id}.
	if code, _ := e.do("GET", "/api/v1/commands/check-duplicate", nil, nil); code != 404 && code != 405 {
		t.Errorf("GET check-duplicate = %d", code)
	}
}
