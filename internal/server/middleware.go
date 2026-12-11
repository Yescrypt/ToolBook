// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

package server

import (
	"net/http"
	"strings"
)

// panicRecovery recovers from handler panics, logs the stack server-side
// only (never to the client), and returns 500.
func (s *Server) panicRecovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				s.log.Error("panic recovered", "error", rec, "path", r.URL.Path)
				w.WriteHeader(http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// hostCheck rejects any request whose Host header is not one of the exact
// allowed values (DNS-rebinding protection, SPEC §12.1).
func (s *Server) hostCheck(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := s.cfg.AllowedHosts[r.Host]; !ok {
			w.WriteHeader(http.StatusMisdirectedRequest)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// csrfCheck enforces the CSRF header, Origin allow-list and Content-Type on
// every mutating /api/v1 request (SPEC §12.2). GET/HEAD/OPTIONS and
// non-API paths are untouched.
func (s *Server) csrfCheck(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/v1/") || !isMutating(r.Method) {
			next.ServeHTTP(w, r)
			return
		}
		if r.Header.Get("X-ToolBook-CSRF") != s.csrfToken {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" {
			host := strings.TrimPrefix(strings.TrimPrefix(origin, "https://"), "http://")
			_, allowed := s.cfg.AllowedHosts[host]
			if !allowed {
				_, allowed = s.cfg.DevOrigins[host]
			}
			if !allowed {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
		}
		ct := r.Header.Get("Content-Type")
		base, _, _ := strings.Cut(ct, ";")
		base = strings.TrimSpace(base)
		if base != "application/json" && base != "multipart/form-data" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// defaultAPIBodyLimit caps request bodies under /api/v1 at the generic JSON
// limit (SPEC §8.3). Endpoints that need a bigger limit (icon upload,
// domains.txt, backup zip) set their own http.MaxBytesReader once they
// exist (P4/P5/P6) — this is just the safe default for everything else.
const defaultAPIBodyLimit = 1 << 20 // 1 MB

// bodyLimit rejects oversized /api/v1 request bodies before handlers read them.
func (s *Server) bodyLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// domains.txt upload and the bulk-import endpoints set their own 5 MB
		// limit (SPEC §8.3, §14.1.8); a wrapped reader can't raise this one.
		bookUpload := (r.Method == http.MethodPost && r.URL.Path == "/api/v1/books") ||
			(r.Method == http.MethodPatch && strings.HasPrefix(r.URL.Path, "/api/v1/books/") &&
				!strings.Contains(strings.TrimPrefix(r.URL.Path, "/api/v1/books/"), "/"))
		if strings.HasPrefix(r.URL.Path, "/api/v1/") && r.URL.Path != "/api/v1/targets/file" &&
			!strings.HasPrefix(r.URL.Path, "/api/v1/import/") &&
			!bookUpload {
			r.Body = http.MaxBytesReader(w, r.Body, defaultAPIBodyLimit)
		}
		next.ServeHTTP(w, r)
	})
}

func isMutating(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

// securityHeaders sets the fixed response headers required on every
// response (SPEC §12.3). The static handler overrides Content-Security-Policy
// and Cache-Control per file where needed.
func (s *Server) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", defaultCSP)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), usb=(), payment=()")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		if strings.HasPrefix(r.URL.Path, "/api/v1/") {
			h.Set("Cache-Control", "no-store")
		}
		next.ServeHTTP(w, r)
	})
}

const defaultCSP = "default-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' data: blob:; font-src 'self'; connect-src 'self'; base-uri 'none'; " +
	"form-action 'self'; frame-ancestors 'none'; object-src 'none'"
