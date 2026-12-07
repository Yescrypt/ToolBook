// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package api_test

import (
	"testing"

	"github.com/Yescrypt/ToolBook/internal/sync"
	"github.com/zalando/go-keyring"
)

func TestSyncSettingsAPI(t *testing.T) {
	t.Parallel()
	e := newEnv(t)

	var got map[string]any
	if code, _ := e.do("GET", "/api/v1/settings/sync", nil, &got); code != 200 {
		t.Fatalf("get = %d %v", code, got)
	}
	if got["remote"] != "origin" || got["base"] != "main" || got["branch"] != "data-sync" || got["enabled"] != false {
		t.Fatalf("defaults = %v", got)
	}

	tests := []struct {
		name string
		body string
		want int
	}{
		{"ok", `{"enabled":true,"repo_path":"/home/user/ToolBook","time":"22:30"}`, 200},
		{"bad time", `{"time":"25:99"}`, 422},
		{"bad upstream", `{"upstream":"not-owner-slash-repo"}`, 422},
		{"empty remote", `{"remote":""}`, 422},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if code, _ := e.do("PUT", "/api/v1/settings/sync", tt.body, nil); code != tt.want {
				t.Fatalf("got %d, want %d", code, tt.want)
			}
		})
	}

	e.do("GET", "/api/v1/settings/sync", nil, &got)
	if got["repo_path"] != "/home/user/ToolBook" || got["time"] != "22:30" || got["enabled"] != true {
		t.Fatalf("not persisted: %v", got)
	}
}

func TestGithubTokenAPI(t *testing.T) {
	keyring.MockInit() // never touch the real OS keyring in tests
	t.Cleanup(sync.DisableGHFallbackForTest())
	e := newEnv(t)

	if code, _ := e.do("PUT", "/api/v1/settings/github-token", `{"token":""}`, nil); code != 422 {
		t.Fatalf("empty token = %d, want 422", code)
	}

	if code, _ := e.do("PUT", "/api/v1/settings/github-token", `{"token":"ghp_fake"}`, nil); code != 200 {
		t.Fatalf("set token = %d", code)
	}
	var got map[string]any
	e.do("GET", "/api/v1/settings/sync", nil, &got)
	if got["has_token"] != true {
		t.Fatalf("has_token = %v, want true", got["has_token"])
	}

	if code, _ := e.do("DELETE", "/api/v1/settings/github-token", nil, nil); code != 204 {
		t.Fatalf("delete token = %d", code)
	}
	e.do("GET", "/api/v1/settings/sync", nil, &got)
	if got["has_token"] != false {
		t.Fatalf("has_token after delete = %v, want false", got["has_token"])
	}
}

// The token is never present anywhere in the /settings/sync response body.
func TestGithubTokenNeverLeaksIntoSettings(t *testing.T) {
	keyring.MockInit()
	e := newEnv(t)
	if code, _ := e.do("PUT", "/api/v1/settings/github-token", `{"token":"super-secret-token"}`, nil); code != 200 {
		t.Fatalf("set token = %d", code)
	}
	var raw map[string]any
	code, resp := e.do("GET", "/api/v1/settings/sync", nil, &raw)
	if code != 200 {
		t.Fatalf("get = %d", code)
	}
	for k, v := range raw {
		if s, ok := v.(string); ok && s == "super-secret-token" {
			t.Fatalf("token leaked under field %q", k)
		}
	}
	_ = resp
}

func TestSyncRunAndStatusWithoutService(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	// newEnv's server has no sync.Service wired (Deps.Sync is nil).
	if code, _ := e.do("POST", "/api/v1/sync/run", nil, nil); code != 500 {
		t.Fatalf("run without service = %d, want 500", code)
	}
	var status map[string]any
	if code, _ := e.do("GET", "/api/v1/sync/status", nil, &status); code != 200 {
		t.Fatalf("status = %d", code)
	}
	if status["running"] != false {
		t.Fatalf("status = %v", status)
	}
}
