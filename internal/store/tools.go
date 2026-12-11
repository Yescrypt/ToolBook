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

	"github.com/Yescrypt/ToolBook/internal/model"
)

// SectionSummary is one section with its live tool count.
type SectionSummary struct {
	Slug      string `json:"slug"`
	UZ        string `json:"uz"`
	EN        string `json:"en"`
	Order     int    `json:"order"`
	ToolCount int    `json:"tool_count"`
}

// ToolListItem is a tool plus its non-deleted command count.
type ToolListItem struct {
	model.Tool
	CommandCount int    `json:"command_count"`
	Source       string `json:"source"`
}

// CategoryDetail is a category plus its non-deleted command count.
type CategoryDetail struct {
	model.Category
	CommandCount int `json:"command_count"`
}

func now() string { return time.Now().UTC().Format(time.RFC3339) }

// ListSections returns every fixed section with its tool count.
func (s *Store) ListSections(ctx context.Context) ([]SectionSummary, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT section, COUNT(*) FROM tools WHERE deleted=0 GROUP BY section`)
	if err != nil {
		return nil, fmt.Errorf("store: count sections: %w", err)
	}
	defer func() { _ = rows.Close() }()
	counts := map[string]int{}
	for rows.Next() {
		var sec string
		var n int
		if err := rows.Scan(&sec, &n); err != nil {
			return nil, fmt.Errorf("store: scan sections: %w", err)
		}
		counts[sec] = n
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: sections: %w", err)
	}
	out := make([]SectionSummary, 0, len(model.Sections))
	for _, sec := range model.Sections {
		out = append(out, SectionSummary{sec.Slug, sec.UZ, sec.EN, sec.Order, counts[sec.Slug]})
	}
	return out, nil
}

const toolCols = `slug,name,section,extra_sections,desc_uz,desc_en,homepage,repo,icon_type,icon_value,os,install,tags`

type scanner interface{ Scan(dest ...any) error }

// scanTool reads toolCols (plus any extra trailing dests) into a model.Tool.
func scanTool(r scanner, extra ...any) (model.Tool, error) {
	var t model.Tool
	var extraS, du, de, hp, repo, it, iv, osS, inst, tags sql.NullString
	dest := append([]any{&t.Slug, &t.Name, &t.Section, &extraS, &du, &de, &hp, &repo, &it, &iv, &osS, &inst, &tags}, extra...)
	if err := r.Scan(dest...); err != nil {
		return t, err
	}
	t.Description = model.LangText{UZ: str(du), EN: str(de)}
	t.Homepage, t.Repo = str(hp), str(repo)
	t.Icon = &model.Icon{Type: model.IconType(str(it)), Value: str(iv)}
	for _, d := range []struct {
		text string
		v    any
	}{{extraS.String, &t.ExtraSections}, {osS.String, &t.OS}, {inst.String, &t.Install}, {tags.String, &t.Tags}} {
		if err := decode(d.text, d.v); err != nil {
			return t, fmt.Errorf("decode tool %s: %w", t.Slug, err)
		}
	}
	t.OS = orEmpty(t.OS)
	return t, nil
}

// ListTools returns one page of live tools, optionally filtered by section and
// text in the name or either description. Name matches come first.
func (s *Store) ListTools(ctx context.Context, section, q string, limit, offset int) ([]ToolListItem, int, error) {
	q = strings.TrimSpace(q)
	where := `deleted=0 AND (?='' OR section=?) AND (?='' OR
 instr(lower(name), lower(?))>0 OR instr(lower(desc_uz), lower(?))>0 OR instr(lower(desc_en), lower(?))>0)`
	args := []any{section, section, q, q, q, q}
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM tools WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("store: count tools: %w", err)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT `+toolCols+`,
 (SELECT COUNT(*) FROM commands c WHERE c.tool_slug=tools.slug AND c.deleted=0), source
 FROM tools WHERE `+where+`
 ORDER BY CASE WHEN ?='' OR lower(name)=lower(?) THEN 0
  WHEN instr(lower(name), lower(?))>0 THEN 1 ELSE 2 END, slug
 LIMIT ? OFFSET ?`, append(args, q, q, q, limit, offset)...)
	if err != nil {
		return nil, 0, fmt.Errorf("store: list tools: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []ToolListItem
	for rows.Next() {
		var n int
		var src string
		t, err := scanTool(rows, &n, &src)
		if err != nil {
			return nil, 0, fmt.Errorf("store: scan tool: %w", err)
		}
		out = append(out, ToolListItem{t, n, src})
	}
	return out, total, rows.Err()
}

// GetTool returns a non-deleted tool or ErrNotFound.
func (s *Store) GetTool(ctx context.Context, slug string) (model.Tool, error) {
	t, err := scanTool(s.db.QueryRowContext(ctx, `SELECT `+toolCols+` FROM tools WHERE slug=? AND deleted=0`, slug))
	if errors.Is(err, sql.ErrNoRows) {
		return t, ErrNotFound
	}
	if err != nil {
		return t, fmt.Errorf("store: get tool: %w", err)
	}
	return t, nil
}

// ToolSource returns a non-deleted tool's source (core/local/override) or ErrNotFound.
func (s *Store) ToolSource(ctx context.Context, slug string) (string, error) {
	var src string
	err := s.db.QueryRowContext(ctx, `SELECT source FROM tools WHERE slug=? AND deleted=0`, slug).Scan(&src)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("store: tool source: %w", err)
	}
	return src, nil
}

