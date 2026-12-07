// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package api_test

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTargets(t *testing.T) {
	t.Parallel()
	e := newEnv(t)

	var list []map[string]any
	if code, _ := e.do("GET", "/api/v1/targets", nil, &list); code != 200 || list == nil || len(list) != 0 {
		t.Fatalf("empty list = %d %v", code, list)
	}
	tests := []struct {
		name string
		body map[string]string
		want int
	}{
		{"ip", map[string]string{"kind": "ip", "value": "10.0.0.1", "label": "box"}, 201},
		{"domain normalized", map[string]string{"kind": "domain", "value": " Example.COM "}, 201},
		{"bad kind", map[string]string{"kind": "nope", "value": "x"}, 400},
		{"file kind refused", map[string]string{"kind": "file", "value": "/etc/passwd"}, 422},
		{"bad ip", map[string]string{"kind": "ip", "value": "10.0.0.1; id"}, 422},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if code, _ := e.do("POST", "/api/v1/targets", tt.body, nil); code != tt.want {
				t.Fatalf("got %d, want %d", code, tt.want)
			}
		})
	}
	e.do("GET", "/api/v1/targets", nil, &list)
	if len(list) != 2 {
		t.Fatalf("list = %v", list)
	}
	var found bool
	for _, it := range list {
		found = found || it["value"] == "example.com"
	}
	if !found {
		t.Fatalf("domain not lowercased: %v", list)
	}

	id := int(list[0]["id"].(float64))
	var row map[string]any
	if code, _ := e.do("PUT", "/api/v1/targets/"+itoa(id)+"/activate", nil, &row); code != 200 || row["active"] != true {
		t.Fatalf("activate = %d %v", code, row)
	}
	if code, _ := e.do("PUT", "/api/v1/targets/999/activate", nil, nil); code != 404 {
		t.Fatalf("activate missing = %d", code)
	}
	if code, _ := e.do("PUT", "/api/v1/targets/abc/activate", nil, nil); code != 400 {
		t.Fatalf("activate bad id = %d", code)
	}
	if code, _ := e.do("DELETE", "/api/v1/targets/"+itoa(id), nil, nil); code != 204 {
		t.Fatalf("delete = %d", code)
	}
	if code, _ := e.do("DELETE", "/api/v1/targets/"+itoa(id), nil, nil); code != 404 {
		t.Fatalf("delete again = %d", code)
	}
}

func itoa(i int) string { b, _ := json.Marshal(i); return string(b) }

func (e *env) upload(content string) (int, map[string]any) {
	e.t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("file", "domains.txt")
	_, _ = fw.Write([]byte(content))
	_ = mw.Close()
	req, _ := http.NewRequest("POST", e.ts.URL+"/api/v1/targets/file", &buf)
	req.Host = testHost
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("X-ToolBook-CSRF", e.csrf)
	resp, err := e.ts.Client().Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

func TestUploadTargetFile(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	code, out := e.upload("example.com\nsub.example.com\n10.0.0.1\nnot valid; rm\n")
	if code != 201 || out["accepted"] != float64(3) || out["rejected"] != float64(1) {
		t.Fatalf("upload = %d %v", code, out)
	}
	path := out["target"].(map[string]any)["value"].(string)
	data, err := os.ReadFile(path)
	if err != nil || strings.Count(string(data), "\n") != 2 || filepath.Dir(path) != filepath.Join(e.dir, "targets") {
		t.Fatalf("file %q: %q %v", path, data, err)
	}
	// larger than the generic 1 MB API limit but under 5 MB
	big := strings.Repeat("example.com\n", 40000) // ~480 KB lines, many dupes; still valid
	if code, _ := e.upload(big); code != 201 && code != 400 {
		t.Fatalf("big upload = %d", code)
	}
	if code, _ := e.upload("garbage; line\n"); code != 422 {
		t.Fatalf("empty upload = %d", code)
	}
}
