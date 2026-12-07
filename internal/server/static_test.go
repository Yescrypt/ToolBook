// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

// countingWriter counts WriteHeader calls on the underlying writer, since
// httptest.ResponseRecorder silently accepts a second WriteHeader call —
// unlike the real net/http server, it won't surface the "superfluous
// WriteHeader call" symptom this test guards against.
type countingWriter struct {
	http.ResponseWriter
	writeHeaderCalls int
}

func (w *countingWriter) WriteHeader(status int) {
	w.writeHeaderCalls++
	w.ResponseWriter.WriteHeader(status)
}

// TestMountStaticNotFoundFallback locks in a fix: serving 404.html through
// http.ServeContent must not also try to write its own (200) status after
// the handler already wrote 404 — that second WriteHeader call is what
// logged "superfluous WriteHeader call" on a real net/http server.
func TestMountStaticNotFoundFallback(t *testing.T) {
	assets := fstest.MapFS{
		"index.html": &fstest.MapFile{Data: []byte("<html>home</html>")},
		"404.html":   &fstest.MapFile{Data: []byte("<html>not found</html>")},
	}
	s := New(Config{AllowedHosts: map[string]struct{}{allowedHost: {}}, Version: "test"}, assets, nil, nil)

	req := httptest.NewRequest(http.MethodGet, "/does-not-exist", nil)
	req.Host = allowedHost
	cw := &countingWriter{ResponseWriter: httptest.NewRecorder()}
	s.mux.ServeHTTP(cw, req)

	rec := cw.ResponseWriter.(*httptest.ResponseRecorder)
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
	if body := rec.Body.String(); body != "<html>not found</html>" {
		t.Errorf("body = %q, want 404.html content", body)
	}
	if cw.writeHeaderCalls != 1 {
		t.Errorf("WriteHeader called %d times, want exactly 1 (a second call is the superfluous-WriteHeader bug)", cw.writeHeaderCalls)
	}
}

// TestMountStaticNotFoundFallbackIgnoresRange locks in a fix: a Range
// header aimed at the missing path must not leak into the 404.html
// response (a 206 partial 404 page, or a 416 "invalid range" body instead
// of the page) — it must always serve the whole 404 page with status 404.
func TestMountStaticNotFoundFallbackIgnoresRange(t *testing.T) {
	assets := fstest.MapFS{
		"index.html": &fstest.MapFile{Data: []byte("<html>home</html>")},
		"404.html":   &fstest.MapFile{Data: []byte("<html>not found</html>")},
	}
	s := New(Config{AllowedHosts: map[string]struct{}{allowedHost: {}}, Version: "test"}, assets, nil, nil)

	req := httptest.NewRequest(http.MethodGet, "/does-not-exist", nil)
	req.Host = allowedHost
	req.Header.Set("Range", "bytes=0-2")
	rec := httptest.NewRecorder()
	s.mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404 (not 206/416 from the stray Range header)", rec.Code)
	}
	if body := rec.Body.String(); body != "<html>not found</html>" {
		t.Errorf("body = %q, want the full 404.html content", body)
	}
}
