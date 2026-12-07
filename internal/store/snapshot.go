// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package store

import (
	"context"
	"fmt"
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
