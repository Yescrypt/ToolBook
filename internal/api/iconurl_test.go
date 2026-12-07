// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package api_test

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Yescrypt/ToolBook/internal/server"
)

// 1x1 transparent PNG
const tinyPNG = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg=="

func TestIconFromURL(t *testing.T) {
	png, _ := base64.StdEncoding.DecodeString(tinyPNG)
	mux := http.NewServeMux()
	mux.HandleFunc("/ok.png", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(png) })
	mux.HandleFunc("/html", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("<html>nope</html>")) })
	mux.HandleFunc("/big.png", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(append(png, bytes.Repeat([]byte{0}, 300<<10)...))
	})
	var jb bytes.Buffer
	_ = jpeg.Encode(&jb, image.NewRGBA(image.Rect(0, 0, 8, 8)), nil)
	mux.HandleFunc("/ok.jpg", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(jb.Bytes()) })
	mux.HandleFunc("/missing", http.NotFound)
	remote := httptest.NewTLSServer(mux)
	defer remote.Close()

	// the test client trusts the test server and skips the public-address dial
	// check (the real one is covered in iconfetch_test.go)
	e := newEnvWith(t, func(c *server.Config) { c.IconClient = remote.Client() })

	type problem struct {
		Errors []struct{ Field, Message string } `json:"errors"`
	}
	post := func(u string) (int, problem) {
		var p problem
		code, _ := e.do(http.MethodPost, "/api/v1/tools/nmap/icon/url", map[string]string{"url": u}, &p)
		return code, p
	}

	if code, _ := post(remote.URL + "/ok.png"); code != http.StatusOK {
		t.Fatalf("valid https image: want 200, got %d", code)
	}
	saved, err := os.ReadFile(filepath.Join(e.dir, "uploads", "icons", "nmap.png"))
	if err != nil || !bytes.Equal(saved, png) {
		t.Fatalf("the image must be stored locally: %v", err)
	}
	if code, _ := post(remote.URL + "/ok.jpg"); code != http.StatusOK {
		t.Fatalf("a JPEG must be accepted: got %d", code)
	}
	if saved, _ = os.ReadFile(filepath.Join(e.dir, "uploads", "icons", "nmap.png")); !bytes.HasPrefix(saved, []byte("\x89PNG")) {
		t.Fatal("a JPEG must be stored as PNG")
	}
	for name, u := range map[string]string{
		"not an image":    remote.URL + "/html",
		"too large":       remote.URL + "/big.png",
		"404":             remote.URL + "/missing",
		"plain http":      strings.Replace(remote.URL, "https://", "http://", 1) + "/ok.png",
		"not a url":       "nonsense",
		"loopback in url": "https://127.0.0.1/ok.png",
	} {
		code, p := post(u)
		if code != http.StatusUnprocessableEntity && code != http.StatusBadRequest {
			t.Errorf("%s: want a 4xx validation error, got %d %+v", name, code, p)
		}
	}
	if code, _ := e.do(http.MethodPost, "/api/v1/tools/nosuchtool/icon/url", map[string]string{"url": remote.URL + "/ok.png"}, nil); code != http.StatusNotFound {
		t.Errorf("unknown tool: want 404, got %d", code)
	}
}
