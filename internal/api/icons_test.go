// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package api_test

import (
	"bytes"
	"image"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func (e *env) putIcon(slug string, content []byte) (int, string) {
	e.t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("file", "icon")
	_, _ = fw.Write(content)
	_ = mw.Close()
	req, _ := http.NewRequest("PUT", e.ts.URL+"/api/v1/tools/"+slug+"/icon", &buf)
	req.Host = testHost
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("X-ToolBook-CSRF", e.csrf)
	resp, err := e.ts.Client().Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

func pngBytes(w, h int) []byte {
	var b bytes.Buffer
	_ = png.Encode(&b, image.NewRGBA(image.Rect(0, 0, w, h)))
	return b.Bytes()
}

// rawGet returns status, body and headers (do() decodes JSON only).
func (e *env) rawGet(path string) (int, string, http.Header) {
	e.t.Helper()
	req, _ := http.NewRequest("GET", e.ts.URL+path, nil)
	req.Host = testHost
	resp, err := e.ts.Client().Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b), resp.Header
}

func TestIconGet(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	tests := []struct {
		name, patch, wantBody string
	}{
		{"letter default", ``, `>NM<`},
		{"simpleicons", `{"icon":{"type":"simpleicons","value":"placeholder"}}`, `<circle`},
		{"simpleicons stale falls back to letter", ``, `>NM<`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.patch != "" {
				if code, _ := e.do("PATCH", "/api/v1/tools/nmap", tt.patch, nil); code != 200 {
					t.Fatalf("patch = %d", code)
				}
			} else if tt.name != "letter default" {
				if _, err := e.db.Exec(`UPDATE tools SET icon_type='simpleicons', icon_value='gone-slug' WHERE slug='nmap'`); err != nil {
					t.Fatal(err)
				}
			}
			code, body, h := e.rawGet("/api/v1/tools/nmap/icon")
			if code != 200 || !strings.Contains(body, tt.wantBody) || h.Get("Content-Type") != "image/svg+xml" ||
				h.Get("Content-Security-Policy") != "default-src 'none'; style-src 'unsafe-inline'; sandbox" {
				t.Fatalf("got %d %q %v", code, body, h)
			}
		})
	}
	if code, _, _ := e.rawGet("/api/v1/tools/nope/icon"); code != 404 {
		t.Fatalf("missing tool = %d", code)
	}
}

func TestIconPatchValidation(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	tests := []struct {
		name, body string
		want       int
	}{
		{"upload refused", `{"icon":{"type":"upload","value":"png"}}`, 422},
		{"unknown simpleicons", `{"icon":{"type":"simpleicons","value":"no-such-icon"}}`, 422},
		{"bad type", `{"icon":{"type":"emoji"}}`, 400},
		{"letter ok", `{"icon":{"type":"letter"}}`, 200},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if code, _ := e.do("PATCH", "/api/v1/tools/nmap", tt.body, nil); code != tt.want {
				t.Fatalf("got %d, want %d", code, tt.want)
			}
		})
	}
}

func TestIconPut(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	tests := []struct {
		name    string
		slug    string
		content []byte
		want    int
		ext     string
	}{
		{"png", "nmap", pngBytes(8, 8), 200, "png"},
		{"svg replaces png", "nmap", []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1 1"><script>alert(1)</script><rect width="1" height="1"/></svg>`), 200, "svg"},
		{"webp", "curl", append(append([]byte("RIFF\x00\x00\x00\x00WEBP"), "VP8 "...), 0, 0, 0, 0), 200, "webp"},
		{"not an image", "nmap", []byte("hello world"), 422, ""},
		{"png too big", "nmap", pngBytes(1025, 4), 422, ""},
		{"corrupt png", "nmap", []byte("\x89PNG\r\n\x1a\ngarbage"), 422, ""},
		{"unknown tool", "nope", pngBytes(2, 2), 404, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, body := e.putIcon(tt.slug, tt.content)
			if code != tt.want {
				t.Fatalf("got %d (%s), want %d", code, body, tt.want)
			}
			if tt.ext == "" {
				return
			}
			dir := filepath.Join(e.dir, "uploads", "icons")
			if _, err := os.Stat(filepath.Join(dir, tt.slug+"."+tt.ext)); err != nil {
				t.Fatal(err)
			}
			if tt.ext == "svg" {
				if _, err := os.Stat(filepath.Join(dir, "nmap.png")); err == nil {
					t.Fatal("stale png not removed")
				}
				_, got, h := e.rawGet("/api/v1/tools/nmap/icon")
				if strings.Contains(got, "script") || !strings.Contains(got, "<rect") || h.Get("Content-Type") != "image/svg+xml" {
					t.Fatalf("served %q", got)
				}
			}
		})
	}
	code, got, h := e.rawGet("/api/v1/tools/curl/icon")
	if code != 200 || h.Get("Content-Type") != "image/webp" || !strings.HasPrefix(got, "RIFF") {
		t.Fatalf("webp serve: %d %v", code, h)
	}
}

func TestIconSearch(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	tests := []struct {
		path string
		want int
		n    int
	}{
		{"/api/v1/icons/simpleicons/search?q=PLACEHOLD", 200, 1},
		{"/api/v1/icons/simpleicons/search?q=zzzz-nothing", 200, 0},
		{"/api/v1/icons/simpleicons/search?q=", 400, 0},
		{"/api/v1/icons/simpleicons/search", 400, 0},
	}
	for _, tt := range tests {
		var out struct {
			Items []string `json:"items"`
		}
		code, _ := e.do("GET", tt.path, nil, &out)
		if code != tt.want || (code == 200 && len(out.Items) != tt.n) {
			t.Errorf("%s = %d %v", tt.path, code, out.Items)
		}
	}
}

func TestSimpleIconGet(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	code, body, h := e.rawGet("/api/v1/icons/simpleicons/placeholder")
	if code != 200 || !strings.Contains(body, "<circle") || h.Get("Content-Type") != "image/svg+xml" ||
		h.Get("Content-Security-Policy") != "default-src 'none'; style-src 'unsafe-inline'; sandbox" {
		t.Fatalf("got %d %q %v", code, body, h)
	}
	if code, _, _ := e.rawGet("/api/v1/icons/simpleicons/nope-nope"); code != 404 {
		t.Fatalf("missing = %d", code)
	}
	if code, _, _ := e.rawGet("/api/v1/icons/simpleicons/search?q=place"); code != 200 {
		t.Fatalf("search route shadowed = %d", code)
	}
}
