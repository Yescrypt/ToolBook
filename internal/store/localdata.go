// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package store

import (
	"context"
	"fmt"
)

// RawFavorite is a favorites row with no join — the shape backup export/
// import actually needs (SPEC §14): local-only data is restored as-is,
// never requiring the referenced command to already exist.
type RawFavorite struct {
	CommandID string `json:"command_id"`
	Added     string `json:"added"`
}

// RawHistory is a history row with no join — see RawFavorite.
type RawHistory struct {
	CommandID string `json:"command_id"`
	CopiedAt  string `json:"copied_at"`
}

// AllFavoritesRaw returns every favorite, unjoined (for backup export).
func (s *Store) AllFavoritesRaw(ctx context.Context) ([]RawFavorite, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT command_id, added FROM favorites ORDER BY added`)
	if err != nil {
		return nil, fmt.Errorf("store: list favorites raw: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []RawFavorite{}
	for rows.Next() {
		var f RawFavorite
		if err := rows.Scan(&f.CommandID, &f.Added); err != nil {
			return nil, fmt.Errorf("store: list favorites raw: %w", err)
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

// AllHistoryRaw returns every history row, unjoined (for backup export).
func (s *Store) AllHistoryRaw(ctx context.Context) ([]RawHistory, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT command_id, copied_at FROM history ORDER BY copied_at`)
	if err != nil {
		return nil, fmt.Errorf("store: list history raw: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []RawHistory{}
	for rows.Next() {
		var h RawHistory
		if err := rows.Scan(&h.CommandID, &h.CopiedAt); err != nil {
			return nil, fmt.Errorf("store: list history raw: %w", err)
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

// AllSettings returns every settings row as a plain map (for backup export).
func (s *Store) AllSettings(ctx context.Context) (map[string]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT key, value FROM settings`)
	if err != nil {
		return nil, fmt.Errorf("store: list settings: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := map[string]string{}
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, fmt.Errorf("store: list settings: %w", err)
		}
		out[k] = v
	}
	return out, rows.Err()
}

// ReplaceFavorites atomically replaces every favorite (backup restore).
func (s *Store) ReplaceFavorites(ctx context.Context, rows []RawFavorite) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: replace favorites: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `DELETE FROM favorites`); err != nil {
		return fmt.Errorf("store: replace favorites: %w", err)
	}
	for _, f := range rows {
		if _, err := tx.ExecContext(ctx, `INSERT INTO favorites (command_id, added) VALUES (?,?)`, f.CommandID, f.Added); err != nil {
			return fmt.Errorf("store: replace favorites: %w", err)
		}
	}
	return tx.Commit()
}

// ReplaceHistory atomically replaces every history row (backup restore).
func (s *Store) ReplaceHistory(ctx context.Context, rows []RawHistory) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: replace history: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `DELETE FROM history`); err != nil {
		return fmt.Errorf("store: replace history: %w", err)
	}
	for _, h := range rows {
		if _, err := tx.ExecContext(ctx, `INSERT INTO history (command_id, copied_at) VALUES (?,?)`, h.CommandID, h.CopiedAt); err != nil {
			return fmt.Errorf("store: replace history: %w", err)
		}
	}
	return tx.Commit()
}

// ReplaceTargets atomically replaces every target (backup restore).
func (s *Store) ReplaceTargets(ctx context.Context, rows []TargetRow) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: replace targets: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `DELETE FROM targets`); err != nil {
		return fmt.Errorf("store: replace targets: %w", err)
	}
	for _, t := range rows {
		active := 0
		if t.Active {
			active = 1
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO targets (id,kind,value,label,active,created) VALUES (?,?,?,?,?,?)`,
			t.ID, string(t.Kind), t.Value, nullable(t.Label), active, t.Created); err != nil {
			return fmt.Errorf("store: replace targets: %w", err)
		}
	}
	return tx.Commit()
}

// ReplaceSettings atomically replaces every settings row (backup restore).
func (s *Store) ReplaceSettings(ctx context.Context, kv map[string]string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: replace settings: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `DELETE FROM settings`); err != nil {
		return fmt.Errorf("store: replace settings: %w", err)
	}
	for k, v := range kv {
		if _, err := tx.ExecContext(ctx, `INSERT INTO settings (key, value) VALUES (?,?)`, k, v); err != nil {
			return fmt.Errorf("store: replace settings: %w", err)
		}
	}
	return tx.Commit()
}
