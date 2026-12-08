// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package api

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/Yescrypt/ToolBook/internal/store"
)

// RegisterNoteRoutes registers the Notes endpoints: a free-form personal
// knowledge base, local-only like favorites/history/targets.
func RegisterNoteRoutes(mux *http.ServeMux, deps *Deps) {
	mux.HandleFunc("GET /api/v1/notes", deps.handleListNotes)
	mux.HandleFunc("POST /api/v1/notes", deps.handleCreateNote)
	mux.HandleFunc("GET /api/v1/notes/tags", deps.handleListNoteTags)
	mux.HandleFunc("GET /api/v1/notes/{id}", deps.handleGetNote)
	mux.HandleFunc("PUT /api/v1/notes/{id}", deps.handleUpdateNote)
	mux.HandleFunc("DELETE /api/v1/notes/{id}", deps.handleDeleteNote)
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
