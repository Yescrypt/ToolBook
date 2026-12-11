// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

package api

import (
	"crypto/sha256"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/Yescrypt/ToolBook/internal/catalogue"
	"github.com/Yescrypt/ToolBook/internal/coredata"
	"github.com/Yescrypt/ToolBook/internal/model"
	"github.com/Yescrypt/ToolBook/internal/sync"
)

const catalogueKey = "toolbox.preferences"

type catalogueState struct {
	Revision string                `json:"revision"`
	Data     catalogue.Preferences `json:"data"`
}

func RegisterCatalogueRoutes(mux *http.ServeMux, d *Deps) {
	mux.HandleFunc("POST /api/v1/toolbox/asvs/preview", handleASVSPreview)
	mux.HandleFunc("GET /api/v1/toolbox/preferences", d.handleCataloguePreferences)
	mux.HandleFunc("PUT /api/v1/toolbox/preferences", d.handleCataloguePreferences)
	mux.HandleFunc("GET /api/v1/toolbox/scan", d.handleCatalogueScan)
	mux.HandleFunc("POST /api/v1/toolbox/scan", d.handleCatalogueScan)
	mux.HandleFunc("GET /api/v1/toolbox/releases/{slug}", d.handleCatalogueRelease)
	mux.HandleFunc("POST /api/v1/toolbox/releases/{slug}", d.handleCatalogueRelease)
	mux.HandleFunc("GET /api/v1/toolbox/changes", d.handleCatalogueChanges)
	mux.HandleFunc("GET /api/v1/toolbox/news", handleCatalogueNews)
}

func revision(value string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(value)))
}

func (d *Deps) handleCataloguePreferences(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	raw, exists, err := d.Store.GetSetting(ctx, catalogueKey)
	if err != nil {
		fail(w, r, err, "")
		return
	}
	state := catalogueState{Revision: revision(raw)}
	if r.Method == http.MethodGet {
		if exists {
			if err := json.Unmarshal([]byte(raw), &state.Data); err != nil {
				fail(w, r, err, "")
				return
			}
		}
		WriteJSON(w, http.StatusOK, state)
		return
	}
	var next catalogueState
	if !DecodeJSON(w, r, &next) {
		return
	}
	if !next.Data.Valid() {
		BadRequest(w, "Invalid Tool Center data or storage limit exceeded.")
		return
	}
	if next.Revision != state.Revision {
		Conflict(w, "Tool Center data changed in another tab. Try again.")
		return
	}
	encoded, err := json.Marshal(next.Data)
	if err != nil {
		fail(w, r, err, "")
		return
	}
	// Leave space for the revision and request structure within the body limit.
	if len(encoded) > 900_000 {
		BadRequest(w, "Tool Center data exceeds its storage limit.")
		return
	}
	var previous *string
	if exists {
		previous = &raw
	}
	ok, err := d.Store.CompareAndSwapSetting(ctx, catalogueKey, previous, string(encoded))
	if err != nil {
		fail(w, r, err, "")
		return
	}
	if !ok {
		Conflict(w, "Tool Center data changed in another tab. Try again.")
		return
	}
	next.Revision = revision(string(encoded))
	WriteJSON(w, http.StatusOK, next)
}

func (d *Deps) handleCatalogueScan(w http.ResponseWriter, r *http.Request) {
	// A current scan describes this installation. Backups and device exports
	// include only the snapshots the user chose to save.
	path := filepath.Join(d.DataDir, "toolbox-inventory.json")
	if r.Method == http.MethodGet {
		raw, err := os.ReadFile(path)
		if errors.Is(err, fs.ErrNotExist) {
			WriteJSON(w, http.StatusOK, nil)
			return
		}
		if err != nil {
			fail(w, r, err, "")
			return
		}
		var cached catalogue.Inventory
		if err := json.Unmarshal(raw, &cached); err != nil {
			fail(w, r, err, "")
			return
		}
		WriteJSON(w, http.StatusOK, cached)
		return
	}
	rows, _, err := d.Store.ListTools(r.Context(), "", "", -1, 0)
	if err != nil {
		fail(w, r, err, "")
		return
	}
	tools := make([]model.Tool, 0, len(rows))
	for _, row := range rows {
		tools = append(tools, row.Tool)
	}
	inventory := catalogue.Scan(tools)
	if err := writeCatalogueScan(path, inventory); err != nil {
		fail(w, r, err, "")
		return
	}
	WriteJSON(w, http.StatusOK, inventory)
}

func writeCatalogueScan(path string, inventory catalogue.Inventory) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".toolbox-inventory-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(file.Name()) }()
	encodeErr := json.NewEncoder(file).Encode(inventory)
	closeErr := file.Close()
	if err := errors.Join(encodeErr, closeErr); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

