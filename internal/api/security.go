// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

package api

import (
	"net/http"
	"strconv"

	"github.com/Yescrypt/ToolBook/internal/security"
)

// RegisterSecurityRoutes wires Settings → Security (nil Security disables it).
func RegisterSecurityRoutes(mux *http.ServeMux, deps *Deps) {
	if deps.Security == nil {
		return
	}
	writeReport := func(w http.ResponseWriter, r *http.Request, report security.Report) {
		value, _, err := deps.Store.GetSetting(r.Context(), security.AutoCheckKey)
		if err != nil {
			InternalError(w, "could not read security settings")
			return
		}
		WriteJSON(w, http.StatusOK, struct {
			security.Report
			AutoEnabled bool `json:"auto_enabled"`
		}{report, value != "false"})
	}
	mux.HandleFunc("PUT /api/v1/settings/security", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Enabled *bool `json:"enabled"`
		}
		if !DecodeJSON(w, r, &in) {
			return
		}
		if in.Enabled == nil {
			BadRequest(w, "enabled is required")
			return
		}
		if err := deps.Store.SetSetting(r.Context(), security.AutoCheckKey, strconv.FormatBool(*in.Enabled)); err != nil {
			InternalError(w, "could not save security settings")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	// GET never goes online: it returns the component list and the last check.
	mux.HandleFunc("GET /api/v1/security", func(w http.ResponseWriter, r *http.Request) {
		writeReport(w, r, deps.Security.Current())
	})
	// POST runs the check now (OSV.dev + registries); the server also checks daily.
	mux.HandleFunc("POST /api/v1/security/check", func(w http.ResponseWriter, r *http.Request) {
		writeReport(w, r, deps.Security.Check(r.Context(), r.URL.Query().Get("force") == "1"))
	})
}
