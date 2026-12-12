// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

// Package backup implements SPEC §14's backup zip: Import here restores
// one (this file is security-critical — zip-slip and decompression-bomb
// protection live here, nowhere else); Export (internal/backup/export.go)
// and the Markdown cheat-sheet generator (internal/backup/cheatsheet.go)
// build the zip a backup downloads in the first place.
package backup

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/Yescrypt/ToolBook/internal/importer"
	"github.com/Yescrypt/ToolBook/internal/model"
	"github.com/Yescrypt/ToolBook/internal/sanitize"
	"github.com/Yescrypt/ToolBook/internal/store"
	"github.com/Yescrypt/ToolBook/internal/validate"
)

// Hard caps on an untrusted backup zip (SPEC §14 MUST): the whole point is
// to bound memory/disk use before a single byte of any entry is written
// anywhere, independent of whatever the zip's own headers claim.
const (
	maxTotalUncompressed = 1 << 30 // 1 GB
	maxEntryCount        = 100_000
)

// Manifest is manifest.json's shape (SPEC §14) — informational only; it's
// never trusted to gate what gets imported, only recorded in the Report.
type Manifest struct {
	AppVersion        string `json:"app_version"`
	SchemaVersion     int    `json:"schema_version"`
	Created           string `json:"created"`
	IncludesLocalOnly bool   `json:"includes_local_only"`
}

// FileError is one file that failed validation during an import.
type FileError struct {
	File    string `json:"file"`
	Message string `json:"message"`
}

// Report summarizes what an import did (or, under dry-run, would do).
type Report struct {
	Manifest          *Manifest   `json:"manifest,omitempty"`
	ToolsAdded        int         `json:"tools_added"`
	ToolsUpdated      int         `json:"tools_updated"`
	WorkflowsAdded    int         `json:"workflows_added"`
	WorkflowsUpdated  int         `json:"workflows_updated"`
	IconsRestored     int         `json:"icons_restored"`
	LocalOnlyRestored bool        `json:"local_only_restored"`
	Errors            []FileError `json:"errors"`
	DryRun            bool        `json:"dry_run"`
}

// allowedTopDirs is the zip-slip allow-list: every entry must resolve
// (after path.Clean) under exactly one of these, or be manifest.json
// itself. Nothing else is ever opened or written, regardless of what a
// crafted zip's own paths claim.
var allowedTopDirs = []string{"data/tools/", "data/workflows/", "icons/", "local/"}

// entryTargetDir reports which allowed top-level directory name contains
// the cleaned entry path, or "" if it's not under any of them.
func entryTargetDir(cleaned string) string {
	for _, dir := range allowedTopDirs {
		if strings.HasPrefix(cleaned, dir) {
			return dir
		}
	}
	return ""
}

// safeEntryPath validates a zip entry's name against path traversal
// (zip-slip) and returns it cleaned, or an error. name must not be
// absolute, must not contain ".." after cleaning, and must land under one
// of allowedTopDirs or be exactly "manifest.json".
func safeEntryPath(name string) (string, error) {
	if name == "" || strings.Contains(name, "\x00") {
		return "", fmt.Errorf("empty or invalid entry name")
	}
	// zip entries use forward slashes regardless of host OS (APPNOTE.TXT);
	// path.Clean (not filepath.Clean) matches that.
	cleaned := path.Clean(strings.ReplaceAll(name, "\\", "/"))
	if path.IsAbs(cleaned) || cleaned == ".." || strings.HasPrefix(cleaned, "../") || strings.Contains(cleaned, "/../") {
		return "", fmt.Errorf("path traversal in entry %q", name)
	}
	if cleaned == "manifest.json" {
		return cleaned, nil
	}
	if entryTargetDir(cleaned) == "" {
		return "", fmt.Errorf("entry %q outside the allowed data/tools, data/workflows, icons, local directories", name)
	}
	return cleaned, nil
}

