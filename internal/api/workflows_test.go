// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package api_test

import "testing"

func TestWorkflowAPI(t *testing.T) {
	e := newEnv(t)
	step := func(id string) map[string]any { return map[string]any{"order": 1, "command_id": id} }
	inline := map[string]any{"order": 2, "inline": map[string]any{"command": "echo {{IP}}"}}
	mk := func(slug, risk string, steps ...map[string]any) map[string]any {
		return map[string]any{"slug": slug, "title": map[string]string{"en": "T"}, "risk": risk, "steps": steps}
	}
	cases := []struct {
		name string
		body map[string]any
		want int
	}{
		{"ok", mk("ok", "attack", step(idVuln), inline), 201},
		{"risk below step", mk("low", "noisy", step(idVuln)), 422},
		{"missing ref", mk("ref", "attack", step("01JNOPE")), 422},
		{"both set", mk("both", "attack", map[string]any{"order": 1, "command_id": idScan, "inline": map[string]any{"command": "x"}}), 422},
		{"neither", mk("none", "attack", map[string]any{"order": 1}), 422},
		{"bad slug", mk("Bad Slug", "attack", inline), 422},
		{"no title", map[string]any{"slug": "nt", "risk": "passive", "steps": []any{}}, 422},
		{"duplicate", mk("ok", "attack", inline), 409},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if code, _ := e.do("POST", "/api/v1/workflows", tc.body, nil); code != tc.want {
				t.Fatalf("code %d, want %d", code, tc.want)
			}
		})
	}
	var got map[string]any
	if code, _ := e.do("GET", "/api/v1/workflows/ok", nil, &got); code != 200 || got["source"] != "local" {
		t.Fatalf("get: %d %v", code, got)
	}
	var list []map[string]any
	if code, _ := e.do("GET", "/api/v1/workflows", nil, &list); code != 200 || len(list) != 1 {
		t.Fatalf("list: %d %v", code, list)
	}
	if code, _ := e.do("PATCH", "/api/v1/workflows/ok", map[string]any{"risk": "passive"}, nil); code != 422 {
		t.Fatalf("patch lowering risk: %d", code)
	}
	if code, _ := e.do("PATCH", "/api/v1/workflows/ok", map[string]any{"title": map[string]string{"en": "New"}}, nil); code != 200 {
		t.Fatalf("patch: %d", code)
	}
	if code, _ := e.do("DELETE", "/api/v1/workflows/ok", nil, nil); code != 204 {
		t.Fatalf("delete: %d", code)
	}
	if code, _ := e.do("GET", "/api/v1/workflows/ok", nil, nil); code != 404 {
		t.Fatalf("get after delete: %d", code)
	}
}
