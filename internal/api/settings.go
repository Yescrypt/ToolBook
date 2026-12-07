// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package api

import (
	"log/slog"
	"net/http"

	"github.com/Yescrypt/ToolBook/internal/placeholder"
)

// placeholderDefaultsDTO is the GET /settings shape.
type placeholderDefaultsDTO struct {
	Port     string `json:"port"`
	Ports    string `json:"ports"`
	Wordlist string `json:"wordlist"`
	Output   string `json:"output"`
	LHost    string `json:"lhost"`
	LPort    string `json:"lport"`
	User     string `json:"user"`
	UserList string `json:"userlist"`
	PassList string `json:"passlist"`
	Threads  string `json:"threads"`
}

// patchSettingsRequest uses pointers so omission differs from "".
type patchSettingsRequest struct {
	Port     *string `json:"port"`
	Ports    *string `json:"ports"`
	Wordlist *string `json:"wordlist"`
	Output   *string `json:"output"`
	LHost    *string `json:"lhost"`
	LPort    *string `json:"lport"`
	User     *string `json:"user"`
	UserList *string `json:"userlist"`
	PassList *string `json:"passlist"`
	Threads  *string `json:"threads"`
}

// RegisterSettingsRoutes registers settings endpoints (placeholder defaults).
func RegisterSettingsRoutes(mux *http.ServeMux, deps *Deps) {
	mux.HandleFunc("GET /api/v1/settings", deps.handleGetSettings)
	mux.HandleFunc("PUT /api/v1/settings", deps.handlePutSettings)
}

func toDTO(d placeholder.Defaults) placeholderDefaultsDTO {
	return placeholderDefaultsDTO{d.Port, d.Ports, d.Wordlist, d.Output, d.LHost, d.LPort, d.User, d.UserList, d.PassList, d.Threads}
}

func (d *Deps) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	cur, err := d.Store.GetPlaceholderDefaults(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "settings store error", "err", err)
		InternalError(w, "internal error")
		return
	}
	WriteJSON(w, http.StatusOK, toDTO(cur))
}

func (d *Deps) handlePutSettings(w http.ResponseWriter, r *http.Request) {
	var req patchSettingsRequest
	if !DecodeJSON(w, r, &req) {
		return
	}
	patch := map[string]string{}
	var errs []FieldError
	for name, v := range map[string]*string{
		"port": req.Port, "ports": req.Ports, "wordlist": req.Wordlist, "output": req.Output,
		"lhost": req.LHost, "lport": req.LPort, "user": req.User, "userlist": req.UserList,
		"passlist": req.PassList, "threads": req.Threads,
	} {
		if v == nil {
			continue
		}
		if err := placeholder.ValidateSetting(*v); err != nil {
			errs = append(errs, FieldError{Field: name, Code: "invalid", Message: err.Error()})
			continue
		}
		patch[name] = *v
	}
	if len(errs) > 0 {
		ValidationFailed(w, errs...)
		return
	}
	if err := d.Store.SetPlaceholderDefaults(r.Context(), patch); err != nil {
		slog.ErrorContext(r.Context(), "settings store error", "err", err)
		InternalError(w, "internal error")
		return
	}
	d.handleGetSettings(w, r)
}
