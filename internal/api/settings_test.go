// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package api_test

import "testing"

func TestSettings(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	var got map[string]string
	if code, _ := e.do("GET", "/api/v1/settings", nil, &got); code != 200 || got["port"] == "" {
		t.Fatalf("get = %d %v", code, got)
	}
	tests := []struct {
		name string
		body string
		want int
	}{
		{"ok", `{"port":"8443"}`, 200},
		{"unknown key", `{"nope":"1"}`, 400},
		{"injection", `{"wordlist":"a; rm -rf /"}`, 422},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if code, _ := e.do("PUT", "/api/v1/settings", tt.body, nil); code != tt.want {
				t.Fatalf("got %d, want %d", code, tt.want)
			}
		})
	}
	e.do("GET", "/api/v1/settings", nil, &got)
	if got["port"] != "8443" {
		t.Fatalf("not persisted: %v", got)
	}
}
