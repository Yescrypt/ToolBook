// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

package backup

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/Yescrypt/ToolBook/internal/exporter"
	"github.com/Yescrypt/ToolBook/internal/model"
	"github.com/Yescrypt/ToolBook/internal/store"
	"github.com/Yescrypt/ToolBook/internal/version"
)

// Export builds a backup zip (SPEC §14) in memory. When includeLocalOnly
// is true it also includes local/{favorites,history,targets,settings}.json
// — local-only data normally never leaves the local tables; backup is the
// one deliberate, opt-in exception the frontend must warn about.
func Export(ctx context.Context, s *store.Store, dataDir string, includeLocalOnly bool) ([]byte, error) {
	var buf bytes.Buffer
	if err := ExportTo(ctx, &buf, s, dataDir, includeLocalOnly); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// ExportTo writes the portable catalogue and optional local records as ZIP.
func ExportTo(ctx context.Context, destination io.Writer, s *store.Store, dataDir string, includeLocalOnly bool) error {
	zw := zip.NewWriter(destination)
	put := func(name string, data []byte) error {
		w, err := zw.Create(name)
		if err != nil {
			return fmt.Errorf("backup: create %s: %w", name, err)
		}
		if _, err := w.Write(data); err != nil {
			return fmt.Errorf("backup: write %s: %w", name, err)
		}
		return nil
	}
	putJSON := func(name string, v any, canonical bool) error {
		var b []byte
		var err error
		if canonical {
			b, err = exporter.Marshal(v)
		} else {
			b, err = json.MarshalIndent(v, "", "  ")
		}
		if err != nil {
			return fmt.Errorf("backup: encode %s: %w", name, err)
		}
		return put(name, b)
	}

	if err := putJSON("manifest.json", Manifest{
		AppVersion: version.Version, SchemaVersion: 1,
		Created: time.Now().UTC().Format(time.RFC3339), IncludesLocalOnly: includeLocalOnly,
	}, false); err != nil {
		return err
	}
	tools, err := s.ToolFiles(ctx)
	if err != nil {
		return fmt.Errorf("backup: %w", err)
	}
	for _, t := range tools {
		if err := putJSON("data/tools/"+t.Tool.Slug+".json", t, true); err != nil {
			return err
		}
	}
	wfs, err := s.WorkflowFiles(ctx)
	if err != nil {
		return fmt.Errorf("backup: %w", err)
	}
	for _, w := range wfs {
		if err := putJSON("data/workflows/"+w.Slug+".json", w, true); err != nil {
			return err
		}
	}
	// ToolFiles downgrades upload icons, so read the live icon type here.
	live, _, err := s.ListTools(ctx, "", "", 1<<30, 0)
	if err != nil {
		return fmt.Errorf("backup: %w", err)
	}
	for _, t := range live {
		if t.Icon == nil || t.Icon.Type != model.IconUpload {
			continue
		}
		name := t.Slug + "." + t.Icon.Value
		raw, err := os.ReadFile(filepath.Join(dataDir, "uploads", "icons", name))
		if err != nil {
			slog.WarnContext(ctx, "backup: icon file unreadable, skipped", "slug", t.Slug)
			continue
		}
		if err := put("icons/"+name, raw); err != nil {
			return err
		}
	}
	if includeLocalOnly {
		favs, err := s.AllFavoritesRaw(ctx)
		if err != nil {
			return fmt.Errorf("backup: %w", err)
		}
		hist, err := s.AllHistoryRaw(ctx)
		if err != nil {
			return fmt.Errorf("backup: %w", err)
		}
		targets, err := s.ListTargets(ctx)
		if err != nil {
			return fmt.Errorf("backup: %w", err)
		}
		settings, err := s.AllSettings(ctx)
		if err != nil {
			return fmt.Errorf("backup: %w", err)
		}
		notes, err := s.AllNotesRaw(ctx)
		if err != nil {
			return fmt.Errorf("backup: %w", err)
		}
		for name, v := range map[string]any{
			"favorites": favs, "history": hist, "targets": targets, "settings": settings, "notes": notes,
		} {
			if err := putJSON("local/"+name+".json", v, false); err != nil {
				return err
			}
		}
	}
	if err := zw.Close(); err != nil {
		return fmt.Errorf("backup: close zip: %w", err)
	}
	return nil
}
