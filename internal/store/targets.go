// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/Yescrypt/ToolBook/internal/model"
)

// TargetRow is one saved target. Targets are local-only (never exported).
type TargetRow struct {
	ID      int64            `json:"id"`
	Kind    model.TargetKind `json:"kind"`
	Value   string           `json:"value"`
	Label   string           `json:"label,omitempty"`
	Active  bool             `json:"active"`
	Created string           `json:"created"`
}

const targetCols = `id, kind, value, COALESCE(label,''), active, created`

type rowQuerier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func getTarget(ctx context.Context, q rowQuerier, id int64) (TargetRow, error) {
	var t TargetRow
	var kind string
	var active int
	err := q.QueryRowContext(ctx, `SELECT `+targetCols+` FROM targets WHERE id=?`, id).
		Scan(&t.ID, &kind, &t.Value, &t.Label, &active, &t.Created)
	if errors.Is(err, sql.ErrNoRows) {
		return t, ErrNotFound
	}
	if err != nil {
		return t, fmt.Errorf("store: get target: %w", err)
	}
	t.Kind, t.Active = model.TargetKind(kind), active != 0
	return t, nil
}

// ListTargets returns all targets, newest first.
func (s *Store) ListTargets(ctx context.Context) ([]TargetRow, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+targetCols+` FROM targets ORDER BY created DESC, id DESC`)
	if err != nil {
		return nil, fmt.Errorf("store: list targets: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []TargetRow{}
	for rows.Next() {
		var t TargetRow
		var kind string
		var active int
		if err := rows.Scan(&t.ID, &kind, &t.Value, &t.Label, &active, &t.Created); err != nil {
			return nil, fmt.Errorf("store: list targets: %w", err)
		}
		t.Kind, t.Active = model.TargetKind(kind), active != 0
		out = append(out, t)
	}
	return out, rows.Err()
}

// AddTarget inserts an inactive target.
func (s *Store) AddTarget(ctx context.Context, kind model.TargetKind, value, label string) (TargetRow, error) {
	res, err := s.db.ExecContext(ctx, `INSERT INTO targets (kind,value,label,active,created) VALUES (?,?,?,0,?)`,
		string(kind), value, nullable(label), time.Now().UTC().Format(time.RFC3339))
	if err != nil {
		return TargetRow{}, fmt.Errorf("store: add target: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return TargetRow{}, fmt.Errorf("store: add target: %w", err)
	}
	return getTarget(ctx, s.db, id)
}

// ActivateTarget makes id the only active target (ErrNotFound if missing).
func (s *Store) ActivateTarget(ctx context.Context, id int64) (TargetRow, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return TargetRow{}, fmt.Errorf("store: activate target: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := getTarget(ctx, tx, id); err != nil {
		return TargetRow{}, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE targets SET active=0`); err != nil {
		return TargetRow{}, fmt.Errorf("store: activate target: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE targets SET active=1 WHERE id=?`, id); err != nil {
		return TargetRow{}, fmt.Errorf("store: activate target: %w", err)
	}
	t, err := getTarget(ctx, tx, id)
	if err != nil {
		return TargetRow{}, err
	}
	if err := tx.Commit(); err != nil {
		return TargetRow{}, fmt.Errorf("store: activate target: %w", err)
	}
	return t, nil
}

// DeleteTarget removes a target (ErrNotFound if missing).
func (s *Store) DeleteTarget(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM targets WHERE id=?`, id)
	if err != nil {
		return fmt.Errorf("store: delete target: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// SetTargetFileReference rewrites a file target when preparing a portable
// snapshot. Its identity, label and active state are preserved.
func (s *Store) SetTargetFileReference(ctx context.Context, id int64, reference string) error {
	_, err := s.db.ExecContext(ctx, "UPDATE targets SET value=? WHERE id=? AND kind=?", reference, id, model.TargetFile)
	return err
}