// joinUnderDataDir joins a zip-slip-validated relative path under base and
// re-checks the result stays inside base — defense in depth on top of
// safeEntryPath, in case base itself is ever a symlink.
func joinUnderDataDir(base, rel string) (string, error) {
	full := filepath.Join(base, filepath.FromSlash(rel))
	baseAbs, err := filepath.Abs(base)
	if err != nil {
		return "", err
	}
	fullAbs, err := filepath.Abs(full)
	if err != nil {
		return "", err
	}
	if fullAbs != baseAbs && !strings.HasPrefix(fullAbs, baseAbs+string(filepath.Separator)) {
		return "", fmt.Errorf("resolved path %q escapes %q", fullAbs, baseAbs)
	}
	return full, nil
}

var iconExtMIME = map[string]bool{"png": true, "webp": true, "svg": true}

// Import validates and (unless dryRun) applies a backup zip (SPEC §14).
// It never trusts the zip's own declared sizes: total uncompressed bytes
// and entry count are capped before any entry is read in full, every
// entry's path is validated against zip-slip before it's ever joined with
// a filesystem path, and entries whose mode bit marks them as a symlink
// are rejected outright (zip can carry a symlink via its Unix mode bits —
// archive/zip surfaces this through the entry's FileInfo.Mode()).
func Import(ctx context.Context, s *store.Store, dataDir string, zipData []byte, dryRun bool) (Report, error) {
	return ImportFrom(ctx, s, dataDir, bytes.NewReader(zipData), int64(len(zipData)), dryRun)
}

