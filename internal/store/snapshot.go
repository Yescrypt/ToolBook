// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

package store

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"path/filepath"
	"strings"
)

// Snapshot writes a consistent copy of the whole database to path (which must
// not exist yet) using SQLite's VACUUM INTO — safe while the app is running.
func (s *Store) Snapshot(ctx context.Context, path string) error {
	if _, err := s.db.ExecContext(ctx, `VACUUM INTO ?`, path); err != nil {
		return fmt.Errorf("store: snapshot: %w", err)
	}
	return nil
}

// UserDataCounts returns how many commands and tools the user created or
// edited (source local/override) — the data a lost database would cost.
func (s *Store) UserDataCounts(ctx context.Context) (commands, tools int, err error) {
	if err = s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM commands WHERE source IN ('local','override') AND deleted=0`).Scan(&commands); err != nil {
		return 0, 0, fmt.Errorf("store: count commands: %w", err)
	}
	if err = s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM tools WHERE source IN ('local','override') AND deleted=0`).Scan(&tools); err != nil {
		return 0, 0, fmt.Errorf("store: count tools: %w", err)
	}
	return commands, tools, nil
}

// CheckSnapshot verifies integrity and the ToolBook schema marker before any
// file is installed in place of a live database.
func CheckSnapshot(ctx context.Context, path string) error {
	db, err := openSnapshotSource(path, true)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	var result string
	if err := db.QueryRowContext(ctx, "PRAGMA quick_check").Scan(&result); err != nil {
		return fmt.Errorf("check database integrity: %w", err)
	}
	if result != "ok" {
		return fmt.Errorf("database integrity check failed: %s", result)
	}
	var count int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM schema_migrations WHERE version = 1").Scan(&count); err != nil || count != 1 {
		return fmt.Errorf("missing ToolBook schema marker")
	}
	return nil
}

// SnapshotFile copies an offline database consistently without migrating the
// source or discarding its WAL. The copy can be migrated independently.
func SnapshotFile(ctx context.Context, from, to string) error {
	db, err := openSnapshotSource(from, false)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	s := Store{db: db}
	return s.Snapshot(ctx, to)
}

func openSnapshotSource(path string, immutable bool) (*sql.DB, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	name := filepath.ToSlash(absolute)
	if !strings.HasPrefix(name, "/") {
		name = "/" + name
	}
	uri := url.URL{Scheme: "file", Path: name, RawQuery: "mode=ro"}
	if immutable {
		uri.RawQuery += "&immutable=1"
	}
	return sql.Open("sqlite", uri.String())
}
