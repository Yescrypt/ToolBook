// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package api

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/Yescrypt/ToolBook/internal/importer"
	"github.com/Yescrypt/ToolBook/internal/model"
	"github.com/Yescrypt/ToolBook/internal/store"
)

// maxImportBody is SPEC §14.1.1's cap on pasted/uploaded import text.
const maxImportBody = 5 << 20

// RegisterImportRoutes wires the bulk JSON import endpoints (SPEC §14.1.7).
// /import/backup lives in backup.go.
func RegisterImportRoutes(mux *http.ServeMux, deps *Deps) {
	mux.HandleFunc("POST /api/v1/import/parse", deps.handleImportParse)
	mux.HandleFunc("POST /api/v1/import/format", deps.handleImportFormat)
	mux.HandleFunc("POST /api/v1/import/commit", deps.handleImportCommit)
	mux.HandleFunc("GET /api/v1/import/ai-prompt", deps.handleImportAIPrompt)
}

type importParseRequest struct {
	Text            string `json:"text"`
	Tool            string `json:"tool"`
	DefaultCategory string `json:"default_category"`
	DefaultRisk     string `json:"default_risk"`
}

func decodeImport(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxImportBody+1<<16)
	return DecodeJSON(w, r, v)
}

// importFail maps importer errors to problem+json. A ParseError carries the
// exact spot of a syntax error so the editor can point at it.
func importFail(w http.ResponseWriter, r *http.Request, err error) {
	var pe *importer.ParseError
	if errors.As(err, &pe) {
		WriteProblem(w, http.StatusUnprocessableEntity, "Import Failed", pe.Msg,
			FieldError{Field: "text", Code: "parse", Message: pe.Context})
		return
	}
	if errors.Is(err, store.ErrDuplicate) {
		Conflict(w, "a tool or command with this identity already exists")
		return
	}
	slog.ErrorContext(r.Context(), "import failed", "err", err)
	InternalError(w, "internal error")
}

func (d *Deps) handleImportParse(w http.ResponseWriter, r *http.Request) {
	var req importParseRequest
	if !decodeImport(w, r, &req) {
		return
	}
	risk := model.Risk(req.DefaultRisk)
	if req.DefaultRisk != "" && !model.ValidRisk(risk) {
		ValidationFailed(w, FieldError{Field: "default_risk", Code: "invalid", Message: "must be passive, noisy or attack"})
		return
	}
	out, err := importer.Parse(r.Context(), d.Store, req.Text, importer.Options{
		Tool: req.Tool, DefaultCategory: req.DefaultCategory, DefaultRisk: risk,
	})
	if err != nil {
		importFail(w, r, err)
		return
	}
	WriteJSON(w, http.StatusOK, out)
}

func (d *Deps) handleImportFormat(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Text string `json:"text"`
	}
	if !decodeImport(w, r, &req) {
		return
	}
	text, fixes, err := importer.Format(req.Text)
	if err != nil {
		importFail(w, r, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{"formatted_text": text, "fixes": fixes})
}

func (d *Deps) handleImportCommit(w http.ResponseWriter, r *http.Request) {
	var req importer.CommitRequest
	if !decodeImport(w, r, &req) {
		return
	}
	if req.OnDuplicate != "" && req.OnDuplicate != "skip" && req.OnDuplicate != "overwrite" {
		ValidationFailed(w, FieldError{Field: "on_duplicate", Code: "invalid", Message: "must be skip or overwrite"})
		return
	}
	res, err := importer.Commit(r.Context(), d.Store, req)
	if err != nil {
		importFail(w, r, err)
		return
	}
	WriteJSON(w, http.StatusOK, res)
}

func (d *Deps) handleImportAIPrompt(w http.ResponseWriter, r *http.Request) {
	tool := r.URL.Query().Get("tool")
	lang := r.URL.Query().Get("lang")
	if lang != "en" {
		lang = "uz"
	}
	var cats []string
	if tool != "" {
		if list, err := d.Store.ListCategories(r.Context(), tool); err == nil {
			for _, c := range list {
				cats = append(cats, c.Slug)
			}
		}
	}
	WriteJSON(w, http.StatusOK, map[string]string{"prompt": importer.AIPrompt(tool, cats, lang)})
}
