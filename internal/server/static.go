// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026 outis (Yescrypt). MIT License.

package server

import (
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"
)

// LoadHashes reads web/out/csp-hashes.json (produced by
// web/scripts/csp-hashes.mjs) from the embedded asset tree. Returns an empty
// map if the file is absent (e.g. before the first `make web`).
func LoadHashes(assets fs.FS) map[string][]string {
	out := map[string][]string{}
	if assets == nil {
		return out
	}
	b, err := fs.ReadFile(assets, "csp-hashes.json")
	if err != nil {
		return out
	}
	_ = json.Unmarshal(b, &out)
	return out
}

// mountStatic registers the catch-all static file handler serving the
// embedded Next.js export, with 404.html fallback for unknown paths and a
// per-file CSP honoring each HTML file's inline-script hashes.
func (s *Server) mountStatic() {
	s.mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if s.assets == nil {
			http.NotFound(w, r)
			return
		}
		clean := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if clean == "" || clean == "." {
			clean = "index.html"
		}
		if !strings.Contains(path.Base(clean), ".") {
			clean = path.Join(clean, "index.html")
		}
		f, err := s.assets.Open(clean)
		if err != nil {
			clean = "404.html"
			f, err = s.assets.Open(clean)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			w.WriteHeader(http.StatusNotFound)
		}
		defer func() { _ = f.Close() }()

		if strings.HasSuffix(clean, ".html") {
			w.Header().Set("Content-Security-Policy", htmlCSP(s.hashes[clean]))
			w.Header().Set("Cache-Control", "no-cache")
		} else if strings.HasPrefix(clean, "_next/static/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		rs, ok := f.(io.ReadSeeker)
		if !ok {
			http.NotFound(w, r)
			return
		}
		http.ServeContent(w, r, clean, time.Time{}, rs)
	})
}

func htmlCSP(hashes []string) string {
	script := "'self'"
	for _, h := range hashes {
		script += " '" + h + "'"
	}
	return "default-src 'none'; script-src " + script + "; style-src 'self' 'unsafe-inline'; " +
		"img-src 'self' data: blob:; font-src 'self'; connect-src 'self'; base-uri 'none'; " +
		"form-action 'self'; frame-ancestors 'none'; object-src 'none'"
}
