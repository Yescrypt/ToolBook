// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/Yescrypt/ToolBook/internal/model"
)

// HistoryCap is the maximum number of history rows kept (SPEC §8.4).
const HistoryCap = 5000

// perPage mirrors api.PerPage (fixed page size, CLAUDE.md).
const perPage = 100

// LinkedCommand is a command plus the tool it belongs to.
type LinkedCommand struct {
	model.Command
	ToolSlug string `json:"tool_slug"`
	ToolName string `json:"tool_name"`
}

// FavoriteRow is one favorited command. Favorites are local-only (never exported).
type FavoriteRow struct {
	LinkedCommand
	Added string `json:"added"`
}

// HistoryRow is one copy event. History is local-only (never exported).
type HistoryRow struct {
	LinkedCommand
	HistoryID int64  `json:"history_id"`
	CopiedAt  string `json:"copied_at"`
}

const linkedCols = `c.id,c.category,c.title_uz,c.title_en,c.command,c.expl_uz,c.expl_en,c.targets,c.tag_mask,c.risk,c.os,c.author,c.created,c.updated,t.slug,t.name`

// scanLinked scans linkedCols followed by `extra` destinations.
func scanLinked(rows *sql.Rows, extra ...any) (LinkedCommand, error) {
	var c LinkedCommand
	var tu, te, eu, ee, osT, au sql.NullString
	var targets string
	var tagMask, risk int
	dst := append([]any{&c.ID, &c.Category, &tu, &te, &c.Command.Command, &eu, &ee, &targets, &tagMask, &risk, &osT, &au, &c.Created, &c.Updated, &c.ToolSlug, &c.ToolName}, extra...)
	if err := rows.Scan(dst...); err != nil {
		return c, fmt.Errorf("store: scan command: %w", err)
	}
	c.Title = model.LangText{UZ: str(tu), EN: str(te)}
	c.Risk, c.Author = riskFromInt(risk), str(au)
	if eu.Valid {
		c.Explanation.UZ = &model.ExplanationBody{}
	}
	if ee.Valid {
		c.Explanation.EN = &model.ExplanationBody{}
	}
	for _, d := range []struct {
		s string
		v any
	}{{targets, &c.Targets}, {eu.String, c.Explanation.UZ}, {ee.String, c.Explanation.EN}, {osT.String, &c.OS}} {
		if d.s == "" {
			continue
		}
		if err := decode(d.s, d.v); err != nil {
			return c, fmt.Errorf("store: decode command %s: %w", c.ID, err)
		}
	}
	if len(c.Targets) == 0 {
		c.Targets = nil
	}
	for _, g := range []model.Tag{model.TagReal, model.TagBeginner, model.TagNoisy, model.TagStealth} {
		if tagMask&tagBits[g] != 0 {
			c.Tags = append(c.Tags, g)
		}
	}
	return c, nil
}

func (s *Store) commandExists(ctx context.Context, id string) error {
	var one int
	err := s.db.QueryRowContext(ctx,
		`SELECT 1 FROM commands JOIN tools ON tools.slug=commands.tool_slug
WHERE commands.id=? AND commands.deleted=0 AND tools.deleted=0`, id).Scan(&one)
	if err == sql.ErrNoRows {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("store: check command: %w", err)
	}
	return nil
}

// ListFavorites returns one page of favorites, newest first. Favorites whose
// command was since deleted are hidden, not removed (P2 scope: cleanup is a later phase).
func (s *Store) ListFavorites(ctx context.Context, page int) ([]FavoriteRow, int, error) {
	const from = ` FROM favorites f JOIN commands c ON c.id=f.command_id AND c.deleted=0 JOIN tools t ON t.slug=c.tool_slug AND t.deleted=0`
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*)`+from).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("store: count favorites: %w", err)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT `+linkedCols+`,f.added`+from+` ORDER BY f.added DESC, f.command_id LIMIT ? OFFSET ?`, perPage, (page-1)*perPage)
	if err != nil {
		return nil, 0, fmt.Errorf("store: list favorites: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []FavoriteRow{}
	for rows.Next() {
		var r FavoriteRow
		if r.LinkedCommand, err = scanLinked(rows, &r.Added); err != nil {
			return nil, 0, err
		}
		out = append(out, r)
	}
	return out, total, rows.Err()
}

// AddFavorite is idempotent and returns the originally stored timestamp.
func (s *Store) AddFavorite(ctx context.Context, commandID string) (string, error) {
	if err := s.commandExists(ctx, commandID); err != nil {
		return "", err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := s.db.ExecContext(ctx, `INSERT INTO favorites (command_id, added) VALUES (?,?) ON CONFLICT(command_id) DO NOTHING`, commandID, now); err != nil {
		return "", fmt.Errorf("store: add favorite: %w", err)
	}
	var added string
	if err := s.db.QueryRowContext(ctx, `SELECT added FROM favorites WHERE command_id=?`, commandID).Scan(&added); err != nil {
		return "", fmt.Errorf("store: read favorite: %w", err)
	}
	return added, nil
}

// RemoveFavorite returns ErrNotFound when the command is not a favorite.
func (s *Store) RemoveFavorite(ctx context.Context, commandID string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM favorites WHERE command_id=?`, commandID)
	if err != nil {
		return fmt.Errorf("store: remove favorite: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// ListHistory returns one page of history, newest first (deleted commands hidden).
func (s *Store) ListHistory(ctx context.Context, page int) ([]HistoryRow, int, error) {
	const from = ` FROM history h JOIN commands c ON c.id=h.command_id AND c.deleted=0 JOIN tools t ON t.slug=c.tool_slug AND t.deleted=0`
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*)`+from).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("store: count history: %w", err)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT `+linkedCols+`,h.id,h.copied_at`+from+` ORDER BY h.copied_at DESC, h.id DESC LIMIT ? OFFSET ?`, perPage, (page-1)*perPage)
	if err != nil {
		return nil, 0, fmt.Errorf("store: list history: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []HistoryRow{}
	for rows.Next() {
		var r HistoryRow
		if r.LinkedCommand, err = scanLinked(rows, &r.HistoryID, &r.CopiedAt); err != nil {
			return nil, 0, err
		}
		out = append(out, r)
	}
	return out, total, rows.Err()
}

// AddHistory records one copy and trims history to HistoryCap rows.
func (s *Store) AddHistory(ctx context.Context, commandID string) (int64, string, error) {
	return s.addHistory(ctx, commandID, HistoryCap)
}

func (s *Store) addHistory(ctx context.Context, commandID string, limit int) (int64, string, error) {
	if err := s.commandExists(ctx, commandID); err != nil {
		return 0, "", err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, "", fmt.Errorf("store: begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := tx.ExecContext(ctx, `INSERT INTO history (command_id, copied_at) VALUES (?,?)`, commandID, now)
	if err != nil {
		return 0, "", fmt.Errorf("store: add history: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, "", fmt.Errorf("store: history id: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM history WHERE id IN (SELECT id FROM history ORDER BY copied_at DESC, id DESC LIMIT -1 OFFSET ?)`, limit); err != nil {
		return 0, "", fmt.Errorf("store: trim history: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return 0, "", fmt.Errorf("store: commit: %w", err)
	}
	return id, now, nil
}

// ClearHistory deletes every history row.
func (s *Store) ClearHistory(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM history`); err != nil {
		return fmt.Errorf("store: clear history: %w", err)
	}
	return nil
}
