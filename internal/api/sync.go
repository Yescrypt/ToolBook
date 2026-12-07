// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package api

import (
	"log/slog"
	"net/http"
	"regexp"

	"github.com/Yescrypt/ToolBook/internal/sync"
)

// RegisterSyncRoutes wires Settings → Sync and the manual/status sync
// endpoints (SPEC §8.4, §13).
func RegisterSyncRoutes(mux *http.ServeMux, deps *Deps) {
	mux.HandleFunc("GET /api/v1/settings/sync", deps.handleGetSyncSettings)
	mux.HandleFunc("PUT /api/v1/settings/sync", deps.handlePutSyncSettings)
	mux.HandleFunc("PUT /api/v1/settings/github-token", deps.handlePutGithubToken)
	mux.HandleFunc("DELETE /api/v1/settings/github-token", deps.handleDeleteGithubToken)
	mux.HandleFunc("POST /api/v1/sync/run", deps.handleSyncRun)
	mux.HandleFunc("GET /api/v1/sync/status", deps.handleSyncStatus)
}

type syncSettingsDTO struct {
	Enabled  bool   `json:"enabled"`
	RepoPath string `json:"repo_path"`
	Remote   string `json:"remote"`
	Base     string `json:"base"`
	Branch   string `json:"branch"`
	Upstream string `json:"upstream"`
	Time     string `json:"time"`
	HasToken bool   `json:"has_token"`
}

func (d *Deps) handleGetSyncSettings(w http.ResponseWriter, r *http.Request) {
	s, err := d.Store.GetSyncSettings(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "sync settings store error", "err", err)
		InternalError(w, "internal error")
		return
	}
	WriteJSON(w, http.StatusOK, syncSettingsDTO{
		Enabled: s.Enabled, RepoPath: s.RepoPath, Remote: s.Remote, Base: s.Base,
		Branch: s.Branch, Upstream: s.Upstream, Time: s.Time, HasToken: sync.HasToken(),
	})
}

type patchSyncSettingsRequest struct {
	Enabled  *bool   `json:"enabled"`
	RepoPath *string `json:"repo_path"`
	Remote   *string `json:"remote"`
	Base     *string `json:"base"`
	Branch   *string `json:"branch"`
	Upstream *string `json:"upstream"`
	Time     *string `json:"time"`
}

var syncTimeRe = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)
var ownerRepoRe = regexp.MustCompile(`^[\w.-]+/[\w.-]+$`)

func (d *Deps) handlePutSyncSettings(w http.ResponseWriter, r *http.Request) {
	var req patchSyncSettingsRequest
	if !DecodeJSON(w, r, &req) {
		return
	}
	patch := map[string]string{}
	var errs []FieldError
	if req.Enabled != nil {
		if *req.Enabled {
			patch["enabled"] = "1"
		} else {
			patch["enabled"] = "0"
		}
	}
	if req.RepoPath != nil {
		patch["repo_path"] = *req.RepoPath
	}
	if req.Remote != nil {
		if *req.Remote == "" {
			errs = append(errs, FieldError{Field: "remote", Code: "required", Message: "remote is required"})
		} else {
			patch["remote"] = *req.Remote
		}
	}
	if req.Base != nil {
		if *req.Base == "" {
			errs = append(errs, FieldError{Field: "base", Code: "required", Message: "base is required"})
		} else {
			patch["base"] = *req.Base
		}
	}
	if req.Branch != nil {
		if *req.Branch == "" {
			errs = append(errs, FieldError{Field: "branch", Code: "required", Message: "branch is required"})
		} else {
			patch["branch"] = *req.Branch
		}
	}
	if req.Upstream != nil {
		if !ownerRepoRe.MatchString(*req.Upstream) {
			errs = append(errs, FieldError{Field: "upstream", Code: "invalid", Message: "must look like owner/repo"})
		} else {
			patch["upstream"] = *req.Upstream
		}
	}
	if req.Time != nil {
		if !syncTimeRe.MatchString(*req.Time) {
			errs = append(errs, FieldError{Field: "time", Code: "invalid", Message: "must look like HH:MM"})
		} else {
			patch["time"] = *req.Time
		}
	}
	if len(errs) > 0 {
		ValidationFailed(w, errs...)
		return
	}
	if err := d.Store.SetSyncSettings(r.Context(), patch); err != nil {
		slog.ErrorContext(r.Context(), "sync settings store error", "err", err)
		InternalError(w, "internal error")
		return
	}
	d.handleGetSyncSettings(w, r)
}

type githubTokenRequest struct {
	Token string `json:"token"`
}

func (d *Deps) handlePutGithubToken(w http.ResponseWriter, r *http.Request) {
	var req githubTokenRequest
	if !DecodeJSON(w, r, &req) {
		return
	}
	if req.Token == "" {
		ValidationFailed(w, FieldError{Field: "token", Code: "required", Message: "token is required"})
		return
	}
	if err := sync.SetToken(req.Token); err != nil {
		slog.ErrorContext(r.Context(), "github token store error", "err", err)
		InternalError(w, "could not store the token in the OS keyring")
		return
	}
	WriteJSON(w, http.StatusOK, map[string]bool{"has_token": true})
}

func (d *Deps) handleDeleteGithubToken(w http.ResponseWriter, r *http.Request) {
	if err := sync.ClearToken(); err != nil {
		slog.ErrorContext(r.Context(), "github token clear error", "err", err)
		InternalError(w, "could not clear the token")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (d *Deps) handleSyncRun(w http.ResponseWriter, r *http.Request) {
	if d.Sync == nil {
		InternalError(w, "sync is not configured")
		return
	}
	if !d.Sync.TriggerNow() {
		Conflict(w, "a sync is already running")
		return
	}
	w.WriteHeader(http.StatusAccepted)
}

func (d *Deps) handleSyncStatus(w http.ResponseWriter, r *http.Request) {
	if d.Sync == nil {
		WriteJSON(w, http.StatusOK, sync.Status{})
		return
	}
	status, err := d.Sync.Status(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "sync status error", "err", err)
		InternalError(w, "internal error")
		return
	}
	WriteJSON(w, http.StatusOK, status)
}
