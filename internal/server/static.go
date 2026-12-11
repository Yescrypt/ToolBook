// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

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
			// http.ServeContent below always issues its own WriteHeader
			// (200, or 206 for a range request) once it starts writing the
			// body — calling w.WriteHeader(404) here directly would log a
			// "superfluous WriteHeader call" when that happens. Wrapping
			// the writer lets ServeContent's call through exactly once,
			// substituting 404 for whatever status it tries to write.
			// A Range header from the original (missing) request must not
			// carry over: it would make ServeContent slice 404.html into a
			// 206 partial body, or reject an out-of-range offset with its
			// own "invalid range" 416 text instead of the 404 page.
			r.Header.Del("Range")
			w = &fixedStatusWriter{ResponseWriter: w, status: http.StatusNotFound}
		}
		defer func() { _ = f.Close() }()

		switch {
		case strings.HasSuffix(clean, ".html"):
			w.Header().Set("Content-Security-Policy", htmlCSP(s.hashes[clean]))
			w.Header().Set("Cache-Control", "no-cache")
		case clean == "pdfjs/pdf.worker.min.mjs":
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self' 'wasm-unsafe-eval'; connect-src 'self'")
		case strings.HasPrefix(clean, "_next/static/"):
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

// fixedStatusWriter overrides the first WriteHeader call with a fixed
// status, so a helper like http.ServeContent that insists on writing its
// own status can still be made to report a different one.
type fixedStatusWriter struct {
	http.ResponseWriter
	status int
	wrote  bool
}

func (w *fixedStatusWriter) WriteHeader(int) {
	if w.wrote {
		return
	}
	w.wrote = true
	w.ResponseWriter.WriteHeader(w.status)
}

func htmlCSP(hashes []string) string {
	script := "'self'"
	for _, h := range hashes {
		script += " '" + h + "'"
	}
	return "default-src 'none'; script-src " + script + "; style-src 'self' 'unsafe-inline'; " +
		"img-src 'self' data: blob:; font-src 'self' blob:; connect-src 'self'; worker-src 'self'; base-uri 'none'; " +
		"form-action 'self'; frame-ancestors 'none'; object-src 'none'"
}
