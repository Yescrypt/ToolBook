// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// tagSep separates concatenated tags in a GROUP_CONCAT result. A control
// character that can never appear in typed tag text, unlike a comma.
const tagSep = "\x1e"

// NoteRow is one saved note: a free-form personal knowledge base entry
// (snippet, finding, idea) kept for later retrieval, optionally tagged.
// Saved locally. Public sharing exports only the selected title and body.
type NoteRow struct {
	ID      int64    `json:"id"`
	Title   string   `json:"title"`
	Body    string   `json:"body"`
	Tags    []string `json:"tags"`
	Created string   `json:"created"`
	Updated string   `json:"updated"`
}

const noteCols = `n.id, n.title, n.body, n.created, n.updated, GROUP_CONCAT(nt.tag, '` + tagSep + `')`
const noteFrom = `FROM notes n LEFT JOIN note_tags nt ON nt.note_id = n.id`

func scanNote(row interface{ Scan(...any) error }) (NoteRow, error) {
	var n NoteRow
	var tags sql.NullString
	if err := row.Scan(&n.ID, &n.Title, &n.Body, &n.Created, &n.Updated, &tags); err != nil {
		return NoteRow{}, err
	}
	n.Tags = splitTags(tags)
	return n, nil
}

func splitTags(tags sql.NullString) []string {
	if !tags.Valid || tags.String == "" {
		return []string{}
	}
	return strings.Split(tags.String, tagSep)
}

// escapeLike escapes SQLite LIKE wildcards so a user's search text is
// matched literally rather than as a pattern.
func escapeLike(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(s)
}

// ListNotes returns one page of notes, newest-updated first. tag and q, when
// non-empty, filter to notes carrying that exact tag / matching that text in
// the title or body.
func (s *Store) ListNotes(ctx context.Context, page int, tag, q string) ([]NoteRow, int, error) {
	where := "WHERE 1=1"
	var args []any
	if tag != "" {
		where += " AND n.id IN (SELECT note_id FROM note_tags WHERE tag=?)"
		args = append(args, tag)
	}
	if q != "" {
		where += ` AND (n.title LIKE ? ESCAPE '\' OR n.body LIKE ? ESCAPE '\')`
		like := "%" + escapeLike(q) + "%"
		args = append(args, like, like)
	}

	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM notes n `+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("store: count notes: %w", err)
	}

	pageArgs := append(append([]any{}, args...), perPage, (page-1)*perPage)
	rows, err := s.db.QueryContext(ctx, `SELECT `+noteCols+` `+noteFrom+` `+where+`
GROUP BY n.id ORDER BY n.updated DESC, n.id DESC LIMIT ? OFFSET ?`, pageArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("store: list notes: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []NoteRow{}
	for rows.Next() {
		n, err := scanNote(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("store: list notes: %w", err)
		}
		out = append(out, n)
	}
	return out, total, rows.Err()
}

// ListNoteTags returns every distinct tag in use, for the tag picker's
// autocomplete (SPEC: new tags are typed inline and reused afterwards).
func (s *Store) ListNoteTags(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT DISTINCT tag FROM note_tags ORDER BY tag`)
	if err != nil {
		return nil, fmt.Errorf("store: list note tags: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []string{}
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return nil, fmt.Errorf("store: list note tags: %w", err)
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// GetNote returns ErrNotFound if id doesn't exist.
func (s *Store) GetNote(ctx context.Context, id int64) (NoteRow, error) {
	n, err := scanNote(s.db.QueryRowContext(ctx, `SELECT `+noteCols+` `+noteFrom+` WHERE n.id=? GROUP BY n.id`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return NoteRow{}, ErrNotFound
	}
	if err != nil {
		return NoteRow{}, fmt.Errorf("store: get note: %w", err)
	}
	return n, nil
}

// CreateNote inserts a note with its tags (new tags are created on the fly).
func (s *Store) CreateNote(ctx context.Context, title, body string, tags []string) (NoteRow, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return NoteRow{}, fmt.Errorf("store: create note: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := tx.ExecContext(ctx, `INSERT INTO notes (title,body,created,updated) VALUES (?,?,?,?)`, title, body, now, now)
	if err != nil {
		return NoteRow{}, fmt.Errorf("store: create note: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return NoteRow{}, fmt.Errorf("store: create note: %w", err)
	}
	if err := setNoteTagsTx(ctx, tx, id, tags); err != nil {
		return NoteRow{}, err
	}
	if err := tx.Commit(); err != nil {
		return NoteRow{}, fmt.Errorf("store: create note: %w", err)
	}
	return s.GetNote(ctx, id)
}

// UpdateNote replaces a note's title, body and tags. ErrNotFound if id doesn't exist.
func (s *Store) UpdateNote(ctx context.Context, id int64, title, body string, tags []string) (NoteRow, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return NoteRow{}, fmt.Errorf("store: update note: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := tx.ExecContext(ctx, `UPDATE notes SET title=?, body=?, updated=? WHERE id=?`, title, body, now, id)
	if err != nil {
		return NoteRow{}, fmt.Errorf("store: update note: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return NoteRow{}, ErrNotFound
	}
	if err := setNoteTagsTx(ctx, tx, id, tags); err != nil {
		return NoteRow{}, err
	}
	if err := tx.Commit(); err != nil {
		return NoteRow{}, fmt.Errorf("store: update note: %w", err)
	}
	return s.GetNote(ctx, id)
}

// DeleteNote also drops its tag rows (ON DELETE CASCADE). ErrNotFound if id doesn't exist.
func (s *Store) DeleteNote(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM notes WHERE id=?`, id)
	if err != nil {
		return fmt.Errorf("store: delete note: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func setNoteTagsTx(ctx context.Context, tx *sql.Tx, noteID int64, tags []string) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM note_tags WHERE note_id=?`, noteID); err != nil {
		return fmt.Errorf("store: set note tags: %w", err)
	}
	seen := map[string]bool{}
	for _, t := range tags {
		t = strings.TrimSpace(t)
		if t == "" || seen[t] {
			continue
		}
		seen[t] = true
		if _, err := tx.ExecContext(ctx, `INSERT INTO note_tags (note_id, tag) VALUES (?,?)`, noteID, t); err != nil {
			return fmt.Errorf("store: set note tags: %w", err)
		}
	}
	return nil
}

// AllNotesRaw returns every note (for backup export — local-only, see SPEC §14).
func (s *Store) AllNotesRaw(ctx context.Context) ([]NoteRow, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+noteCols+` `+noteFrom+` GROUP BY n.id ORDER BY n.id`)
	if err != nil {
		return nil, fmt.Errorf("store: list notes raw: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []NoteRow{}
	for rows.Next() {
		n, err := scanNote(rows)
		if err != nil {
			return nil, fmt.Errorf("store: list notes raw: %w", err)
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// ReplaceNotes atomically replaces every note and its tags (backup restore).
func (s *Store) ReplaceNotes(ctx context.Context, rows []NoteRow) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: replace notes: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `DELETE FROM notes`); err != nil {
		return fmt.Errorf("store: replace notes: %w", err)
	}
	for _, n := range rows {
		if _, err := tx.ExecContext(ctx, `INSERT INTO notes (id,title,body,created,updated) VALUES (?,?,?,?,?)`,
			n.ID, n.Title, n.Body, n.Created, n.Updated); err != nil {
			return fmt.Errorf("store: replace notes: %w", err)
		}
		if err := setNoteTagsTx(ctx, tx, n.ID, n.Tags); err != nil {
			return err
		}
	}
	return tx.Commit()
}
