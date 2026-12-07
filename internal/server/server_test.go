// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package server

import (
	"bytes"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// allowedHost is the Host header every test request uses, independent of
// the random port httptest.NewServer actually binds to (hostCheck only
// cares about the header value, not the real listener address).
const allowedHost = "127.0.0.1:7777"

func testServer(t *testing.T) *Server {
	t.Helper()
	cfg := Config{
		Addr:         allowedHost,
		AllowedHosts: map[string]struct{}{allowedHost: {}, "localhost:7777": {}, "[::1]:7777": {}},
		Version:      "test",
	}
	return New(cfg, nil, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

// doRequest builds a request against ts with the Host header forced to
// allowedHost, since the real listener port is random.
func doRequest(t *testing.T, ts *httptest.Server, method, path string, body io.Reader, headers map[string]string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(method, ts.URL+path, body)
	if err != nil {
		t.Fatal(err)
	}
	req.Host = allowedHost
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })
	return resp
}

func TestHostCheck(t *testing.T) {
	s := testServer(t)
	ts := httptest.NewServer(s.Handler())
	defer ts.Close()

	tests := []struct {
		name string
		host string
		want int
	}{
		{"allowed 127.0.0.1", "127.0.0.1:7777", http.StatusOK},
		{"allowed localhost", "localhost:7777", http.StatusOK},
		{"allowed ipv6", "[::1]:7777", http.StatusOK},
		{"evil host", "evil.com", http.StatusMisdirectedRequest},
		{"wrong port", "127.0.0.1:9999", http.StatusMisdirectedRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequest(http.MethodGet, ts.URL+"/api/v1/health", nil)
			if err != nil {
				t.Fatal(err)
			}
			req.Host = tt.host
			resp, err := ts.Client().Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = resp.Body.Close() }()
			if resp.StatusCode != tt.want {
				t.Errorf("Host=%q: got %d, want %d", tt.host, resp.StatusCode, tt.want)
			}
		})
	}
}

func TestCSRF(t *testing.T) {
	s := testServer(t)
	ts := httptest.NewServer(s.Handler())
	defer ts.Close()

	t.Run("GET is never blocked", func(t *testing.T) {
		resp := doRequest(t, ts, http.MethodGet, "/api/v1/session", nil, nil)
		if resp.StatusCode != http.StatusOK {
			t.Errorf("got %d, want 200", resp.StatusCode)
		}
	})

	t.Run("POST without CSRF header is forbidden", func(t *testing.T) {
		resp := doRequest(t, ts, http.MethodPost, "/api/v1/session", strings.NewReader("{}"),
			map[string]string{"Content-Type": "application/json"})
		if resp.StatusCode != http.StatusForbidden {
			t.Errorf("got %d, want 403", resp.StatusCode)
		}
	})

	t.Run("POST with wrong CSRF token is forbidden", func(t *testing.T) {
		resp := doRequest(t, ts, http.MethodPost, "/api/v1/session", strings.NewReader("{}"), map[string]string{
			"Content-Type":    "application/json",
			"X-ToolBook-CSRF": "wrong-token",
		})
		if resp.StatusCode != http.StatusForbidden {
			t.Errorf("got %d, want 403", resp.StatusCode)
		}
	})

	t.Run("POST with correct token but disallowed Origin is forbidden", func(t *testing.T) {
		resp := doRequest(t, ts, http.MethodPost, "/api/v1/session", strings.NewReader("{}"), map[string]string{
			"Content-Type":    "application/json",
			"X-ToolBook-CSRF": s.csrfToken,
			"Origin":          "https://evil.com",
		})
		if resp.StatusCode != http.StatusForbidden {
			t.Errorf("got %d, want 403", resp.StatusCode)
		}
	})

	t.Run("POST with correct token and disallowed Content-Type is forbidden", func(t *testing.T) {
		resp := doRequest(t, ts, http.MethodPost, "/api/v1/session", strings.NewReader("<xml/>"), map[string]string{
			"Content-Type":    "text/xml",
			"X-ToolBook-CSRF": s.csrfToken,
		})
		if resp.StatusCode != http.StatusForbidden {
			t.Errorf("got %d, want 403", resp.StatusCode)
		}
	})

	t.Run("POST with correct token, origin and content-type is not blocked by CSRF", func(t *testing.T) {
		resp := doRequest(t, ts, http.MethodPost, "/api/v1/session", strings.NewReader("{}"), map[string]string{
			"Content-Type":    "application/json",
			"X-ToolBook-CSRF": s.csrfToken,
			"Origin":          "http://" + allowedHost,
		})
		if resp.StatusCode == http.StatusForbidden {
			t.Errorf("got 403, want CSRF to pass (no POST handler registered, any non-403 is fine)")
		}
	})
}

