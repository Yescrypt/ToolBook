// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

package server

import (
	"encoding/json"
	"net/http"

	"github.com/Yescrypt/ToolBook/internal/api"
)

func (s *Server) routes() {
	s.mux.HandleFunc("GET /api/v1/health", s.handleHealth)
	s.mux.HandleFunc("GET /api/v1/session", s.handleSession)

	if s.cfg.Store != nil {
		deps := &api.Deps{Store: s.cfg.Store, DataDir: s.cfg.DataDir, Sync: s.cfg.Sync, Update: s.cfg.Update, Security: s.cfg.Security, IconClient: s.cfg.IconClient, OnUpdated: s.cfg.OnUpdated}
		api.RegisterToolRoutes(s.mux, deps)
		api.RegisterCommandRoutes(s.mux, deps)
		api.RegisterSearchRoutes(s.mux, deps)
		api.RegisterFavoriteRoutes(s.mux, deps)
		api.RegisterNoteRoutes(s.mux, deps)
		api.RegisterBookRoutes(s.mux, deps)
		api.RegisterTargetRoutes(s.mux, deps)
		api.RegisterIconRoutes(s.mux, deps)
		api.RegisterSettingsRoutes(s.mux, deps)
		api.RegisterWorkflowRoutes(s.mux, deps)
		api.RegisterBackupRoutes(s.mux, deps)
		api.RegisterImportRoutes(s.mux, deps)
		api.RegisterSyncRoutes(s.mux, deps)
		api.RegisterUpdateRoutes(s.mux, deps)
		api.RegisterSecurityRoutes(s.mux, deps)
		api.RegisterCatalogueRoutes(s.mux, deps)
	}

	s.mountStatic()
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status":  "ok",
		"version": s.cfg.Version,
	})
}

func (s *Server) handleSession(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"csrf":                s.csrfToken,
		"first_run":           false,
		"disclaimer_accepted": false,
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
