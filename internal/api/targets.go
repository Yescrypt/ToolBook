// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

package api

import (
	"crypto/rand"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/Yescrypt/ToolBook/internal/app"
	"github.com/Yescrypt/ToolBook/internal/model"
	"github.com/Yescrypt/ToolBook/internal/placeholder"
	"github.com/Yescrypt/ToolBook/internal/store"
)

// maxDomainsUpload is the domains.txt limit (SPEC §8.3).
const maxDomainsUpload = 5 << 20

// RegisterTargetRoutes registers target endpoints (SPEC §7, §8.4). Targets are
// local-only: values are never logged.
func RegisterTargetRoutes(mux *http.ServeMux, deps *Deps) {
	mux.HandleFunc("GET /api/v1/targets", deps.handleListTargets)
	mux.HandleFunc("POST /api/v1/targets", deps.handleAddTarget)
	mux.HandleFunc("PUT /api/v1/targets/{id}/activate", deps.handleActivateTarget)
	mux.HandleFunc("DELETE /api/v1/targets/{id}", deps.handleDeleteTarget)
	mux.HandleFunc("POST /api/v1/targets/file", deps.handleUploadTargetFile)
}

func targetFail(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, store.ErrNotFound) {
		NotFound(w, "target not found")
		return
	}
	slog.ErrorContext(r.Context(), "targets store error", "err", err)
	InternalError(w, "internal error")
}

func (d *Deps) handleListTargets(w http.ResponseWriter, r *http.Request) {
	items, err := d.Store.ListTargets(r.Context())
	if err != nil {
		targetFail(w, r, err)
		return
	}
	for i := range items {
		d.resolveTargetFile(&items[i])
	}
	if items == nil {
		items = []store.TargetRow{}
	}
	WriteJSON(w, http.StatusOK, items)
}

func (d *Deps) resolveTargetFile(row *store.TargetRow) {
	if row.Kind == model.TargetFile {
		row.Value = app.TargetFilePath(d.DataDir, row.Value)
	}
}

type addTargetRequest struct {
	Kind  model.TargetKind `json:"kind"`
	Value string           `json:"value"`
	Label string           `json:"label"`
}

func (d *Deps) handleAddTarget(w http.ResponseWriter, r *http.Request) {
	var in addTargetRequest
	if !DecodeJSON(w, r, &in) {
		return
	}
	if !model.ValidTargetKind(in.Kind) {
		BadRequest(w, "invalid target kind")
		return
	}
	if in.Kind == model.TargetFile {
		WriteProblem(w, http.StatusUnprocessableEntity, "Validation failed", "use POST /targets/file for file targets")
		return
	}
	value := strings.TrimSpace(in.Value)
	if in.Kind == model.TargetDomain || in.Kind == model.TargetSubdomain {
		value = strings.ToLower(value)
	}
	if err := placeholder.Validate(in.Kind, value); err != nil {
		ValidationFailed(w, FieldError{Field: "value", Code: "invalid", Message: err.Error()})
		return
	}
	row, err := d.Store.AddTarget(r.Context(), in.Kind, value, strings.TrimSpace(in.Label))
	if err != nil {
		targetFail(w, r, err)
		return
	}
	WriteJSON(w, http.StatusCreated, row)
}

func (d *Deps) handleActivateTarget(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		BadRequest(w, "invalid target id")
		return
	}
	row, err := d.Store.ActivateTarget(r.Context(), id)
	if err != nil {
		targetFail(w, r, err)
		return
	}
	d.resolveTargetFile(&row)
	WriteJSON(w, http.StatusOK, row)
}

func (d *Deps) handleDeleteTarget(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		BadRequest(w, "invalid target id")
		return
	}
	if err := d.Store.DeleteTarget(r.Context(), id); err != nil {
		targetFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (d *Deps) handleUploadTargetFile(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxDomainsUpload)
	if err := r.ParseMultipartForm(maxDomainsUpload); err != nil {
		BadRequest(w, "invalid multipart upload")
		return
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		BadRequest(w, "missing file field")
		return
	}
	defer func() { _ = file.Close() }()
	accepted, rejected, err := placeholder.ParseDomainsFile(file)
	if err != nil {
		BadRequest(w, err.Error())
		return
	}
	if len(accepted) == 0 {
		ValidationFailed(w, FieldError{Field: "file", Code: "empty", Message: "no valid ip/domain/subdomain lines found"})
		return
	}
	id := ulid.MustNew(ulid.Timestamp(time.Now()), ulid.Monotonic(rand.Reader, 0)).String()
	reference := "targets/" + id + ".txt"
	path := app.TargetFilePath(d.DataDir, reference)
	if err := os.WriteFile(path, []byte(strings.Join(accepted, "\n")), 0o600); err != nil {
		slog.ErrorContext(r.Context(), "write target file", "err", err)
		InternalError(w, "internal error")
		return
	}
	row, err := d.Store.AddTarget(r.Context(), model.TargetFile, reference, "domains.txt")
	if err != nil {
		_ = os.Remove(path)
		targetFail(w, r, err)
		return
	}
	d.resolveTargetFile(&row)
	WriteJSON(w, http.StatusCreated, map[string]any{"accepted": len(accepted), "rejected": rejected, "target": row})
}
