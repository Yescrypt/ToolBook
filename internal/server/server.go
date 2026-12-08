// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

// Package server wires the HTTP server: security middleware, static asset
// serving with per-file CSP, and the /api/v1 mux. Binds loopback only.
package server

import (
	"crypto/rand"
	"encoding/hex"
	"io/fs"
	"log/slog"
	"net/http"
	"time"

	"github.com/Yescrypt/ToolBook/internal/security"
	"github.com/Yescrypt/ToolBook/internal/store"
	"github.com/Yescrypt/ToolBook/internal/sync"
	"github.com/Yescrypt/ToolBook/internal/update"
)

// Config holds the server's runtime settings.
type Config struct {
	// Addr is the listen address, e.g. "127.0.0.1:7777". Callers decide the
	// host part; InDocker allows "0.0.0.0" via the TOOLBOOK_IN_DOCKER escape
	// hatch (SPEC §16.3) — server.go itself never chooses the host.
	Addr string
	// AllowedHosts is the exact set of Host header values this server
	// accepts (DNS-rebinding protection, SPEC §12.1). Requests with any
	// other Host get 421 Misdirected Request.
	AllowedHosts map[string]struct{}
	// DevOrigins extends the CSRF Origin check (never the Host check) for
	// local dev against `next dev`'s proxy (see app.DevOrigins). Nil in
	// production — the single exported binary is same-origin with itself.
	DevOrigins map[string]struct{}
	// Version is the banner string returned by /api/v1/health.
	Version string
	// Store backs the /api/v1 data endpoints (nil only in tests that don't
	// exercise them).
	Store *store.Store
	// DataDir is the resolved data directory, used for uploaded file targets.
	DataDir string
	// Sync runs GitHub sync in the background (nil disables /sync and
	// /settings/sync — only the CLI's own serve command sets it).
	Sync *sync.Service
	// Update checks for new releases (nil disables /update).
	Update *update.Service
	// Security lists built-in components and checks them (nil disables /security).
	Security *security.Service
	// OnUpdated restarts the app after a one-click update (see api.Deps.OnUpdated).
	OnUpdated func()
	// IconClient fetches user-supplied icon URLs (nil = the locked-down default).
	IconClient *http.Client
}

// Server is the wired ToolBook HTTP server.
type Server struct {
	cfg       Config
	csrfToken string
	mux       *http.ServeMux
	assets    fs.FS
	hashes    map[string][]string // published HTML path -> sha256 hashes (base64) of its inline scripts
	log       *slog.Logger
}

// New builds a Server. assets is the embedded web/out tree (may be nil in
// tests); hashes maps a static HTML path to its inline-script CSP hashes
// (see web/scripts/csp-hashes.mjs for how csp-hashes.json is produced).
func New(cfg Config, assets fs.FS, hashes map[string][]string, log *slog.Logger) *Server {
	if log == nil {
		log = slog.Default()
	}
	s := &Server{
		cfg:       cfg,
		csrfToken: newCSRFToken(),
		mux:       http.NewServeMux(),
		assets:    assets,
		hashes:    hashes,
		log:       log,
	}
	s.routes()
	return s
}

// Handler returns the fully wrapped http.Handler (middleware + routes).
func (s *Server) Handler() http.Handler {
	var h http.Handler = s.mux
	h = s.securityHeaders(h)
	h = s.csrfCheck(h)
	h = s.bodyLimit(h)
	h = s.hostCheck(h)
	h = s.panicRecovery(h)
	return h
}

// HTTPServer returns a configured *http.Server per SPEC §8.2.
func (s *Server) HTTPServer() *http.Server {
	return &http.Server{
		Addr:              s.cfg.Addr,
		Handler:           s.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    64 * 1024,
		ErrorLog:          slog.NewLogLogger(s.log.Handler(), slog.LevelError),
	}
}

func newCSRFToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		// crypto/rand.Read only fails if the OS source is broken; there is
		// no safe fallback, so fail loudly rather than run without CSRF
		// protection.
		panic("server: crypto/rand unavailable: " + err.Error())
	}
	return hex.EncodeToString(b)
}
