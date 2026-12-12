// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

package backup

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/Yescrypt/ToolBook/internal/store"
)

const (
	autoKeep     = 5
	autoMinAge   = 20 * time.Hour
	autoPrefix   = "toolbook-"
	autoSuffix   = ".db"
	autoTimeForm = "20060102-150405"
)

// AutoSnapshot keeps the last few copies of the database in
// <dataDir>/backups/, at most one per ~day. It guards against corruption and
// accidental deletes; it cannot survive a wiped disk, so the UI also nudges
// the user to export a backup file elsewhere. Returns the new path, or "".
func AutoSnapshot(ctx context.Context, s *store.Store, dataDir string, now time.Time) (string, error) {
	dir := filepath.Join(dataDir, "backups")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("backup: %w", err)
	}
	names, err := listSnapshots(dir)
	if err != nil {
		return "", err
	}
	if n := len(names); n > 0 {
		if t, ok := snapshotTime(names[n-1]); ok && now.Sub(t) < autoMinAge {
			return "", nil
		}
	}
	path := filepath.Join(dir, autoPrefix+now.Format(autoTimeForm)+autoSuffix)
	if err := s.Snapshot(ctx, path); err != nil {
		_ = os.Remove(path)
		return "", err
	}
	_ = os.Chmod(path, 0o600)
	names = append(names, filepath.Base(path))
	for len(names) > autoKeep {
		_ = os.Remove(filepath.Join(dir, names[0]))
		names = names[1:]
	}
	return path, nil
}

// listSnapshots returns snapshot file names, oldest first.
func listSnapshots(dir string) ([]string, error) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("backup: %w", err)
	}
	var out []string
	for _, e := range ents {
		if _, ok := snapshotTime(e.Name()); ok && !e.IsDir() {
			out = append(out, e.Name())
		}
	}
	sort.Strings(out) // the timestamp in the name sorts chronologically
	return out, nil
}

func snapshotTime(name string) (time.Time, bool) {
	if !strings.HasPrefix(name, autoPrefix) || !strings.HasSuffix(name, autoSuffix) {
		return time.Time{}, false
	}
	t, err := time.ParseInLocation(autoTimeForm, strings.TrimSuffix(strings.TrimPrefix(name, autoPrefix), autoSuffix), time.Local)
	return t, err == nil
}
