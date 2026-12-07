// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package api

import (
	"crypto/rand"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/Yescrypt/ToolBook/internal/model"
	"github.com/Yescrypt/ToolBook/internal/sanitize"
	"github.com/Yescrypt/ToolBook/internal/store"
	"github.com/Yescrypt/ToolBook/internal/validate"
)

// RegisterCommandRoutes wires the command endpoints (SPEC §8.4).
func RegisterCommandRoutes(mux *http.ServeMux, deps *Deps) {
	mux.HandleFunc("GET /api/v1/tools/{slug}/commands", deps.handleListCommands)
	mux.HandleFunc("POST /api/v1/tools/{slug}/commands", deps.handleCreateCommand)
	mux.HandleFunc("GET /api/v1/commands/{id}", deps.handleGetCommand)
	mux.HandleFunc("PATCH /api/v1/commands/{id}", deps.handlePatchCommand)
	mux.HandleFunc("DELETE /api/v1/commands/{id}", deps.handleDeleteCommand)
	mux.HandleFunc("POST /api/v1/commands/check-duplicate", deps.handleCheckDuplicate)
}

type createCommandRequest struct {
	Category    string             `json:"category"`
	Title       model.LangText     `json:"title"`
	Command     string             `json:"command"`
	Explanation model.Explanation  `json:"explanation"`
	Targets     []model.TargetKind `json:"targets"`
	Tags        []model.Tag        `json:"tags"`
	Risk        model.Risk         `json:"risk"`
	OS          []model.OS         `json:"os"`
	Author      string             `json:"author"`
}

type patchCommandRequest struct {
	Category    *string             `json:"category"`
	Title       *model.LangText     `json:"title"`
	Command     *string             `json:"command"`
	Explanation *model.Explanation  `json:"explanation"`
	Targets     *[]model.TargetKind `json:"targets"`
	Tags        *[]model.Tag        `json:"tags"`
	Risk        *model.Risk         `json:"risk"`
	OS          *[]model.OS         `json:"os"`
	Author      *string             `json:"author"`
}

// CommandDetail is a command with its row source (core/local/override).
type CommandDetail = store.CommandDetail

func nowRFC3339() string { return time.Now().UTC().Format(time.RFC3339) }

func serverError(w http.ResponseWriter, r *http.Request, err error) {
	slog.ErrorContext(r.Context(), "api: command handler failed", "err", err)
	InternalError(w, "internal error")
}

// sanitizeCommand cleans every user-supplied text field in place. The
// explanation bodies are copied so the caller's structs are not aliased.
func sanitizeCommand(c *model.Command) {
	c.Command = sanitize.CommandText(c.Command)
	c.Title.UZ, c.Title.EN = sanitize.Text(c.Title.UZ), sanitize.Text(c.Title.EN)
	c.Author = sanitize.Text(c.Author)
	clean := func(b *model.ExplanationBody) *model.ExplanationBody {
		if b == nil {
			return nil
		}
		n := model.ExplanationBody{
			Summary: sanitize.Text(b.Summary), Example: sanitize.Text(b.Example), Notes: sanitize.Markdown(b.Notes),
		}
		for _, f := range b.Flags {
			n.Flags = append(n.Flags, model.Flag{Flag: sanitize.Text(f.Flag), Desc: sanitize.Text(f.Desc)})
		}
		return &n
	}
	c.Explanation.UZ, c.Explanation.EN = clean(c.Explanation.UZ), clean(c.Explanation.EN)
}

