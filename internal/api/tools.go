// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package api

import (
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"strings"

	"github.com/Yescrypt/ToolBook/internal/icons"
	"github.com/Yescrypt/ToolBook/internal/model"
	"github.com/Yescrypt/ToolBook/internal/sanitize"
	"github.com/Yescrypt/ToolBook/internal/store"
	"github.com/Yescrypt/ToolBook/internal/validate"
)

var slugRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)

// Response shapes live in the store package; aliased here for the API surface.
type (
	SectionSummary = store.SectionSummary
	ToolListItem   = store.ToolListItem
	CategoryDetail = store.CategoryDetail
)

// ToolDetail is a tool with its categories.
type ToolDetail struct {
	model.Tool
	Source     string           `json:"source"`
	Categories []CategoryDetail `json:"categories"`
}

type createToolRequest struct {
	Slug          string          `json:"slug"`
	Name          string          `json:"name"`
	Section       string          `json:"section"`
	ExtraSections []string        `json:"extra_sections"`
	Description   model.LangText  `json:"description"`
	Homepage      string          `json:"homepage"`
	Repo          string          `json:"repo"`
	OS            []model.OS      `json:"os"`
	Tags          []model.Tag     `json:"tags"`
	Install       []model.Install `json:"install"`
}

type patchToolRequest struct {
	Name          *string          `json:"name"`
	Description   *model.LangText  `json:"description"`
	Homepage      *string          `json:"homepage"`
	Repo          *string          `json:"repo"`
	OS            *[]model.OS      `json:"os"`
	Tags          *[]model.Tag     `json:"tags"`
	ExtraSections *[]string        `json:"extra_sections"`
	Install       *[]model.Install `json:"install"`
	Icon          *model.Icon      `json:"icon"`
}

type categoryRequest struct {
	Slug  string         `json:"slug"`
	Order int            `json:"order"`
	Name  model.LangText `json:"name"`
}

type patchCategoryRequest struct {
	Order *int            `json:"order"`
	Name  *model.LangText `json:"name"`
}

// RegisterToolRoutes mounts the sections/tools/categories endpoints (SPEC §8.4).
func RegisterToolRoutes(mux *http.ServeMux, deps *Deps) {
	mux.HandleFunc("GET /api/v1/sections", deps.handleSections)
	mux.HandleFunc("GET /api/v1/tools", deps.handleListTools)
	mux.HandleFunc("POST /api/v1/tools", deps.handleCreateTool)
	mux.HandleFunc("GET /api/v1/tools/{slug}", deps.handleGetTool)
	mux.HandleFunc("PATCH /api/v1/tools/{slug}", deps.handlePatchTool)
	mux.HandleFunc("DELETE /api/v1/tools/{slug}", deps.handleDeleteTool)
	mux.HandleFunc("POST /api/v1/tools/{slug}/categories", deps.handleCreateCategory)
	mux.HandleFunc("PATCH /api/v1/tools/{slug}/categories/{cat}", deps.handlePatchCategory)
	mux.HandleFunc("DELETE /api/v1/tools/{slug}/categories/{cat}", deps.handleDeleteCategory)
}

// fail maps a store error to a response: ErrNotFound -> 404, else 500.
func fail(w http.ResponseWriter, r *http.Request, err error, notFound string) {
	if errors.Is(err, store.ErrNotFound) {
		NotFound(w, notFound)
		return
	}
	slog.ErrorContext(r.Context(), "tools handler", "err", err)
	InternalError(w, "internal error")
}

// findingErrs keeps only error-severity findings — warnings (e.g.
// W_TRANSLATION for a missing uz/en pair) and info findings are SPEC-valid
// states (SPEC §11, §15.3) and must not reject the write.
func findingErrs(fs []validate.Finding) []FieldError {
	var out []FieldError
	for _, f := range fs {
		if f.Severity != validate.SeverityError {
			continue
		}
		out = append(out, FieldError{Field: f.Pointer, Code: string(f.Code), Message: f.Message})
	}
	return out
}

