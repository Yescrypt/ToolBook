// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package api

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/Yescrypt/ToolBook/internal/model"
	"github.com/Yescrypt/ToolBook/internal/sanitize"
	"github.com/Yescrypt/ToolBook/internal/store"
)

// RegisterWorkflowRoutes wires the workflow endpoints (SPEC §8.4).
func RegisterWorkflowRoutes(mux *http.ServeMux, deps *Deps) {
	mux.HandleFunc("GET /api/v1/workflows", deps.handleListWorkflows)
	mux.HandleFunc("GET /api/v1/workflows/{slug}", deps.handleGetWorkflow)
	mux.HandleFunc("POST /api/v1/workflows", deps.handleCreateWorkflow)
	mux.HandleFunc("PATCH /api/v1/workflows/{slug}", deps.handlePatchWorkflow)
	mux.HandleFunc("DELETE /api/v1/workflows/{slug}", deps.handleDeleteWorkflow)
}

// WorkflowDetail is a workflow with its row source (core/local/override).
// Only the single-workflow endpoints carry it; the list is a bare array of
// model.Workflow.
type WorkflowDetail struct {
	model.Workflow
	Source string `json:"source"`
}

type createWorkflowRequest struct {
	Slug        string               `json:"slug"`
	Title       model.LangText       `json:"title"`
	Description model.LangText       `json:"description"`
	Targets     []model.TargetKind   `json:"targets"`
	Risk        model.Risk           `json:"risk"`
	Tags        []model.Tag          `json:"tags"`
	Steps       []model.WorkflowStep `json:"steps"`
	Author      string               `json:"author"`
}

type patchWorkflowRequest struct {
	Title       *model.LangText       `json:"title"`
	Description *model.LangText       `json:"description"`
	Targets     *[]model.TargetKind   `json:"targets"`
	Risk        *model.Risk           `json:"risk"`
	Tags        *[]model.Tag          `json:"tags"`
	Steps       *[]model.WorkflowStep `json:"steps"`
	Author      *string               `json:"author"`
}

var riskOrdinal = map[model.Risk]int{model.RiskPassive: 0, model.RiskNoisy: 1, model.RiskAttack: 2}

// sanitizeWorkflow cleans every user-supplied text field in place; the
// steps slice is copied so the caller's backing array is not mutated.
func sanitizeWorkflow(w *model.Workflow) {
	w.Title, w.Description = sanitizeLangText(w.Title), sanitizeLangText(w.Description)
	w.Author = sanitize.Text(w.Author)
	steps := make([]model.WorkflowStep, len(w.Steps))
	for i, s := range w.Steps {
		s.Note = sanitizeLangText(s.Note)
		if s.Inline != nil {
			in := model.InlineStep{Command: sanitize.CommandText(s.Inline.Command), Title: sanitizeLangText(s.Inline.Title)}
			s.Inline = &in
		}
		steps[i] = s
	}
	w.Steps = steps
}

// workflowErrors validates w (already sanitized). Referenced commands must
// exist, and w.Risk must be >= every referenced command's risk (SPEC §6.4).
func (d *Deps) workflowErrors(r *http.Request, w model.Workflow) ([]FieldError, error) {
	var errs []FieldError
	if w.Title.IsEmpty() {
		errs = append(errs, FieldError{"title", "E_TITLE", "title is required in at least one language"})
	}
	if !model.ValidRisk(w.Risk) {
		errs = append(errs, FieldError{"risk", "E_RISK", "risk must be one of passive/noisy/attack"})
	}
	for _, t := range w.Targets {
		if !model.ValidTargetKind(t) {
			errs = append(errs, FieldError{"targets", "E_TARGET", "unknown target " + string(t)})
		}
	}
	for _, tg := range w.Tags {
		if !model.ValidTag(tg) {
			errs = append(errs, FieldError{"tags", "E_TAG", "unknown tag " + string(tg)})
		}
	}
	maxStep := 0
	for i, s := range w.Steps {
		f := fmt.Sprintf("steps[%d]", i)
		if (s.CommandID != "") == (s.Inline != nil) {
			errs = append(errs, FieldError{f, "E_STEP", "exactly one of command_id or inline is required"})
			continue
		}
		if s.Inline != nil {
			if s.Inline.Command == "" {
				errs = append(errs, FieldError{f + ".inline.command", "E_STEP", "inline command must not be empty"})
			}
			continue
		}
		c, _, err := d.Store.GetCommand(r.Context(), s.CommandID)
		if errors.Is(err, store.ErrNotFound) {
			errs = append(errs, FieldError{f + ".command_id", "E_WORKFLOW_REF", "referenced command does not exist"})
			continue
		}
		if err != nil {
			return nil, err
		}
		maxStep = max(maxStep, riskOrdinal[c.Risk])
	}
	if model.ValidRisk(w.Risk) && riskOrdinal[w.Risk] < maxStep {
		errs = append(errs, FieldError{"risk", "E_WORKFLOW_RISK", "workflow risk must be at least the highest step risk"})
	}
	return errs, nil
}