// validateCommand returns false (after writing the response) when cmd is
// invalid, a duplicate, or on internal error.
func (d *Deps) validateCommand(w http.ResponseWriter, r *http.Request, toolSlug string, cmd model.Command) bool {
	cats, err := d.Store.CategorySlugsForTool(r.Context(), toolSlug)
	if err != nil {
		serverError(w, r, err)
		return false
	}
	opts, err := validate.DefaultOptions()
	if err != nil {
		serverError(w, r, err)
		return false
	}
	var errs []FieldError
	if cmd.Category == "" || !cats[cmd.Category] {
		errs = append(errs, FieldError{"category", "E_CATEGORY", "category must be an existing category of this tool"})
	}
	if !model.ValidRisk(cmd.Risk) {
		errs = append(errs, FieldError{"risk", "E_RISK", "risk must be one of passive/noisy/attack"})
	}
	for _, t := range cmd.Targets {
		if !model.ValidTargetKind(t) {
			errs = append(errs, FieldError{"targets", "E_TARGET", "unknown target " + string(t)})
		}
	}
	for _, tg := range cmd.Tags {
		if !model.ValidTag(tg) {
			errs = append(errs, FieldError{"tags", "E_TAG", "unknown tag " + string(tg)})
		}
	}
	for _, o := range cmd.OS {
		if !model.ValidOS(o) {
			errs = append(errs, FieldError{"os", "E_OS", "unknown os " + string(o)})
		}
	}
	fs := validate.ValidateCommand("", cmd, cats, opts)
	for _, f := range fs {
		// Only error-severity findings block the write; warnings (e.g.
		// W_TRANSLATION for a missing uz/en pair) and info findings are
		// SPEC-valid states (SPEC §11, §15.3) and must not reject it.
		if f.Severity != validate.SeverityError {
			continue
		}
		errs = append(errs, FieldError{Field: f.Pointer, Code: string(f.Code), Message: f.Message})
	}
	if len(errs) > 0 {
		ValidationFailed(w, errs...)
		return false
	}
	dup, err := d.Store.DuplicateID(r.Context(), toolSlug, cmd.Command, cmd.ID)
	if err != nil {
		serverError(w, r, err)
		return false
	}
	if dup != "" {
		Conflict(w, "duplicate command")
		return false
	}
	return true
}

func (d *Deps) toolOr404(w http.ResponseWriter, r *http.Request, slug string) bool {
	ok, err := d.Store.ActiveToolExists(r.Context(), slug)
	if err != nil {
		serverError(w, r, err)
		return false
	}
	if !ok {
		NotFound(w, "tool not found")
	}
	return ok
}

// commandFilter parses the filters shared by list and search. Invalid
// tag/risk/target values are ignored, never a 400.
func commandFilter(r *http.Request) store.CommandFilter {
	q := r.URL.Query()
	f := store.CommandFilter{Category: q.Get("category"), Query: q.Get("q")}
	for _, t := range strings.Split(q.Get("tags"), ",") {
		if tg := model.Tag(strings.TrimSpace(t)); model.ValidTag(tg) {
			f.Tags = append(f.Tags, tg)
		}
	}
	if rk := model.Risk(q.Get("risk")); model.ValidRisk(rk) {
		f.Risk = &rk
	}
	if tk := model.TargetKind(q.Get("target")); model.ValidTargetKind(tk) {
		f.Target = tk
	}
	mo := q.Get("match_only")
	f.MatchOnly = mo == "true" || mo == "1"
	return f
}

func (d *Deps) handleListCommands(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if !d.toolOr404(w, r, slug) {
		return
	}
	f := commandFilter(r)
	page := ParsePage(r)
	items, total, err := d.Store.ListCommands(r.Context(), slug, f, PerPage, Offset(page))
	if err != nil {
		serverError(w, r, err)
		return
	}
	WriteJSON(w, http.StatusOK, NewPage(items, page, total))
}

func (d *Deps) handleCreateCommand(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if !d.toolOr404(w, r, slug) {
		return
	}
	var req createCommandRequest
	if !DecodeJSON(w, r, &req) {
		return
	}
	id, err := ulid.New(ulid.Timestamp(time.Now()), rand.Reader)
	if err != nil {
		serverError(w, r, err)
		return
	}
	now := nowRFC3339()
	cmd := model.Command{
		ID:       id.String(),
		Category: req.Category, Title: req.Title, Command: req.Command, Explanation: req.Explanation,
		Targets: req.Targets, Tags: req.Tags, Risk: req.Risk, OS: req.OS, Author: req.Author,
		Created: now, Updated: now,
	}
	sanitizeCommand(&cmd)
	if !d.validateCommand(w, r, slug, cmd) {
		return
	}
	if err := d.Store.CreateCommand(r.Context(), slug, cmd); err != nil {
		if errors.Is(err, store.ErrDuplicate) {
			Conflict(w, "duplicate command")
			return
		}
		serverError(w, r, err)
		return
	}
	WriteJSON(w, http.StatusCreated, CommandDetail{Command: cmd, Source: "local"})
}

