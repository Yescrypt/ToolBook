// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

// Package api implements the /api/v1 HTTP handlers (SPEC §8).
package api

import (
	"encoding/json"
	"net/http"
)

// Problem is an RFC 9457 application/problem+json error body (SPEC §8.3).
type Problem struct {
	Type   string       `json:"type"`
	Title  string       `json:"title"`
	Status int          `json:"status"`
	Detail string       `json:"detail,omitempty"`
	Errors []FieldError `json:"errors,omitempty"`
}

// FieldError is one validation failure inside a Problem.
type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// WriteProblem writes status and an application/problem+json body. title
// should be short and stable (e.g. "Not Found"); detail is a human-readable
// sentence specific to this request.
func WriteProblem(w http.ResponseWriter, status int, title, detail string, errors ...FieldError) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(Problem{
		Type:   "about:blank",
		Title:  title,
		Status: status,
		Detail: detail,
		Errors: errors,
	})
}

// NotFound writes a 404 problem.
func NotFound(w http.ResponseWriter, detail string) {
	WriteProblem(w, http.StatusNotFound, "Not Found", detail)
}

// Conflict writes a 409 problem.
func Conflict(w http.ResponseWriter, detail string) {
	WriteProblem(w, http.StatusConflict, "Conflict", detail)
}

// ValidationFailed writes a 422 problem carrying per-field errors.
func ValidationFailed(w http.ResponseWriter, errs ...FieldError) {
	WriteProblem(w, http.StatusUnprocessableEntity, "Validation Failed", "one or more fields are invalid", errs...)
}

// BadRequest writes a 400 problem (malformed JSON, bad query params, …).
func BadRequest(w http.ResponseWriter, detail string) {
	WriteProblem(w, http.StatusBadRequest, "Bad Request", detail)
}

// InternalError writes a 500 problem. detail should never include internal
// error text — log the real error server-side and pass a generic detail.
func InternalError(w http.ResponseWriter, detail string) {
	WriteProblem(w, http.StatusInternalServerError, "Internal Server Error", detail)
}

// BadGateway writes a 502 problem for a failed call to GitHub. detail is the
// user-facing reason (GitHub's message or ours) — never a token or a path.
func BadGateway(w http.ResponseWriter, detail string) {
	WriteProblem(w, http.StatusBadGateway, "Bad Gateway", detail)
}
