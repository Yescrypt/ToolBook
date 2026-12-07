// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package api_test

import (
	"strings"
	"testing"
)

func TestImportParseFormatCommit(t *testing.T) {
	t.Parallel()
	e := newEnv(t)

	messy := "```json\n[{cmd: 'nmap -Pn {IP}', desc: 'Skips host discovery', risk: 'medium'},]\n```"
	var parsed struct {
		Format  string `json:"format"`
		Summary struct {
			Total int `json:"total"`
			Error int `json:"error"`
		} `json:"summary"`
		Items []struct {
			Status  string         `json:"status"`
			Command map[string]any `json:"command"`
		} `json:"items"`
		Fixes []any `json:"fixes"`
	}
	body := map[string]any{"text": messy, "tool": "nmap", "default_category": "scan", "default_risk": "noisy"}
	if code, _ := e.do("POST", "/api/v1/import/parse", body, &parsed); code != 200 {
		t.Fatalf("parse = %d", code)
	}
	if parsed.Format != "array" || parsed.Summary.Total != 1 || parsed.Summary.Error != 0 || len(parsed.Fixes) == 0 {
		t.Fatalf("parsed = %+v", parsed)
	}
	if parsed.Items[0].Command["command"] != "nmap -Pn {{IP}}" {
		t.Fatalf("command = %v", parsed.Items[0].Command["command"])
	}

	var formatted struct {
		FormattedText string `json:"formatted_text"`
	}
	if code, _ := e.do("POST", "/api/v1/import/format", map[string]any{"text": "{a:1,}"}, &formatted); code != 200 || !strings.Contains(formatted.FormattedText, `"a": 1`) {
		t.Fatalf("format = %v", formatted)
	}

	commit := map[string]any{"tool": "nmap", "items": []any{parsed.Items[0].Command}, "on_duplicate": "skip"}
	var res struct{ Added, Skipped int }
	if code, _ := e.do("POST", "/api/v1/import/commit", commit, &res); code != 200 || res.Added != 1 {
		t.Fatalf("commit = %d %+v", code, res)
	}
	// the new command really is in the tool (re-importing now skips it)
	if code, _ := e.do("POST", "/api/v1/import/commit", commit, &res); code != 200 || res.Added != 0 || res.Skipped != 1 {
		t.Fatalf("second commit = %d %+v", code, res)
	}

	var prompt struct{ Prompt string }
	if code, _ := e.do("GET", "/api/v1/import/ai-prompt?tool=nmap&lang=en", nil, &prompt); code != 200 || !strings.Contains(prompt.Prompt, "scan") {
		t.Fatalf("ai-prompt = %v", prompt)
	}
}

func TestImportRejections(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	cases := []struct {
		name, path string
		body       any
		want       int
	}{
		{"unparseable", "/api/v1/import/parse", map[string]any{"text": "no json here"}, 422},
		{"bad risk", "/api/v1/import/parse", map[string]any{"text": "[]", "default_risk": "yolo"}, 422},
		{"bad slug", "/api/v1/import/commit", map[string]any{"tool": "Bad Slug"}, 422},
		{"bad duplicate mode", "/api/v1/import/commit", map[string]any{"tool": "nmap", "on_duplicate": "x"}, 422},
		{"unknown field", "/api/v1/import/format", map[string]any{"nope": 1}, 400},
	}
	for _, tc := range cases {
		if code, _ := e.do("POST", tc.path, tc.body, nil); code != tc.want {
			t.Errorf("%s: got %d, want %d", tc.name, code, tc.want)
		}
	}
	// no CSRF header → refused like every other mutation
	e.csrf = ""
	if code, _ := e.do("POST", "/api/v1/import/parse", `{"text":"[]"}`, nil); code != 403 {
		t.Errorf("without CSRF: got %d, want 403", code)
	}
}