func (d *Deps) handleGetCommand(w http.ResponseWriter, r *http.Request) {
	c, _, err := d.Store.GetCommand(r.Context(), r.PathValue("id"))
	if errors.Is(err, store.ErrNotFound) {
		NotFound(w, "command not found")
		return
	}
	if err != nil {
		serverError(w, r, err)
		return
	}
	WriteJSON(w, http.StatusOK, c)
}

func (d *Deps) handlePatchCommand(w http.ResponseWriter, r *http.Request) {
	detail, slug, err := d.Store.GetCommand(r.Context(), r.PathValue("id"))
	cmd := detail.Command
	if errors.Is(err, store.ErrNotFound) {
		NotFound(w, "command not found")
		return
	}
	if err != nil {
		serverError(w, r, err)
		return
	}
	var req patchCommandRequest
	if !DecodeJSON(w, r, &req) {
		return
	}
	if req.Category != nil {
		cmd.Category = *req.Category
	}
	if req.Title != nil {
		cmd.Title = *req.Title
	}
	if req.Command != nil {
		cmd.Command = *req.Command
	}
	if req.Explanation != nil {
		cmd.Explanation = *req.Explanation
	}
	if req.Targets != nil {
		cmd.Targets = *req.Targets
	}
	if req.Tags != nil {
		cmd.Tags = *req.Tags
	}
	if req.Risk != nil {
		cmd.Risk = *req.Risk
	}
	if req.OS != nil {
		cmd.OS = *req.OS
	}
	if req.Author != nil {
		cmd.Author = *req.Author
	}
	cmd.Updated = nowRFC3339()
	sanitizeCommand(&cmd)
	if !d.validateCommand(w, r, slug, cmd) {
		return
	}
	if err := d.Store.UpdateCommand(r.Context(), cmd); err != nil {
		switch {
		case errors.Is(err, store.ErrDuplicate):
			Conflict(w, "duplicate command")
		case errors.Is(err, store.ErrNotFound):
			NotFound(w, "command not found")
		default:
			serverError(w, r, err)
		}
		return
	}
	src := detail.Source
	if src == "core" {
		src = "override" // UpdateCommand flips core rows
	}
	WriteJSON(w, http.StatusOK, CommandDetail{Command: cmd, Source: src})
}

func (d *Deps) handleDeleteCommand(w http.ResponseWriter, r *http.Request) {
	err := d.Store.DeleteCommand(r.Context(), r.PathValue("id"))
	if errors.Is(err, store.ErrNotFound) {
		NotFound(w, "command not found")
		return
	}
	if err != nil {
		serverError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type checkDuplicateRequest struct {
	Tool    string `json:"tool"`
	Command string `json:"command"`
}

type checkDuplicateResponse struct {
	Duplicate *string  `json:"duplicate"`
	Near      []string `json:"near"`
}

func (d *Deps) handleCheckDuplicate(w http.ResponseWriter, r *http.Request) {
	var req checkDuplicateRequest
	if !DecodeJSON(w, r, &req) {
		return
	}
	if !d.toolOr404(w, r, req.Tool) {
		return
	}
	cmd := sanitize.CommandText(req.Command)
	dup, err := d.Store.DuplicateID(r.Context(), req.Tool, cmd, "")
	if err != nil {
		serverError(w, r, err)
		return
	}
	rows, err := d.Store.CommandsByTool(r.Context(), req.Tool)
	if err != nil {
		serverError(w, r, err)
		return
	}
	resp := checkDuplicateResponse{Near: []string{}}
	if dup != "" {
		resp.Duplicate = &dup
	}
	want := validate.SortedTokenHash(cmd)
	for _, p := range rows {
		if p.ID != dup && validate.SortedTokenHash(p.Command) == want {
			resp.Near = append(resp.Near, p.ID)
		}
	}
	WriteJSON(w, http.StatusOK, resp)
}
