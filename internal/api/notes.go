// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Yescrypt/ToolBook/internal/store"
	"github.com/Yescrypt/ToolBook/internal/sync"
)

// RegisterNoteRoutes registers local Notes and the explicit, per-note share action.
func RegisterNoteRoutes(mux *http.ServeMux, deps *Deps) {
	mux.HandleFunc("GET /api/v1/notes", deps.handleListNotes)
	mux.HandleFunc("POST /api/v1/notes", deps.handleCreateNote)
	mux.HandleFunc("GET /api/v1/notes/tags", deps.handleListNoteTags)
	mux.HandleFunc("GET /api/v1/notes/{id}", deps.handleGetNote)
	mux.HandleFunc("PUT /api/v1/notes/{id}", deps.handleUpdateNote)
	mux.HandleFunc("DELETE /api/v1/notes/{id}", deps.handleDeleteNote)
	mux.HandleFunc("GET /api/v1/notes/{id}/share", deps.handleNoteSharePreview)
	mux.HandleFunc("POST /api/v1/notes/{id}/share", deps.handleShareNote)
}

func (d *Deps) handleNoteSharePreview(w http.ResponseWriter, r *http.Request) {
	id, ok := noteID(r)
	if !ok {
		BadRequest(w, "invalid note id")
		return
	}
	if !d.requireSync(w) {
		return
	}
	preview, err := d.Sync.PreviewNoteShare(r.Context(), id)
	if err != nil {
		noteFail(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	WriteJSON(w, http.StatusOK, preview)
}

func (d *Deps) handleShareNote(w http.ResponseWriter, r *http.Request) {
	id, ok := noteID(r)
	if !ok {
		BadRequest(w, "invalid note id")
		return
	}
	var req struct {
		Revision      string `json:"revision"`
		ConfirmPublic bool   `json:"confirm_public"`
	}
	if !DecodeJSON(w, r, &req) {
		return
	}
	if !req.ConfirmPublic || req.Revision == "" {
		ValidationFailed(w, FieldError{Field: "confirm_public", Code: "required", Message: "review the note and confirm public sharing"})
		return
	}
	if !d.requireSync(w) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()
	result, err := d.Sync.ShareNote(ctx, id, req.Revision)
	switch {
	case err == nil:
		WriteJSON(w, http.StatusOK, result)
	case errors.Is(err, store.ErrNotFound):
		NotFound(w, "note not found")
	case errors.Is(err, sync.ErrNotePreviewChanged), errors.Is(err, sync.ErrNoteShareBusy), errors.Is(err, sync.ErrNoteShareBase):
		Conflict(w, err.Error())
	case errors.Is(err, sync.ErrNoToken), errors.Is(err, sync.ErrUnauthorized):
		Conflict(w, "connect GitHub in Settings first")
	default:
		slog.ErrorContext(r.Context(), "github note share", "err", err)
		BadGateway(w, "GitHub could not finish sharing this note. Try the same preview again to resume.")
	}
}

func noteFail(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, store.ErrNotFound) {
		NotFound(w, "note not found")
		return
	}
	slog.ErrorContext(r.Context(), "notes store error", "err", err)
	InternalError(w, "internal error")
}

func noteID(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id, err == nil
}

func (d *Deps) handleListNotes(w http.ResponseWriter, r *http.Request) {
	page := ParsePage(r)
	tag := strings.TrimSpace(r.URL.Query().Get("tag"))
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	items, total, err := d.Store.ListNotes(r.Context(), page, tag, q)
	if err != nil {
		noteFail(w, r, err)
		return
	}
	WriteJSON(w, http.StatusOK, NewPage(items, page, total))
}

func (d *Deps) handleListNoteTags(w http.ResponseWriter, r *http.Request) {
	tags, err := d.Store.ListNoteTags(r.Context())
	if err != nil {
		noteFail(w, r, err)
		return
	}
	WriteJSON(w, http.StatusOK, tags)
}

func (d *Deps) handleGetNote(w http.ResponseWriter, r *http.Request) {
	id, ok := noteID(r)
	if !ok {
		BadRequest(w, "invalid note id")
		return
	}
	n, err := d.Store.GetNote(r.Context(), id)
	if err != nil {
		noteFail(w, r, err)
		return
	}
	WriteJSON(w, http.StatusOK, n)
}

type noteRequest struct {
	Title string   `json:"title"`
	Body  string   `json:"body"`
	Tags  []string `json:"tags"`
}

func (in noteRequest) validate() []FieldError {
	var errs []FieldError
	if strings.TrimSpace(in.Title) == "" {
		errs = append(errs, FieldError{Field: "title", Code: "required", Message: "title is required"})
	}
	if strings.TrimSpace(in.Body) == "" {
		errs = append(errs, FieldError{Field: "body", Code: "required", Message: "body is required"})
	}
	return errs
}

func (d *Deps) handleCreateNote(w http.ResponseWriter, r *http.Request) {
	var in noteRequest
	if !DecodeJSON(w, r, &in) {
		return
	}
	if errs := in.validate(); len(errs) > 0 {
		ValidationFailed(w, errs...)
		return
	}
	n, err := d.Store.CreateNote(r.Context(), strings.TrimSpace(in.Title), in.Body, in.Tags)
	if err != nil {
		noteFail(w, r, err)
		return
	}
	WriteJSON(w, http.StatusCreated, n)
}

func (d *Deps) handleUpdateNote(w http.ResponseWriter, r *http.Request) {
	id, ok := noteID(r)
	if !ok {
		BadRequest(w, "invalid note id")
		return
	}
	var in noteRequest
	if !DecodeJSON(w, r, &in) {
		return
	}
	if errs := in.validate(); len(errs) > 0 {
		ValidationFailed(w, errs...)
		return
	}
	n, err := d.Store.UpdateNote(r.Context(), id, strings.TrimSpace(in.Title), in.Body, in.Tags)
	if err != nil {
		noteFail(w, r, err)
		return
	}
	WriteJSON(w, http.StatusOK, n)
}

func (d *Deps) handleDeleteNote(w http.ResponseWriter, r *http.Request) {
	id, ok := noteID(r)
	if !ok {
		BadRequest(w, "invalid note id")
		return
	}
	if err := d.Store.DeleteNote(r.Context(), id); err != nil {
		noteFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
