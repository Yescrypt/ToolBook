// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

package api

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"io"
	"log/slog"
	"net/http"
	stdsync "sync"
	"time"

	"github.com/Yescrypt/ToolBook/internal/community"
	"github.com/Yescrypt/ToolBook/internal/store"
	"github.com/Yescrypt/ToolBook/internal/sync"
)

const communityCatalogueURL = "https://raw.githubusercontent.com/Yescrypt/ToolBook/main/docs/site/community-books.json"

var communityClient = func() *http.Client {
	client := newIconClient()
	client.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	}
	return client
}()

type communityCache struct {
	mu      stdsync.Mutex
	content community.Catalogue
	fetched time.Time
}

func fetchCommunityFile(ctx context.Context, address string, maxBytes int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "ToolBook")
	resp, err := communityClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("upstream returned HTTP %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err == nil && int64(len(raw)) > maxBytes {
		return nil, fmt.Errorf("upstream file exceeds the size limit")
	}
	return raw, err
}

func (cache *communityCache) get(ctx context.Context) (community.Catalogue, error) {
	cache.mu.Lock()
	defer cache.mu.Unlock()
	if time.Since(cache.fetched) < 2*time.Minute {
		return cache.content, nil
	}
	raw, err := fetchCommunityFile(ctx, communityCatalogueURL, community.MaxCatalogueBytes)
	if err != nil {
		// Keep the last valid catalogue available during a temporary outage.
		if !cache.fetched.IsZero() {
			return cache.content, nil
		}
		return community.Catalogue{}, err
	}
	catalogue, err := community.Parse(raw)
	if err != nil {
		return community.Catalogue{}, err
	}
	cache.content = catalogue
	cache.fetched = time.Now()
	return catalogue, nil
}

func (d *Deps) listCommunityBooks(w http.ResponseWriter, r *http.Request) {
	catalogue, err := d.communityBooks.get(r.Context())
	if err != nil {
		BadGateway(w, "could not load the ToolBook community catalogue")
		return
	}
	books := make([]community.Book, len(catalogue.Books))
	copy(books, catalogue.Books)
	for i := range books {
		if books[i].CoverURL != "" {
			books[i].CoverURL = "/api/v1/books/community/cover/" + books[i].ID
		}
	}
	WriteJSON(w, http.StatusOK, community.Catalogue{Books: books})
}

func (d *Deps) communityBookCover(w http.ResponseWriter, r *http.Request) {
	catalogue, err := d.communityBooks.get(r.Context())
	if err != nil {
		BadGateway(w, "could not load the ToolBook community catalogue")
		return
	}
	var cover string
	for _, book := range catalogue.Books {
		if book.ID == r.PathValue("id") {
			cover = book.CoverURL
			break
		}
	}
	if !community.CoverURL(cover) {
		NotFound(w, "community book cover not found")
		return
	}
	raw, err := fetchCommunityFile(r.Context(), cover, maxBookCover)
	if err != nil {
		BadGateway(w, "could not load the book cover")
		return
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil || config.Width < 1 || config.Height < 1 || config.Width > 4096 || config.Height > 4096 ||
		(format != "png" && format != "jpeg") {
		BadGateway(w, "book cover must be a PNG or JPEG image")
		return
	}
	w.Header().Set("Content-Type", "image/"+format)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, max-age=600")
	_, _ = w.Write(raw)
}

func (d *Deps) updateBookPrivacy(w http.ResponseWriter, r *http.Request) {
	id, ok := bookID(w, r)
	if !ok {
		return
	}
	var req struct {
		PrivateOnly *bool `json:"private_only"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1024)
	if !DecodeJSON(w, r, &req) {
		return
	}
	if req.PrivateOnly == nil {
		BadRequest(w, "private_only is required")
		return
	}
	book, err := d.Store.SetBookPrivacy(r.Context(), id, *req.PrivateOnly)
	if err != nil {
		fail(w, r, err, "book not found")
		return
	}
	WriteJSON(w, http.StatusOK, book)
}

func (d *Deps) shareCommunityBooks(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Books        []sync.BookShareItem `json:"books"`
		Acknowledged bool                 `json:"acknowledged"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if !DecodeJSON(w, r, &req) {
		return
	}
	if !req.Acknowledged {
		BadRequest(w, "review the metadata and confirm that the books may be shared")
		return
	}
	if !d.requireSync(w) {
		return
	}
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(50 * time.Second))
	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()
	result, err := d.Sync.ShareBooks(ctx, req.Books)
	writeBookShareResult(w, r, result, err)
}

func (d *Deps) removeCommunityBook(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID string `json:"id"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1024)
	if !DecodeJSON(w, r, &req) || !d.requireSync(w) {
		return
	}
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(50 * time.Second))
	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()
	result, err := d.Sync.RemoveCommunityBook(ctx, req.ID)
	writeBookShareResult(w, r, result, err)
}

func writeBookShareResult(w http.ResponseWriter, r *http.Request, result sync.BookShareResult, err error) {
	switch {
	case err == nil:
		WriteJSON(w, http.StatusOK, result)
	case errors.Is(err, store.ErrNotFound):
		NotFound(w, "selected book not found")
	case errors.Is(err, sync.ErrBookShareSelection):
		BadRequest(w, err.Error())
	case errors.Is(err, sync.ErrBookShareOwner):
		WriteProblem(w, http.StatusForbidden, "Forbidden", err.Error())
	case errors.Is(err, sync.ErrBookShareBusy), errors.Is(err, sync.ErrBookShareChanged):
		Conflict(w, err.Error())
	case errors.Is(err, sync.ErrNoToken), errors.Is(err, sync.ErrUnauthorized):
		Conflict(w, "connect GitHub in Settings first")
	default:
		slog.ErrorContext(r.Context(), "community book share", "err", err)
		BadGateway(w, "GitHub could not finish the book contribution")
	}
}
