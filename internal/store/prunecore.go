// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package store

import (
	"context"
	"fmt"
)

// CoreKeep lists what the shipped core data still contains.
type CoreKeep struct {
	Tools      map[string]bool // tool slugs
	Commands   map[string]bool // command ids
	Categories map[string]bool // "tool/category"
	Workflows  map[string]bool // workflow slugs
}

// PruneCore removes core rows that a newer release no longer ships (SPEC §6.8:
// core is upserted, so a command dropped upstream would otherwise linger).
// Rows the user created or edited (source local/override) are never touched:
// a core tool that still holds such commands is kept and becomes local.
func (s *Store) PruneCore(ctx context.Context, keep CoreKeep) (removed int, err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("store: begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var stale []string
	rows, err := tx.QueryContext(ctx, `SELECT id FROM commands WHERE source='core'`)
	if err != nil {
		return 0, fmt.Errorf("store: list core commands: %w", err)
	}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			_ = rows.Close()
			return 0, err
		}
		if !keep.Commands[id] {
			stale = append(stale, id)
		}
	}
	if err := rows.Close(); err != nil {
		return 0, err
	}
	for _, id := range stale {
		for _, q := range []string{
			`DELETE FROM favorites WHERE command_id=?`,
			`DELETE FROM history WHERE command_id=?`,
			`DELETE FROM commands WHERE id=?`,
		} {
			if _, err := tx.ExecContext(ctx, q, id); err != nil {
				return 0, fmt.Errorf("store: prune command %s: %w", id, err)
			}
		}
		removed++
	}

	// categories the release dropped, once empty
	crows, err := tx.QueryContext(ctx, `SELECT tool_slug, slug FROM categories c
 WHERE NOT EXISTS (SELECT 1 FROM commands m WHERE m.tool_slug=c.tool_slug AND m.category=c.slug)`)
	if err != nil {
		return 0, fmt.Errorf("store: list empty categories: %w", err)
	}
	var emptyCats [][2]string
	for crows.Next() {
		var t, c string
		if err := crows.Scan(&t, &c); err != nil {
			_ = crows.Close()
			return 0, err
		}
		if keep.Tools[t] && !keep.Categories[t+"/"+c] {
			emptyCats = append(emptyCats, [2]string{t, c})
		}
	}
	if err := crows.Close(); err != nil {
		return 0, err
	}
	for _, tc := range emptyCats {
		if _, err := tx.ExecContext(ctx, `DELETE FROM categories WHERE tool_slug=? AND slug=?`, tc[0], tc[1]); err != nil {
			return 0, fmt.Errorf("store: prune category: %w", err)
		}
	}

	// core tools no longer shipped: drop when empty, otherwise hand to the user
	trows, err := tx.QueryContext(ctx, `SELECT slug FROM tools WHERE source='core'`)
	if err != nil {
		return 0, fmt.Errorf("store: list core tools: %w", err)
	}
	var gone []string
	for trows.Next() {
		var slug string
		if err := trows.Scan(&slug); err != nil {
			_ = trows.Close()
			return 0, err
		}
		if !keep.Tools[slug] {
			gone = append(gone, slug)
		}
	}
	if err := trows.Close(); err != nil {
		return 0, err
	}
	for _, slug := range gone {
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM commands WHERE tool_slug=?`, slug).Scan(&n); err != nil {
			return 0, err
		}
		q := `DELETE FROM tools WHERE slug=?` // cascades to its categories
		if n > 0 {
			q = `UPDATE tools SET source='local' WHERE slug=?`
		}
		if _, err := tx.ExecContext(ctx, q, slug); err != nil {
			return 0, fmt.Errorf("store: prune tool %s: %w", slug, err)
		}
		if n == 0 {
			removed++
		}
	}

	wrows, err := tx.QueryContext(ctx, `SELECT slug FROM workflows WHERE source='core'`)
	if err != nil {
		return 0, fmt.Errorf("store: list core workflows: %w", err)
	}
	var wf []string
	for wrows.Next() {
		var slug string
		if err := wrows.Scan(&slug); err != nil {
			_ = wrows.Close()
			return 0, err
		}
		if !keep.Workflows[slug] {
			wf = append(wf, slug)
		}
	}
	if err := wrows.Close(); err != nil {
		return 0, err
	}
	for _, slug := range wf {
		if _, err := tx.ExecContext(ctx, `DELETE FROM workflows WHERE slug=?`, slug); err != nil {
			return 0, fmt.Errorf("store: prune workflow %s: %w", slug, err)
		}
		removed++
	}
	return removed, tx.Commit()
}
