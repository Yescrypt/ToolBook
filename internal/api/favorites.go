// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package api

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/Yescrypt/ToolBook/internal/store"
)

// RegisterFavoriteRoutes registers favorites and history endpoints (SPEC §8.4).
// Both are local-only data: never logged beyond error class, never exported.
func RegisterFavoriteRoutes(mux *http.ServeMux, deps *Deps) {
	mux.HandleFunc("GET /api/v1/favorites", deps.handleListFavorites)
	mux.HandleFunc("POST /api/v1/favorites", deps.handleAddFavorite)
	mux.HandleFunc("DELETE /api/v1/favorites/{command_id}", deps.handleRemoveFavorite)
	mux.HandleFunc("GET /api/v1/history", deps.handleListHistory)
	mux.HandleFunc("POST /api/v1/history", deps.handleAddHistory)
	mux.HandleFunc("DELETE /api/v1/history", deps.handleClearHistory)
}

type commandRef struct {
	CommandID string `json:"command_id"`
}

// favFail maps store errors to problem responses.
func favFail(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, store.ErrNotFound) {
		NotFound(w, "command not found")
		return
	}
	slog.ErrorContext(r.Context(), "favorites/history store error", "err", err)
	InternalError(w, "internal error")
}

func (d *Deps) handleListFavorites(w http.ResponseWriter, r *http.Request) {
	page := ParsePage(r)
	items, total, err := d.Store.ListFavorites(r.Context(), page)
	if err != nil {
		favFail(w, r, err)
		return
	}
	WriteJSON(w, http.StatusOK, NewPage(items, page, total))
}

func (d *Deps) handleAddFavorite(w http.ResponseWriter, r *http.Request) {
	var in commandRef
	if !DecodeJSON(w, r, &in) {
		return
	}
	added, err := d.Store.AddFavorite(r.Context(), in.CommandID)
	if err != nil {
		favFail(w, r, err)
		return
	}
	WriteJSON(w, http.StatusCreated, map[string]string{"command_id": in.CommandID, "added": added})
}

func (d *Deps) handleRemoveFavorite(w http.ResponseWriter, r *http.Request) {
	if err := d.Store.RemoveFavorite(r.Context(), r.PathValue("command_id")); err != nil {
		favFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (d *Deps) handleListHistory(w http.ResponseWriter, r *http.Request) {
	page := ParsePage(r)
	items, total, err := d.Store.ListHistory(r.Context(), page)
	if err != nil {
		favFail(w, r, err)
		return
	}
	WriteJSON(w, http.StatusOK, NewPage(items, page, total))
}

func (d *Deps) handleAddHistory(w http.ResponseWriter, r *http.Request) {
	var in commandRef
	if !DecodeJSON(w, r, &in) {
		return
	}
	id, at, err := d.Store.AddHistory(r.Context(), in.CommandID)
	if err != nil {
		favFail(w, r, err)
		return
	}
	WriteJSON(w, http.StatusCreated, map[string]any{"history_id": id, "command_id": in.CommandID, "copied_at": at})
}

func (d *Deps) handleClearHistory(w http.ResponseWriter, r *http.Request) {
	if err := d.Store.ClearHistory(r.Context()); err != nil {
		favFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