// TestCSRFDevOrigins locks in the `next dev` proxy escape hatch (SPEC
// §16.1): an Origin in DevOrigins passes the CSRF check even though it's
// never in AllowedHosts (the Host-header check stays untouched).
func TestCSRFDevOrigins(t *testing.T) {
	cfg := Config{
		Addr:         allowedHost,
		AllowedHosts: map[string]struct{}{allowedHost: {}},
		DevOrigins:   map[string]struct{}{"localhost:3000": {}},
		Version:      "test",
	}
	s := New(cfg, nil, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ts := httptest.NewServer(s.Handler())
	defer ts.Close()

	t.Run("dev origin passes", func(t *testing.T) {
		resp := doRequest(t, ts, http.MethodPost, "/api/v1/session", strings.NewReader("{}"), map[string]string{
			"Content-Type":    "application/json",
			"X-ToolBook-CSRF": s.csrfToken,
			"Origin":          "http://localhost:3000",
		})
		if resp.StatusCode == http.StatusForbidden {
			t.Errorf("got 403, want the dev origin to pass CSRF")
		}
	})

	t.Run("other origins still rejected", func(t *testing.T) {
		resp := doRequest(t, ts, http.MethodPost, "/api/v1/session", strings.NewReader("{}"), map[string]string{
			"Content-Type":    "application/json",
			"X-ToolBook-CSRF": s.csrfToken,
			"Origin":          "https://evil.com",
		})
		if resp.StatusCode != http.StatusForbidden {
			t.Errorf("got %d, want 403", resp.StatusCode)
		}
	})

	t.Run("a production config (nil DevOrigins) never widens", func(t *testing.T) {
		prod := testServer(t) // DevOrigins is nil here, as in a real --port-only run
		pts := httptest.NewServer(prod.Handler())
		defer pts.Close()
		resp := doRequest(t, pts, http.MethodPost, "/api/v1/session", strings.NewReader("{}"), map[string]string{
			"Content-Type":    "application/json",
			"X-ToolBook-CSRF": prod.csrfToken,
			"Origin":          "http://localhost:3000",
		})
		if resp.StatusCode != http.StatusForbidden {
			t.Errorf("got %d, want 403 — the dev origin must never pass without --data-dir-repo setting DevOrigins", resp.StatusCode)
		}
	})
}

func TestSecurityHeaders(t *testing.T) {
	s := testServer(t)
	ts := httptest.NewServer(s.Handler())
	defer ts.Close()

	resp := doRequest(t, ts, http.MethodGet, "/api/v1/health", nil, nil)

	want := map[string]string{
		"X-Content-Type-Options":       "nosniff",
		"Referrer-Policy":              "no-referrer",
		"X-Frame-Options":              "DENY",
		"Cross-Origin-Opener-Policy":   "same-origin",
		"Cross-Origin-Resource-Policy": "same-origin",
		"Cache-Control":                "no-store",
	}
	for header, value := range want {
		if got := resp.Header.Get(header); got != value {
			t.Errorf("header %s = %q, want %q", header, got, value)
		}
	}
	if resp.Header.Get("Content-Security-Policy") == "" {
		t.Error("missing Content-Security-Policy header")
	}
}

func TestBodyLimit(t *testing.T) {
	s := testServer(t)
	echo := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, err := io.Copy(io.Discard, r.Body)
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			w.WriteHeader(http.StatusRequestEntityTooLarge)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	wrapped := s.bodyLimit(echo)

	t.Run("under limit passes", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/tools", bytes.NewReader(make([]byte, 1024)))
		rec := httptest.NewRecorder()
		wrapped.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Errorf("got %d, want 200", rec.Code)
		}
	})

	t.Run("over limit is rejected", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/tools", bytes.NewReader(make([]byte, defaultAPIBodyLimit+1)))
		rec := httptest.NewRecorder()
		wrapped.ServeHTTP(rec, req)
		if rec.Code != http.StatusRequestEntityTooLarge {
			t.Errorf("got %d, want 413", rec.Code)
		}
	})

	t.Run("non-API path is not limited", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/some/static/path", bytes.NewReader(make([]byte, defaultAPIBodyLimit+1)))
		rec := httptest.NewRecorder()
		wrapped.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Errorf("got %d, want 200 (no limit applied outside /api/v1/)", rec.Code)
		}
	})
}