// sanitizeLangText applies sanitize.Text to both languages of a LangText
// field (SPEC §12.4 — every stored text field is sanitized on write).
func sanitizeLangText(t model.LangText) model.LangText {
	return model.LangText{UZ: sanitize.Text(t.UZ), EN: sanitize.Text(t.EN)}
}

// sanitizeInstall cleans each install row's command text.
func sanitizeInstall(in []model.Install) []model.Install {
	out := make([]model.Install, len(in))
	for i, r := range in {
		out[i] = model.Install{Method: r.Method, Command: sanitize.CommandText(r.Command)}
	}
	return out
}

// httpURL reports whether s is empty or an http(s) URL — homepage/repo are
// rendered as links by the frontend, so a javascript:/data: scheme must
// never be stored.
func httpURL(s string) bool {
	return s == "" || strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://")
}

// checkToolFields validates the shared tool fields; slug/section checks are
// the caller's concern.
func checkToolFields(t model.Tool) []FieldError {
	var errs []FieldError
	if t.Name == "" || len(t.Name) > 64 {
		errs = append(errs, FieldError{"name", "E_NAME", "name must be 1-64 characters"})
	}
	if !httpURL(t.Homepage) {
		errs = append(errs, FieldError{"homepage", "E_URL", "homepage must be an http(s) URL"})
	}
	if !httpURL(t.Repo) {
		errs = append(errs, FieldError{"repo", "E_URL", "repo must be an http(s) URL"})
	}
	for _, s := range t.ExtraSections {
		if !model.ValidSection(s) {
			errs = append(errs, FieldError{"extra_sections", "E_SECTION", "unknown section " + s})
		}
	}
	for _, o := range t.OS {
		if !model.ValidOS(o) {
			errs = append(errs, FieldError{"os", "E_OS", "unknown os " + string(o)})
		}
	}
	for _, row := range t.Install {
		if !model.ValidInstallMethod(row.Method) {
			errs = append(errs, FieldError{"install", "E_INSTALL_METHOD", "unknown install method " + string(row.Method)})
		}
	}
	for _, tag := range t.Tags {
		if !model.ValidTag(tag) {
			errs = append(errs, FieldError{"tags", "E_TAG", "unknown tag " + string(tag)})
		}
	}
	return append(errs, findingErrs(validate.ValidateToolMeta(t))...)
}

func (d *Deps) handleSections(w http.ResponseWriter, r *http.Request) {
	out, err := d.Store.ListSections(r.Context())
	if err != nil {
		fail(w, r, err, "")
		return
	}
	WriteJSON(w, http.StatusOK, out)
}

func (d *Deps) handleListTools(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	section := q.Get("section")
	if section != "" && !model.ValidSection(section) {
		WriteJSON(w, http.StatusOK, NewPage([]ToolListItem{}, 1, 0))
		return
	}
	page := ParsePage(r)
	items, total, err := d.Store.ListTools(r.Context(), section, q.Get("q"), PerPage, Offset(page))
	if err != nil {
		fail(w, r, err, "")
		return
	}
	WriteJSON(w, http.StatusOK, NewPage(items, page, total))
}