// ImportFrom reads a ZIP without retaining the archive itself in memory.
func ImportFrom(ctx context.Context, s *store.Store, dataDir string, source io.ReaderAt, size int64, dryRun bool) (Report, error) {
	report := Report{DryRun: dryRun, Errors: []FileError{}}

	zr, err := zip.NewReader(source, size)
	if err != nil {
		return report, fmt.Errorf("backup: not a valid zip: %w", err)
	}
	if len(zr.File) > maxEntryCount {
		return report, fmt.Errorf("backup: zip has %d entries, over the %d limit", len(zr.File), maxEntryCount)
	}

	type entry struct {
		path string
		f    *zip.File
	}
	var entries []entry
	var totalUncompressed uint64
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		if f.Mode()&os.ModeSymlink != 0 {
			return report, fmt.Errorf("backup: entry %q is a symlink, rejected", f.Name)
		}
		totalUncompressed += f.UncompressedSize64
		if totalUncompressed > maxTotalUncompressed {
			return report, fmt.Errorf("backup: zip's uncompressed content exceeds %d bytes", maxTotalUncompressed)
		}
		cleaned, err := safeEntryPath(f.Name)
		if err != nil {
			return report, fmt.Errorf("backup: %w", err)
		}
		entries = append(entries, entry{path: cleaned, f: f})
	}

	readEntry := func(f *zip.File) ([]byte, error) {
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		defer func() { _ = rc.Close() }()
		// Belt-and-suspenders against a mismatched/forged uncompressed-size
		// header: the running total above already bounds the declared
		// sizes, this bounds what we actually read regardless.
		return io.ReadAll(io.LimitReader(rc, maxTotalUncompressed+1))
	}

	opts, err := validate.DefaultOptions()
	if err != nil {
		return report, fmt.Errorf("backup: %w", err)
	}
	opts.KnownCommands = map[string]model.Risk{}

	// manifest.json first (informational).
	for _, e := range entries {
		if e.path == "manifest.json" {
			raw, err := readEntry(e.f)
			if err != nil {
				return report, fmt.Errorf("backup: read manifest.json: %w", err)
			}
			var m Manifest
			if err := json.Unmarshal(raw, &m); err == nil {
				report.Manifest = &m
			}
		}
	}

	// data/tools/*.json first — populates opts.KnownCommands for the
	// workflow reference check below, exactly like `toolbook validate`
	// validates a tool-file set before its workflows (internal/validate.Dir).
	var toolFiles []model.ToolFile
	for _, e := range entries {
		if entryTargetDir(e.path) != "data/tools/" {
			continue
		}
		raw, err := readEntry(e.f)
		if err != nil {
			report.Errors = append(report.Errors, FileError{e.path, err.Error()})
			continue
		}
		name := path.Base(e.path)
		file, findings := validate.ValidateToolFile(name, raw, opts)
		if errMsg := firstError(findings); errMsg != "" {
			report.Errors = append(report.Errors, FileError{e.path, errMsg})
			continue
		}
		clean := importer.SanitizeTool(*file)
		toolFiles = append(toolFiles, clean)
		for _, cmd := range clean.Commands {
			opts.KnownCommands[cmd.ID] = cmd.Risk
		}
	}

	var workflowFiles []model.Workflow
	for _, e := range entries {
		if entryTargetDir(e.path) != "data/workflows/" {
			continue
		}
		raw, err := readEntry(e.f)
		if err != nil {
			report.Errors = append(report.Errors, FileError{e.path, err.Error()})
			continue
		}
		name := path.Base(e.path)
		file, findings := validate.ValidateWorkflowFile(name, raw, opts)
		if errMsg := firstError(findings); errMsg != "" {
			report.Errors = append(report.Errors, FileError{e.path, errMsg})
			continue
		}
		workflowFiles = append(workflowFiles, importer.SanitizeWorkflow(file.Workflow))
	}

	// Icons: collected now, applied after tools exist (applying an icon to
	// a tool that isn't in the store yet would just silently no-op).
	type iconEntry struct {
		slug, ext string
		data      []byte
	}
	var icons []iconEntry
	for _, e := range entries {
		if entryTargetDir(e.path) != "icons/" {
			continue
		}
		base := path.Base(e.path)
		ext := strings.TrimPrefix(path.Ext(base), ".")
		slug := strings.TrimSuffix(base, "."+ext)
		if !iconMIMEValid(ext) {
			report.Errors = append(report.Errors, FileError{e.path, "unsupported icon extension"})
			continue
		}
		data, err := readEntry(e.f)
		if err != nil {
			report.Errors = append(report.Errors, FileError{e.path, err.Error()})
			continue
		}
		if ext == "svg" {
			clean, err := sanitize.SVG(data)
			if err != nil {
				report.Errors = append(report.Errors, FileError{e.path, err.Error()})
				continue
			}
			data = clean
		}
		icons = append(icons, iconEntry{slug: slug, ext: ext, data: data})
	}

	// local/*.json — only ever restored if the caller isn't dry-running;
	// the dry-run report still says whether they're present (via Manifest).
	var localFavorites []store.RawFavorite
	var localHistory []store.RawHistory
	var localTargets []store.TargetRow
	var localSettings map[string]string
	var localNotes []store.NoteRow
	haveLocal := false
	for _, e := range entries {
		if entryTargetDir(e.path) != "local/" {
			continue
		}
		raw, err := readEntry(e.f)
		if err != nil {
			report.Errors = append(report.Errors, FileError{e.path, err.Error()})
			continue
		}
		var decodeErr error
		switch path.Base(e.path) {
		case "favorites.json":
			decodeErr = json.Unmarshal(raw, &localFavorites)
		case "history.json":
			decodeErr = json.Unmarshal(raw, &localHistory)
		case "targets.json":
			decodeErr = json.Unmarshal(raw, &localTargets)
		case "settings.json":
			decodeErr = json.Unmarshal(raw, &localSettings)
		case "notes.json":
			decodeErr = json.Unmarshal(raw, &localNotes)
		default:
			continue
		}
		if decodeErr != nil {
			report.Errors = append(report.Errors, FileError{e.path, decodeErr.Error()})
			continue
		}
		haveLocal = true
	}
	report.LocalOnlyRestored = haveLocal

	if dryRun {
		for _, f := range toolFiles {
			if exists, _ := s.ActiveToolExists(ctx, f.Tool.Slug); exists {
				report.ToolsUpdated++
			} else {
				report.ToolsAdded++
			}
		}
		for _, w := range workflowFiles {
			if exists, _ := s.WorkflowExists(ctx, w.Slug); exists {
				report.WorkflowsUpdated++
			} else {
				report.WorkflowsAdded++
			}
		}
		report.IconsRestored = len(icons)
		return report, nil
	}

	for _, f := range toolFiles {
		existed, _ := s.ActiveToolExists(ctx, f.Tool.Slug)
		if err := s.UpsertToolFile(ctx, f); err != nil {
			report.Errors = append(report.Errors, FileError{"data/tools/" + f.Tool.Slug + ".json", err.Error()})
			continue
		}
		if existed {
			report.ToolsUpdated++
		} else {
			report.ToolsAdded++
		}
	}
	for _, w := range workflowFiles {
		existed, _ := s.WorkflowExists(ctx, w.Slug)
		if err := s.UpsertWorkflow(ctx, w); err != nil {
			report.Errors = append(report.Errors, FileError{"data/workflows/" + w.Slug + ".json", err.Error()})
			continue
		}
		if existed {
			report.WorkflowsUpdated++
		} else {
			report.WorkflowsAdded++
		}
	}

	iconsDir := filepath.Join(dataDir, "uploads", "icons")
	for _, ic := range icons {
		dest, err := joinUnderDataDir(iconsDir, ic.slug+"."+ic.ext)
		if err != nil {
			report.Errors = append(report.Errors, FileError{"icons/" + ic.slug + "." + ic.ext, err.Error()})
			continue
		}
		if exists, _ := s.ActiveToolExists(ctx, ic.slug); !exists {
			continue // orphaned icon entry — no matching tool was imported
		}
		if err := os.WriteFile(dest, ic.data, 0o600); err != nil {
			report.Errors = append(report.Errors, FileError{"icons/" + ic.slug + "." + ic.ext, err.Error()})
			continue
		}
		if err := s.SetToolIcon(ctx, ic.slug, model.Icon{Type: model.IconUpload, Value: ic.ext}); err != nil {
			report.Errors = append(report.Errors, FileError{"icons/" + ic.slug + "." + ic.ext, err.Error()})
			continue
		}
		report.IconsRestored++
	}

	if haveLocal {
		if localFavorites != nil {
			if err := s.ReplaceFavorites(ctx, localFavorites); err != nil {
				report.Errors = append(report.Errors, FileError{"local/favorites.json", err.Error()})
			}
		}
		if localHistory != nil {
			if err := s.ReplaceHistory(ctx, localHistory); err != nil {
				report.Errors = append(report.Errors, FileError{"local/history.json", err.Error()})
			}
		}
		if localTargets != nil {
			if err := s.ReplaceTargets(ctx, localTargets); err != nil {
				report.Errors = append(report.Errors, FileError{"local/targets.json", err.Error()})
			}
		}
		if localSettings != nil {
			if err := s.ReplaceSettings(ctx, localSettings); err != nil {
				report.Errors = append(report.Errors, FileError{"local/settings.json", err.Error()})
			}
		}
		if localNotes != nil {
			if err := s.ReplaceNotes(ctx, localNotes); err != nil {
				report.Errors = append(report.Errors, FileError{"local/notes.json", err.Error()})
			}
		}
	}

	return report, nil
}

func iconMIMEValid(ext string) bool { return iconExtMIME[ext] }

// firstError returns the first error-severity finding's message, or "".
func firstError(findings []validate.Finding) string {
	for _, f := range findings {
		if f.Severity == validate.SeverityError {
			return f.String()
		}
	}
	return ""
}
