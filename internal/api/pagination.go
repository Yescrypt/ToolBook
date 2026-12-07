// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package api

import (
	"net/http"
	"strconv"
)

// PerPage is the fixed page size every list/search endpoint uses; any
// other per_page value from the client is ignored (SPEC §8.3).
const PerPage = 100

// Page is the pagination envelope every list/search endpoint returns.
type Page[T any] struct {
	Items     []T      `json:"items"`
	Page      int      `json:"page"`
	PerPage   int      `json:"per_page"`
	Total     int      `json:"total"`
	Pages     int      `json:"pages"`
	Warnings  []string `json:"warnings"`
	Truncated bool     `json:"truncated,omitempty"`
}

// ParsePage reads ?page= from r, defaulting to 1 and clamping anything
// less than 1 up to 1 (an invalid value is never a 400 here — SPEC leaves
// page as a soft parameter, unlike per_page).
func ParsePage(r *http.Request) int {
	p, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil || p < 1 {
		return 1
	}
	return p
}

// NewPage builds a Page envelope from one page's items, the requested
// page number and the total row count.
func NewPage[T any](items []T, page, total int) Page[T] {
	pages := (total + PerPage - 1) / PerPage
	if pages < 1 {
		pages = 1
	}
	if items == nil {
		items = []T{}
	}
	return Page[T]{
		Items:    items,
		Page:     page,
		PerPage:  PerPage,
		Total:    total,
		Pages:    pages,
		Warnings: []string{},
	}
}

// Offset returns the SQL OFFSET for a 1-based page number.
func Offset(page int) int {
	return (page - 1) * PerPage
}
