// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package api

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/Yescrypt/ToolBook/internal/update"
)

const updateSettingKey = "update.check"

// RegisterUpdateRoutes wires the new-version check (nil Update disables it).
func RegisterUpdateRoutes(mux *http.ServeMux, deps *Deps) {
	if deps.Update == nil {
		return
	}
	mux.HandleFunc("GET /api/v1/update", deps.handleUpdateStatus)
	mux.HandleFunc("PUT /api/v1/settings/update", deps.handlePutUpdateSetting)
	mux.HandleFunc("POST /api/v1/update/apply", deps.handleUpdateApply)
}

type updateDTO struct {
	update.Info
	Enabled bool `json:"enabled"`
}

// UpdateCheckEnabled reports the user's choice (on unless switched off).
func UpdateCheckEnabled(r *http.Request, d *Deps) bool {
	v, ok, err := d.Store.GetSetting(r.Context(), updateSettingKey)
	return err != nil || !ok || v != "0"
}

func (d *Deps) handleUpdateStatus(w http.ResponseWriter, r *http.Request) {
	enabled := UpdateCheckEnabled(r, d)
	force := r.URL.Query().Get("force") == "1" // the "check now" button works even when auto-check is off
	if !enabled && !force {
		WriteJSON(w, http.StatusOK, updateDTO{Info: update.Info{Current: d.Update.Current, Method: "off"}, Enabled: false})
		return
	}
	WriteJSON(w, http.StatusOK, updateDTO{Info: d.Update.Check(r.Context(), force), Enabled: enabled})
}

func (d *Deps) handlePutUpdateSetting(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Enabled *bool `json:"enabled"`
	}
	if !DecodeJSON(w, r, &req) || req.Enabled == nil {
		if req.Enabled == nil {
			BadRequest(w, "enabled is required")
		}
		return
	}
	v := "1"
	if !*req.Enabled {
		v = "0"
	}
	if err := d.Store.SetSetting(r.Context(), updateSettingKey, v); err != nil {
		slog.ErrorContext(r.Context(), "update setting store error", "err", err)
		InternalError(w, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (d *Deps) handleUpdateApply(w http.ResponseWriter, r *http.Request) {
	if err := d.Update.Apply(r.Context()); err != nil {
		slog.WarnContext(r.Context(), "update failed", "err", err)
		WriteProblem(w, http.StatusUnprocessableEntity, "update failed", err.Error())
		return
	}
	WriteJSON(w, http.StatusOK, map[string]bool{"restart_required": true})
	if d.OnUpdated != nil {
		go func() {
			time.Sleep(time.Second) // let the response reach the browser first
			d.OnUpdated()
		}()
	}
}
