// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package api

import (
	"bytes"
	"errors"
	"image"
	_ "image/gif" // decoders for toPNG
	_ "image/jpeg"
	"image/png"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Yescrypt/ToolBook/internal/coredata"
	"github.com/Yescrypt/ToolBook/internal/icons"
	"github.com/Yescrypt/ToolBook/internal/model"
	"github.com/Yescrypt/ToolBook/internal/sanitize"
)

const (
	maxIconUpload = 256 << 10
	maxIconDim    = 1024
	// iconCSP is SPEC §12.5's required header for icon responses.
	iconCSP = "default-src 'none'; style-src 'unsafe-inline'; sandbox"
)

var iconExts = []string{"png", "webp", "svg"}

var iconMIME = map[string]string{"png": "image/png", "webp": "image/webp", "svg": "image/svg+xml"}

// RegisterIconRoutes mounts the tool icon endpoints (SPEC §10.6, §12.5).
func RegisterIconRoutes(mux *http.ServeMux, deps *Deps) {
	mux.HandleFunc("GET /api/v1/tools/{slug}/icon", deps.handleGetIcon)
	mux.HandleFunc("PUT /api/v1/tools/{slug}/icon", deps.handlePutIcon)
	mux.HandleFunc("POST /api/v1/tools/{slug}/icon/url", deps.handleIconFromURL)
	mux.HandleFunc("GET /api/v1/icons/simpleicons/search", deps.handleSearchSimpleIcons)
	mux.HandleFunc("GET /api/v1/icons/simpleicons/{slug}", deps.handleGetSimpleIcon)
}

// handleGetSimpleIcon serves an embedded icon by slug, so the picker can
// preview one before the tool exists.
func (d *Deps) handleGetSimpleIcon(w http.ResponseWriter, r *http.Request) {
	b, ok := icons.FindSimpleIcon(r.PathValue("slug"))
	if !ok {
		NotFound(w, "icon not found")
		return
	}
	w.Header().Set("Content-Type", iconMIME["svg"])
	w.Header().Set("Content-Security-Policy", iconCSP)
	_, _ = w.Write(b)
}

func (d *Deps) handleGetIcon(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	t, err := d.Store.GetTool(r.Context(), slug)
	if err != nil {
		fail(w, r, err, "tool not found")
		return
	}
	var data []byte
	mime := iconMIME["svg"]
	if t.Icon != nil {
		switch t.Icon.Type {
		case model.IconUpload:
			ext := t.Icon.Value
			if m, ok := iconMIME[ext]; ok {
				if b, err := os.ReadFile(filepath.Join(d.DataDir, "uploads", "icons", slug+"."+ext)); err == nil {
					data, mime = b, m
				}
			}
		case model.IconSimpleIcons:
			if b, ok := icons.FindSimpleIcon(t.Icon.Value); ok {
				data = icons.Badge(b)
			}
		case model.IconCore:
			ext := t.Icon.Value
			if m, ok := iconMIME[ext]; ok {
				if b, ok := coredata.Icon(slug, ext); ok {
					data, mime = b, m
				}
			}
		}
	}
	if data == nil { // letter, or a missing/stale upload or simple-icons slug
		data = icons.Letter(slug, t.Name)
	}
	w.Header().Set("Content-Type", mime)
	w.Header().Set("Content-Security-Policy", iconCSP)
	_, _ = w.Write(data)
}

// sniffIcon detects the image type from magic bytes ("" if unsupported).
func sniffIcon(data []byte) string {
	switch {
	case bytes.HasPrefix(data, []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}):
		return "png"
	case len(data) >= 12 && string(data[0:4]) == "RIFF" && string(data[8:12]) == "WEBP":
		return "webp"
	}
	head := data[:min(len(data), 200)]
	head = bytes.TrimPrefix(head, []byte("\xef\xbb\xbf"))
	h := strings.ToLower(strings.TrimSpace(string(head)))
	if strings.HasPrefix(h, "<?xml") || strings.HasPrefix(h, "<svg") {
		return "svg"
	}
	return ""
}