// ToolExists reports whether a tool row exists in any state (incl. tombstones).
func (s *Store) ToolExists(ctx context.Context, slug string) (bool, error) {
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM tools WHERE slug=?`, slug).Scan(&n); err != nil {
		return false, fmt.Errorf("store: tool exists: %w", err)
	}
	return n > 0, nil
}

func toolJSON(t model.Tool) (extra, osS, tags, install string, err error) {
	for _, p := range []struct {
		dst *string
		v   any
	}{{&extra, orEmpty(t.ExtraSections)}, {&osS, orEmpty(t.OS)}, {&tags, orEmpty(t.Tags)}, {&install, orEmpty(t.Install)}} {
		if *p.dst, err = jsonText(p.v); err != nil {
			return
		}
	}
	return
}

// CreateTool inserts a new source='local' tool and returns it with its icon set.
func (s *Store) CreateTool(ctx context.Context, t model.Tool) (model.Tool, error) {
	extra, osS, tags, install, err := toolJSON(t)
	if err != nil {
		return t, fmt.Errorf("store: encode tool: %w", err)
	}
	ts := now()
	_, err = s.db.ExecContext(ctx, `
INSERT INTO tools (slug,name,section,extra_sections,desc_uz,desc_en,homepage,repo,icon_type,os,install,tags,source,dirty,created,updated)
VALUES (?,?,?,?,?,?,?,?,'letter',?,?,?,'local',1,?,?)`,
		t.Slug, t.Name, t.Section, extra, nullable(t.Description.UZ), nullable(t.Description.EN),
		nullable(t.Homepage), nullable(t.Repo), osS, install, tags, ts, ts)
	if isUnique(err) {
		return t, ErrDuplicate
	}
	if err != nil {
		return t, fmt.Errorf("store: create tool: %w", err)
	}
	t.Icon = &model.Icon{Type: model.IconLetter}
	t.OS = orEmpty(t.OS)
	t.Install = orEmpty(t.Install)
	return t, nil
}

// UpdateTool writes the editable fields of t (name, extra sections,
// description, homepage, repo, os, tags). Core rows become overrides.
func (s *Store) UpdateTool(ctx context.Context, t model.Tool) error {
	extra, osS, tags, install, err := toolJSON(t)
	if err != nil {
		return fmt.Errorf("store: encode tool: %w", err)
	}
	res, err := s.db.ExecContext(ctx, `
UPDATE tools SET name=?, extra_sections=?, desc_uz=?, desc_en=?, homepage=?, repo=?, os=?, install=?, tags=?,
 updated=?, dirty=1, source=CASE WHEN source='core' THEN 'override' ELSE source END
WHERE slug=? AND deleted=0`,
		t.Name, extra, nullable(t.Description.UZ), nullable(t.Description.EN),
		nullable(t.Homepage), nullable(t.Repo), osS, install, tags, now(), t.Slug)
	return affected(res, err, "update tool")
}

// SetToolIcon updates a tool's icon (SPEC §10.6); a core row becomes an
// override, exactly like UpdateTool.
func (s *Store) SetToolIcon(ctx context.Context, slug string, icon model.Icon) error {
	res, err := s.db.ExecContext(ctx, `
UPDATE tools SET icon_type=?, icon_value=?, updated=?, dirty=1,
 source=CASE WHEN source='core' THEN 'override' ELSE source END
WHERE slug=? AND deleted=0`, string(icon.Type), nullable(icon.Value), now(), slug)
	return affected(res, err, "set tool icon")
}

func affected(res sql.Result, err error, what string) error {
	if err != nil {
		return fmt.Errorf("store: %s: %w", what, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteTool hard-deletes local tools and tombstones core/override ones.
func (s *Store) DeleteTool(ctx context.Context, slug string) error {
	var source string
	err := s.db.QueryRowContext(ctx, `SELECT source FROM tools WHERE slug=? AND deleted=0`, slug).Scan(&source)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("store: delete tool: %w", err)
	}
	if source == "local" {
		_, err = s.db.ExecContext(ctx, `DELETE FROM tools WHERE slug=?`, slug)
	} else {
		_, err = s.db.ExecContext(ctx, `UPDATE tools SET deleted=1, dirty=1, updated=? WHERE slug=?`, now(), slug)
	}
	if err != nil {
		return fmt.Errorf("store: delete tool: %w", err)
	}
	return nil
}

// markDirty flags the tool for sync and, per SPEC §6.8, flips a core row to
// override — a category add/edit/delete on a core tool must survive the
// next core-data import, exactly like a direct tool/command edit does.
func (s *Store) markDirty(ctx context.Context, slug string) error {
	if _, err := s.db.ExecContext(ctx,
		`UPDATE tools SET dirty=1, source=CASE WHEN source='core' THEN 'override' ELSE source END WHERE slug=?`,
		slug); err != nil {
		return fmt.Errorf("store: mark dirty: %w", err)
	}
	return nil
}

// ListCategories returns a tool's categories (ord,slug) with command counts.
func (s *Store) ListCategories(ctx context.Context, toolSlug string) ([]CategoryDetail, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT slug,name_uz,name_en,ord,
 (SELECT COUNT(*) FROM commands c WHERE c.tool_slug=categories.tool_slug AND c.category=categories.slug AND c.deleted=0)
 FROM categories WHERE tool_slug=? ORDER BY ord,slug`, toolSlug)
	if err != nil {
		return nil, fmt.Errorf("store: list categories: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []CategoryDetail{}
	for rows.Next() {
		var c CategoryDetail
		var u, e sql.NullString
		if err := rows.Scan(&c.Slug, &u, &e, &c.Order, &c.CommandCount); err != nil {
			return nil, fmt.Errorf("store: scan category: %w", err)
		}
		c.Name = model.LangText{UZ: str(u), EN: str(e)}
		out = append(out, c)
	}
	return out, rows.Err()
}

// CreateCategory inserts a category and marks the tool dirty.
func (s *Store) CreateCategory(ctx context.Context, toolSlug string, c model.Category) error {
	if _, err := s.db.ExecContext(ctx, `INSERT INTO categories (tool_slug,slug,name_uz,name_en,ord) VALUES (?,?,?,?,?)`,
		toolSlug, c.Slug, nullable(c.Name.UZ), nullable(c.Name.EN), c.Order); err != nil {
		return fmt.Errorf("store: create category: %w", err)
	}
	return s.markDirty(ctx, toolSlug)
}

// UpdateCategory writes order and name of c and marks the tool dirty.
func (s *Store) UpdateCategory(ctx context.Context, toolSlug string, c model.Category) error {
	res, err := s.db.ExecContext(ctx, `UPDATE categories SET name_uz=?, name_en=?, ord=? WHERE tool_slug=? AND slug=?`,
		nullable(c.Name.UZ), nullable(c.Name.EN), c.Order, toolSlug, c.Slug)
	if err := affected(res, err, "update category"); err != nil {
		return err
	}
	return s.markDirty(ctx, toolSlug)
}

// CategoryHasCommands reports whether any command — including tombstoned
// ones — still references the category. Tombstoned rows keep their FK to
// categories(tool_slug,slug), so deleting the category while one exists
// would fail the FK constraint; counting them here turns that into a
// clean 409 instead of a 500.
func (s *Store) CategoryHasCommands(ctx context.Context, toolSlug, cat string) (bool, error) {
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM commands WHERE tool_slug=? AND category=?`,
		toolSlug, cat).Scan(&n); err != nil {
		return false, fmt.Errorf("store: category commands: %w", err)
	}
	return n > 0, nil
}

// DeleteCategory removes a category row and marks the tool dirty.
func (s *Store) DeleteCategory(ctx context.Context, toolSlug, cat string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM categories WHERE tool_slug=? AND slug=?`, toolSlug, cat)
	if err := affected(res, err, "delete category"); err != nil {
		return err
	}
	return s.markDirty(ctx, toolSlug)
}