func (d *Deps) handleCreateTool(w http.ResponseWriter, r *http.Request) {
	var req createToolRequest
	if !DecodeJSON(w, r, &req) {
		return
	}
	t := model.Tool{
		Slug: req.Slug, Name: sanitize.Text(req.Name), Section: req.Section, ExtraSections: req.ExtraSections,
		Description: sanitizeLangText(req.Description), Homepage: sanitize.Text(req.Homepage), Repo: sanitize.Text(req.Repo),
		OS: req.OS, Tags: req.Tags, Install: sanitizeInstall(req.Install),
	}
	errs := checkToolFields(t)
	if !slugRe.MatchString(t.Slug) {
		errs = append(errs, FieldError{"slug", "E_SLUG", "slug must match ^[a-z0-9][a-z0-9-]{0,62}$"})
	} else if exists, err := d.Store.ToolExists(r.Context(), t.Slug); err != nil {
		fail(w, r, err, "")
		return
	} else if exists {
		errs = append(errs, FieldError{"slug", "E_SLUG", "slug already exists"})
	}
	if !model.ValidSection(t.Section) {
		errs = append(errs, FieldError{"section", "E_SECTION", "unknown section"})
	}
	if len(errs) > 0 {
		ValidationFailed(w, errs...)
		return
	}
	created, err := d.Store.CreateTool(r.Context(), t)
	if errors.Is(err, store.ErrDuplicate) {
		ValidationFailed(w, FieldError{"slug", "E_SLUG", "slug already exists"})
		return
	}
	if err != nil {
		fail(w, r, err, "")
		return
	}
	WriteJSON(w, http.StatusCreated, ToolDetail{Tool: created, Source: "local", Categories: []CategoryDetail{}})
}

func (d *Deps) handleGetTool(w http.ResponseWriter, r *http.Request) {
	t, err := d.Store.GetTool(r.Context(), r.PathValue("slug"))
	if err != nil {
		fail(w, r, err, "tool not found")
		return
	}
	cats, err := d.Store.ListCategories(r.Context(), t.Slug)
	if err != nil {
		fail(w, r, err, "")
		return
	}
	src, err := d.Store.ToolSource(r.Context(), t.Slug)
	if err != nil {
		fail(w, r, err, "tool not found")
		return
	}
	WriteJSON(w, http.StatusOK, ToolDetail{Tool: t, Source: src, Categories: cats})
}

func (d *Deps) handlePatchTool(w http.ResponseWriter, r *http.Request) {
	var req patchToolRequest // unknown keys (incl. section/slug) are rejected as 400 by DecodeJSON
	if !DecodeJSON(w, r, &req) {
		return
	}
	t, err := d.Store.GetTool(r.Context(), r.PathValue("slug"))
	if err != nil {
		fail(w, r, err, "tool not found")
		return
	}
	if req.Name != nil {
		t.Name = sanitize.Text(*req.Name)
	}
	if req.Description != nil {
		t.Description = sanitizeLangText(*req.Description)
	}
	if req.Homepage != nil {
		t.Homepage = sanitize.Text(*req.Homepage)
	}
	if req.Repo != nil {
		t.Repo = sanitize.Text(*req.Repo)
	}
	if req.OS != nil {
		t.OS = *req.OS
	}
	if req.Tags != nil {
		t.Tags = *req.Tags
	}
	if req.ExtraSections != nil {
		t.ExtraSections = *req.ExtraSections
	}
	if req.Install != nil {
		t.Install = sanitizeInstall(*req.Install)
	}
	if errs := checkToolFields(t); len(errs) > 0 {
		ValidationFailed(w, errs...)
		return
	}
	if req.Icon != nil {
		switch req.Icon.Type {
		case model.IconUpload:
			WriteProblem(w, http.StatusUnprocessableEntity, "Validation failed", "use PUT /tools/{slug}/icon to upload an image")
			return
		case model.IconSimpleIcons:
			if _, ok := icons.FindSimpleIcon(req.Icon.Value); !ok {
				ValidationFailed(w, FieldError{Field: "icon.value", Code: "invalid", Message: "unknown simple-icons slug"})
				return
			}
		case model.IconLetter:
			req.Icon.Value = ""
		default:
			BadRequest(w, "invalid icon type")
			return
		}
	}
	if err := d.Store.UpdateTool(r.Context(), t); err != nil {
		fail(w, r, err, "tool not found")
		return
	}
	if req.Icon != nil {
		if err := d.Store.SetToolIcon(r.Context(), t.Slug, *req.Icon); err != nil {
			fail(w, r, err, "tool not found")
			return
		}
		t.Icon = req.Icon
	}
	src, err := d.Store.ToolSource(r.Context(), t.Slug)
	if err != nil {
		fail(w, r, err, "tool not found")
		return
	}
	WriteJSON(w, http.StatusOK, ToolDetail{Tool: t, Source: src})
}