func (d *Deps) handlePutIcon(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if _, err := d.Store.GetTool(r.Context(), slug); err != nil {
		fail(w, r, err, "tool not found")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxIconUpload)
	if err := r.ParseMultipartForm(maxIconUpload); err != nil {
		BadRequest(w, "invalid multipart upload")
		return
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		BadRequest(w, "missing file field")
		return
	}
	defer func() { _ = file.Close() }()
	data, err := io.ReadAll(file)
	if err != nil {
		BadRequest(w, "invalid multipart upload")
		return
	}
	d.finishIcon(w, r, slug, "file", data)
}

// finishIcon validates the image bytes (type, size, dimensions, SVG
// sanitizing), stores them as the tool's uploaded icon and answers the request.
// field names the request field to blame in validation errors.
func (d *Deps) finishIcon(w http.ResponseWriter, r *http.Request, slug, field string, data []byte) {
	bad := func(msg string) {
		ValidationFailed(w, FieldError{Field: field, Code: "invalid", Message: msg})
	}
	if bytes.HasPrefix(data, []byte{0xff, 0xd8, 0xff}) || bytes.HasPrefix(data, []byte("GIF8")) {
		// JPEG/GIF are common on the web: decode and keep a PNG, so only one safe format is ever stored
		img, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			bad("invalid image")
			return
		}
		if b := img.Bounds(); b.Dx() > maxIconDim || b.Dy() > maxIconDim {
			bad("image exceeds 1024x1024")
			return
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			bad("invalid image")
			return
		}
		data = buf.Bytes()
	}
	ext := sniffIcon(data)
	switch ext {
	case "png":
		cfg, err := png.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			bad("invalid PNG")
			return
		}
		if cfg.Width > maxIconDim || cfg.Height > maxIconDim {
			bad("image exceeds 1024x1024")
			return
		}
	case "webp":
		// shortcut: WebP dimensions aren't validated (no stdlib decoder); the 256KB size cap and CSP sandboxing still bound the risk. Upgrade if this turns out to matter.
	case "svg":
		clean, err := sanitize.SVG(data)
		if err != nil {
			bad(err.Error())
			return
		}
		data = clean
	default:
		bad("unsupported image type")
		return
	}
	dir := filepath.Join(d.DataDir, "uploads", "icons")
	if err := os.WriteFile(filepath.Join(dir, slug+"."+ext), data, 0o600); err != nil {
		slog.ErrorContext(r.Context(), "write icon", "err", err)
		InternalError(w, "internal error")
		return
	}
	for _, other := range iconExts {
		if other != ext {
			if err := os.Remove(filepath.Join(dir, slug+"."+other)); err != nil && !errors.Is(err, os.ErrNotExist) {
				slog.WarnContext(r.Context(), "remove stale icon", "err", err)
			}
		}
	}
	if err := d.Store.SetToolIcon(r.Context(), slug, model.Icon{Type: model.IconUpload, Value: ext}); err != nil {
		fail(w, r, err, "tool not found")
		return
	}
	WriteJSON(w, http.StatusOK, map[string]string{"type": "upload", "value": ext})
}

func (d *Deps) handleSearchSimpleIcons(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		BadRequest(w, "q is required")
		return
	}
	limit := 10
	if n, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && n > 0 {
		limit = min(n, 50)
	}
	WriteJSON(w, http.StatusOK, map[string]any{"items": icons.SearchSimpleIcons(q, limit)})
}

// handleIconFromURL downloads an image the user pointed at (e.g. found through
// a web search) once and keeps it as the tool's local icon. See iconfetch.go
// for the SSRF protections.
func (d *Deps) handleIconFromURL(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if _, err := d.Store.GetTool(r.Context(), slug); err != nil {
		fail(w, r, err, "tool not found")
		return
	}
	var req struct {
		URL string `json:"url"`
	}
	if !DecodeJSON(w, r, &req) {
		return
	}
	u, err := parseIconURL(req.URL)
	if err != nil {
		ValidationFailed(w, FieldError{Field: "url", Code: "invalid", Message: err.Error()})
		return
	}
	client := d.IconClient
	if client == nil {
		client = newIconClient()
	}
	data, err := fetchIcon(r.Context(), client, u)
	if err != nil {
		ValidationFailed(w, FieldError{Field: "url", Code: "unreachable", Message: err.Error()})
		return
	}
	d.finishIcon(w, r, slug, "url", data)
}