func (d *Deps) handleCatalogueRelease(w http.ResponseWriter, r *http.Request) {
	tool, err := d.Store.GetTool(r.Context(), r.PathValue("slug"))
	if err != nil {
		fail(w, r, err, "tool not found")
		return
	}
	source := tool.Repo
	if source == "" {
		source = tool.Homepage
	}
	key := "toolbox.release." + tool.Slug
	raw, exists, err := d.Store.GetSetting(r.Context(), key)
	if err != nil {
		fail(w, r, err, "")
		return
	}
	type cachedRelease struct {
		Source  string            `json:"source"`
		Release catalogue.Release `json:"release"`
	}
	var cache cachedRelease
	if exists {
		if err := json.Unmarshal([]byte(raw), &cache); err != nil {
			fail(w, r, err, "")
			return
		}
	}
	if r.Method == http.MethodGet {
		if cache.Source != source || cache.Release.CheckedAt.IsZero() {
			WriteJSON(w, http.StatusOK, nil)
			return
		}
		WriteJSON(w, http.StatusOK, cache.Release)
		return
	}
	result, err := catalogue.CheckRelease(r.Context(), source)
	if errors.Is(err, catalogue.ErrUnsupportedRepository) && source != tool.Homepage {
		result, err = catalogue.CheckRelease(r.Context(), tool.Homepage)
	}
	if errors.Is(err, catalogue.ErrUnsupportedRepository) {
		BadRequest(w, "Release checks require a GitHub repository.")
		return
	}
	if err != nil {
		BadGateway(w, "GitHub release data is unavailable. Try again later.")
		return
	}
	result.CheckedAt = time.Now().UTC()
	if cache.Source == source && result.Tag != "" {
		result.PreviousTag = cache.Release.PreviousTag
		if cache.Release.Tag != "" && cache.Release.Tag != result.Tag {
			result.PreviousTag = cache.Release.Tag
		}
	}
	encoded, err := json.Marshal(cachedRelease{Source: source, Release: result})
	if err != nil {
		fail(w, r, err, "")
		return
	}
	if err := d.Store.SetSetting(r.Context(), key, string(encoded)); err != nil {
		fail(w, r, err, "")
		return
	}
	WriteJSON(w, http.StatusOK, result)
}

func (d *Deps) handleCatalogueChanges(w http.ResponseWriter, r *http.Request) {
	changes, err := sync.PreviewCatalogue(r.Context(), d.Store, d.DataDir)
	if err != nil {
		fail(w, r, err, "")
		return
	}
	WriteJSON(w, http.StatusOK, changes)
}

func handleCatalogueNews(w http.ResponseWriter, _ *http.Request) {
	raw, err := fs.ReadFile(coredata.FS(), "catalogue-changes.json")
	if errors.Is(err, fs.ErrNotExist) {
		WriteJSON(w, http.StatusOK, nil)
		return
	}
	if err != nil || !json.Valid(raw) {
		InternalError(w, "The embedded catalogue changelog could not be read.")
		return
	}
	WriteJSON(w, http.StatusOK, json.RawMessage(raw))
}

func handleASVSPreview(w http.ResponseWriter, r *http.Request) {
	var body struct {
		CSV string `json:"csv"`
	}
	if !DecodeJSON(w, r, &body) {
		return
	}
	parser := csv.NewReader(strings.NewReader(strings.TrimPrefix(body.CSV, "\ufeff")))
	header, err := parser.Read()
	if err != nil {
		BadRequest(w, "Choose an OWASP ASVS 5.0 CSV")
		return
	}
	idColumn, textColumn := slices.Index(header, "req_id"), slices.Index(header, "req_description")
	if idColumn < 0 || textColumn < 0 || !slices.Contains(header, "L") {
		BadRequest(w, "Missing ASVS 5.0 CSV columns")
		return
	}
	rows, err := parser.ReadAll()
	if err != nil || len(rows) == 0 || len(rows) > 400 {
		BadRequest(w, "Invalid ASVS CSV content")
		return
	}
	items := make([]catalogue.Requirement, 0, len(rows))
	seen := make(map[string]bool)
	for _, row := range rows {
		id := strings.TrimSpace(row[idColumn])
		description := strings.Join(strings.Fields(row[textColumn]), " ")
		if !catalogue.ASVSRequirementID.MatchString(id) || seen[id] || description == "" || len(description) > 4000 {
			BadRequest(w, "Invalid or duplicate ASVS requirement")
			return
		}
		seen[id] = true
		items = append(items, catalogue.Requirement{ID: id, Description: description, Status: "pending"})
	}
	WriteJSON(w, http.StatusOK, items)
}
