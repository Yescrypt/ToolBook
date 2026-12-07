// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package api_test

import (
	"archive/zip"
	"bytes"
	"io"
	"net/http"
	"strings"
	"testing"
)

func (e *env) raw(path string) (int, []byte, http.Header) {
	e.t.Helper()
	req, _ := http.NewRequest("GET", e.ts.URL+path, nil)
	req.Host = testHost
	resp, err := e.ts.Client().Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, b, resp.Header
}

func TestExportBackupAPI(t *testing.T) {
	e := newEnv(t)
	if _, err := e.st.AddTarget(t.Context(), "ip", "10.0.0.9", ""); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		query     string
		wantLocal bool
	}{{"", false}, {"?include_local_only=1", true}} {
		code, body, h := e.raw("/api/v1/export/backup" + tc.query)
		if code != 200 || h.Get("Content-Type") != "application/zip" {
			t.Fatalf("%q: code %d type %s", tc.query, code, h.Get("Content-Type"))
		}
		zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
		if err != nil {
			t.Fatal(err)
		}
		names := map[string]bool{}
		for _, f := range zr.File {
			names[f.Name] = true
		}
		if !names["manifest.json"] || !names["data/tools/nmap.json"] || names["local/targets.json"] != tc.wantLocal {
			t.Fatalf("%q: entries %v", tc.query, names)
		}
	}
}

func TestCheatsheetAPI(t *testing.T) {
	e := newEnv(t)
	if code, _, _ := e.raw("/api/v1/export/cheatsheet"); code != 400 {
		t.Fatalf("missing tool: %d", code)
	}
	if code, _, _ := e.raw("/api/v1/export/cheatsheet?tool=nope"); code != 404 {
		t.Fatalf("unknown tool: %d", code)
	}
	if code, _, _ := e.raw("/api/v1/export/cheatsheet?tool=nmap&format=pdf"); code != 400 {
		t.Fatalf("bad format: %d", code)
	}
	code, body, h := e.raw("/api/v1/export/cheatsheet?tool=nmap&lang=en")
	if code != 200 || !strings.Contains(h.Get("Content-Disposition"), "toolbook-nmap-en.md") || !strings.Contains(string(body), "### Probe services") {
		t.Fatalf("cheatsheet: %d %s", code, body)
	}
}