func (d *Deps) handleDeleteTool(w http.ResponseWriter, r *http.Request) {
	if err := d.Store.DeleteTool(r.Context(), r.PathValue("slug")); err != nil {
		fail(w, r, err, "tool not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (d *Deps) handleCreateCategory(w http.ResponseWriter, r *http.Request) {
	var req categoryRequest
	if !DecodeJSON(w, r, &req) {
		return
	}
	slug := r.PathValue("slug")
	if _, err := d.Store.GetTool(r.Context(), slug); err != nil {
		fail(w, r, err, "tool not found")
		return
	}
	cat := model.Category{Slug: req.Slug, Order: req.Order,
		Name: model.LangText{UZ: sanitize.Text(req.Name.UZ), EN: sanitize.Text(req.Name.EN)}}
	var errs []FieldError
	if !slugRe.MatchString(cat.Slug) {
		errs = append(errs, FieldError{"slug", "E_SLUG", "slug must match ^[a-z0-9][a-z0-9-]{0,62}$"})
	}
	if cat.Name.IsEmpty() {
		errs = append(errs, FieldError{"name", "E_NAME", "name needs uz or en text"})
	}
	existing, err := d.Store.ListCategories(r.Context(), slug)
	if err != nil {
		fail(w, r, err, "")
		return
	}
	have := map[string]bool{}
	for _, c := range existing {
		have[c.Slug] = true
	}
	errs = append(errs, findingErrs(validate.ValidateCategory(cat, have))...)
	if len(errs) > 0 {
		ValidationFailed(w, errs...)
		return
	}
	if err := d.Store.CreateCategory(r.Context(), slug, cat); err != nil {
		fail(w, r, err, "tool not found")
		return
	}
	WriteJSON(w, http.StatusCreated, cat)
}

func (d *Deps) handlePatchCategory(w http.ResponseWriter, r *http.Request) {
	var req patchCategoryRequest
	if !DecodeJSON(w, r, &req) {
		return
	}
	slug, catSlug := r.PathValue("slug"), r.PathValue("cat")
	if _, err := d.Store.GetTool(r.Context(), slug); err != nil {
		fail(w, r, err, "tool not found")
		return
	}
	cats, err := d.Store.ListCategories(r.Context(), slug)
	if err != nil {
		fail(w, r, err, "")
		return
	}
	var cat *model.Category
	for _, c := range cats {
		if c.Slug == catSlug {
			c := c.Category
			cat = &c
		}
	}
	if cat == nil {
		NotFound(w, "category not found")
		return
	}
	if req.Order != nil {
		cat.Order = *req.Order
	}
	if req.Name != nil {
		cat.Name = model.LangText{UZ: sanitize.Text(req.Name.UZ), EN: sanitize.Text(req.Name.EN)}
		if cat.Name.IsEmpty() {
			ValidationFailed(w, FieldError{"name", "E_NAME", "name needs uz or en text"})
			return
		}
	}
	if err := d.Store.UpdateCategory(r.Context(), slug, *cat); err != nil {
		fail(w, r, err, "category not found")
		return
	}
	WriteJSON(w, http.StatusOK, cat)
}

func (d *Deps) handleDeleteCategory(w http.ResponseWriter, r *http.Request) {
	slug, cat := r.PathValue("slug"), r.PathValue("cat")
	if _, err := d.Store.GetTool(r.Context(), slug); err != nil {
		fail(w, r, err, "tool not found")
		return
	}
	has, err := d.Store.CategoryHasCommands(r.Context(), slug, cat)
	if err != nil {
		fail(w, r, err, "")
		return
	}
	if has {
		Conflict(w, "category has commands")
		return
	}
	if err := d.Store.DeleteCategory(r.Context(), slug, cat); err != nil {
		fail(w, r, err, "category not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
