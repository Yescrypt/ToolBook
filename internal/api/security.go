// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package api

import "net/http"

// RegisterSecurityRoutes wires Settings → Security (nil Security disables it).
func RegisterSecurityRoutes(mux *http.ServeMux, deps *Deps) {
	if deps.Security == nil {
		return
	}
	// GET never goes online: it returns the component list and the last check.
	mux.HandleFunc("GET /api/v1/security", func(w http.ResponseWriter, _ *http.Request) {
		WriteJSON(w, http.StatusOK, deps.Security.Current())
	})
	// POST runs the check now (OSV.dev + registries); the server also checks daily.
	mux.HandleFunc("POST /api/v1/security/check", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, deps.Security.Check(r.Context(), r.URL.Query().Get("force") == "1"))
	})
}
