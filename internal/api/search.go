// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package api

import (
	"errors"
	"net/http"

	"github.com/Yescrypt/ToolBook/internal/model"
	"github.com/Yescrypt/ToolBook/internal/store"
)

// RegisterSearchRoutes wires the global search endpoint (SPEC §8.4).
func RegisterSearchRoutes(mux *http.ServeMux, deps *Deps) {
	mux.HandleFunc("GET /api/v1/search", deps.handleSearch)
}

// SearchResult is a command plus the tool it belongs to.
type SearchResult struct {
	model.Command
	Source   string `json:"source"`
	ToolSlug string `json:"tool_slug"`
	ToolName string `json:"tool_name"`
}

const (
	maxSearchPage    = 100
	maxSearchResults = maxSearchPage * PerPage
)

func (d *Deps) handleSearch(w http.ResponseWriter, r *http.Request) {
	f := commandFilter(r) // here a present target always filters (no match_only)
	f.Category = ""
	f.Section, f.Tool = r.URL.Query().Get("section"), r.URL.Query().Get("tool")
	page := min(ParsePage(r), maxSearchPage)
	hits, total, err := d.Store.Search(r.Context(), f, PerPage, Offset(page))
	if errors.Is(err, store.ErrEmptyQuery) {
		BadRequest(w, "q is required")
		return
	}
	if err != nil {
		serverError(w, r, err)
		return
	}
	items := make([]SearchResult, len(hits))
	for i, h := range hits {
		items[i] = SearchResult{Command: h.Command, Source: h.Source, ToolSlug: h.ToolSlug, ToolName: h.ToolName}
	}
	truncated := total > maxSearchResults
	if truncated {
		// Keep `pages` reachable: page is already clamped to
		// maxSearchPage, so a total beyond the cap must not imply more
		// pages than the client can ever request.
		total = maxSearchResults
	}
	pg := NewPage(items, page, total)
	pg.Truncated = truncated
	WriteJSON(w, http.StatusOK, pg)
}
