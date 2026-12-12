// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

package api

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/Yescrypt/ToolBook/internal/backup"
	"github.com/Yescrypt/ToolBook/internal/store"
)

// maxBackupUpload is SPEC §8.3's cap for backup zips.
const maxBackupUpload = 200 << 20

// RegisterBackupRoutes wires backup and cheat-sheet endpoints (SPEC §8.4, §14).
func RegisterBackupRoutes(mux *http.ServeMux, deps *Deps) {
	mux.HandleFunc("GET /api/v1/export/backup", deps.handleExportBackup)
	mux.HandleFunc("POST /api/v1/import/backup", deps.handleImportBackup)
	mux.HandleFunc("GET /api/v1/backup/status", deps.handleBackupStatus)
	mux.HandleFunc("GET /api/v1/export/cheatsheet", deps.handleExportCheatsheet)
}

func queryBool(r *http.Request, key string) bool {
	v := r.URL.Query().Get(key)
	return v == "true" || v == "1"
}

func (d *Deps) handleExportBackup(w http.ResponseWriter, r *http.Request) {
	file, err := os.CreateTemp("", "toolbook-export-*.zip")
	if err != nil {
		slog.ErrorContext(r.Context(), "could not spool backup", "err", err)
		InternalError(w, "internal error")
		return
	}
	defer func() {
		_ = file.Close()
		_ = os.Remove(file.Name())
	}()
	err = backup.ExportTo(r.Context(), file, d.Store, d.DataDir, queryBool(r, "include_local_only"))
	if err != nil {
		slog.ErrorContext(r.Context(), "backup export failed", "err", err)
		InternalError(w, "internal error")
		return
	}
	if err := d.Store.SetSetting(r.Context(), lastExportKey, time.Now().UTC().Format(time.RFC3339)); err != nil {
		slog.WarnContext(r.Context(), "could not record backup time", "err", err)
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"toolbook-backup-%s.zip\"", time.Now().UTC().Format("2006-01-02")))
	http.ServeContent(w, r, "backup.zip", time.Time{}, file)
}

func (d *Deps) handleImportBackup(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBackupUpload)
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		BadRequest(w, "invalid multipart upload")
		return
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()
	file, header, err := r.FormFile("file")
	if err != nil {
		BadRequest(w, "missing file field")
		return
	}
	defer func() { _ = file.Close() }()
	report, err := backup.ImportFrom(r.Context(), d.Store, d.DataDir, file, header.Size, queryBool(r, "dry_run"))
	if err != nil {
		BadRequest(w, err.Error())
		return
	}
	WriteJSON(w, http.StatusOK, report)
}

func (d *Deps) handleExportCheatsheet(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	tool := q.Get("tool")
	if tool == "" {
		BadRequest(w, "tool is required")
		return
	}
	if f := q.Get("format"); f != "" && f != "md" {
		BadRequest(w, "unsupported format")
		return
	}
	lang := q.Get("lang")
	if lang != "en" {
		lang = "uz"
	}
	data, err := backup.Cheatsheet(r.Context(), d.Store, tool, q.Get("category"), lang)
	if errors.Is(err, store.ErrNotFound) {
		NotFound(w, "tool not found")
		return
	}
	if err != nil {
		slog.ErrorContext(r.Context(), "cheatsheet failed", "err", err)
		InternalError(w, "internal error")
		return
	}
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"toolbook-%s-%s.md\"", tool, lang))
	_, _ = w.Write(data)
}

const (
	lastExportKey  = "backup.last_export"
	backupStaleAge = 30 * 24 * time.Hour
)

type backupStatusDTO struct {
	UserCommands int    `json:"user_commands"`
	UserTools    int    `json:"user_tools"`
	LastExport   string `json:"last_export"`
	Remind       bool   `json:"remind"`
}

// handleBackupStatus tells the UI whether to nudge the user: they own data
// (own/edited commands or tools) but never exported a backup, or not lately.
func (d *Deps) handleBackupStatus(w http.ResponseWriter, r *http.Request) {
	cmds, tools, err := d.Store.UserDataCounts(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "backup status store error", "err", err)
		InternalError(w, "internal error")
		return
	}
	last, _, _ := d.Store.GetSetting(r.Context(), lastExportKey)
	stale := true
	if t, err := time.Parse(time.RFC3339, last); err == nil {
		stale = time.Since(t) > backupStaleAge
	}
	WriteJSON(w, http.StatusOK, backupStatusDTO{
		UserCommands: cmds, UserTools: tools, LastExport: last,
		Remind: (cmds > 0 || tools > 0) && stale,
	})
}