func (d *Deps) handleListWorkflows(w http.ResponseWriter, r *http.Request) {
	items, err := d.Store.ListWorkflows(r.Context())
	if err != nil {
		serverError(w, r, err)
		return
	}
	WriteJSON(w, http.StatusOK, items)
}

func (d *Deps) handleGetWorkflow(w http.ResponseWriter, r *http.Request) {
	wf, src, err := d.Store.GetWorkflow(r.Context(), r.PathValue("slug"))
	if errors.Is(err, store.ErrNotFound) {
		NotFound(w, "workflow not found")
		return
	}
	if err != nil {
		serverError(w, r, err)
		return
	}
	WriteJSON(w, http.StatusOK, WorkflowDetail{Workflow: wf, Source: src})
}

func (d *Deps) handleCreateWorkflow(w http.ResponseWriter, r *http.Request) {
	var req createWorkflowRequest
	if !DecodeJSON(w, r, &req) {
		return
	}
	wf := model.Workflow{
		Slug: req.Slug, Title: req.Title, Description: req.Description, Targets: req.Targets,
		Risk: req.Risk, Tags: req.Tags, Steps: req.Steps, Author: req.Author,
	}
	sanitizeWorkflow(&wf)
	errs, err := d.workflowErrors(r, wf)
	if err != nil {
		serverError(w, r, err)
		return
	}
	if !slugRe.MatchString(wf.Slug) {
		errs = append(errs, FieldError{"slug", "E_SLUG", "slug must match ^[a-z0-9][a-z0-9-]{0,62}$"})
	}
	if len(errs) > 0 {
		ValidationFailed(w, errs...)
		return
	}
	created, err := d.Store.CreateWorkflow(r.Context(), wf)
	if errors.Is(err, store.ErrDuplicate) {
		Conflict(w, "workflow slug already exists")
		return
	}
	if err != nil {
		serverError(w, r, err)
		return
	}
	WriteJSON(w, http.StatusCreated, WorkflowDetail{Workflow: created, Source: "local"})
}

func (d *Deps) handlePatchWorkflow(w http.ResponseWriter, r *http.Request) {
	wf, src, err := d.Store.GetWorkflow(r.Context(), r.PathValue("slug"))
	if errors.Is(err, store.ErrNotFound) {
		NotFound(w, "workflow not found")
		return
	}
	if err != nil {
		serverError(w, r, err)
		return
	}
	var req patchWorkflowRequest
	if !DecodeJSON(w, r, &req) {
		return
	}
	if req.Title != nil {
		wf.Title = *req.Title
	}
	if req.Description != nil {
		wf.Description = *req.Description
	}
	if req.Targets != nil {
		wf.Targets = *req.Targets
	}
	if req.Risk != nil {
		wf.Risk = *req.Risk
	}
	if req.Tags != nil {
		wf.Tags = *req.Tags
	}
	if req.Steps != nil {
		wf.Steps = *req.Steps
	}
	if req.Author != nil {
		wf.Author = *req.Author
	}
	sanitizeWorkflow(&wf)
	errs, err := d.workflowErrors(r, wf)
	if err != nil {
		serverError(w, r, err)
		return
	}
	if len(errs) > 0 {
		ValidationFailed(w, errs...)
		return
	}
	if err := d.Store.UpdateWorkflow(r.Context(), wf); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			NotFound(w, "workflow not found")
			return
		}
		serverError(w, r, err)
		return
	}
	if src == "core" {
		src = "override" // UpdateWorkflow flips core rows
	}
	WriteJSON(w, http.StatusOK, WorkflowDetail{Workflow: wf, Source: src})
}

func (d *Deps) handleDeleteWorkflow(w http.ResponseWriter, r *http.Request) {
	err := d.Store.DeleteWorkflow(r.Context(), r.PathValue("slug"))
	if errors.Is(err, store.ErrNotFound) {
		NotFound(w, "workflow not found")
		return
	}
	if err != nil {
		serverError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
