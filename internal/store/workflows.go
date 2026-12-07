// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/Yescrypt/ToolBook/internal/model"
)

// WorkflowExists reports whether a non-deleted workflow with slug exists.
func (s *Store) WorkflowExists(ctx context.Context, slug string) (bool, error) {
	var one int
	err := s.db.QueryRowContext(ctx, `SELECT 1 FROM workflows WHERE slug=? AND deleted=0`, slug).Scan(&one)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("store: workflow exists: %w", err)
	}
	return true, nil
}

const workflowCols = `slug,title_uz,title_en,desc_uz,desc_en,targets,risk,tags,steps,author,created,updated,source`

func scanWorkflow(sc interface{ Scan(dest ...any) error }) (model.Workflow, string, error) {
	var w model.Workflow
	var tu, te, du, de, au sql.NullString
	var targets, tags, steps, src string
	var risk int
	if err := sc.Scan(&w.Slug, &tu, &te, &du, &de, &targets, &risk, &tags, &steps, &au, &w.Created, &w.Updated, &src); err != nil {
		return w, "", err
	}
	w.Title = model.LangText{UZ: str(tu), EN: str(te)}
	w.Description = model.LangText{UZ: str(du), EN: str(de)}
	w.Risk, w.Author = riskFromInt(risk), str(au)
	for _, d := range []struct {
		s string
		v any
	}{{targets, &w.Targets}, {tags, &w.Tags}, {steps, &w.Steps}} {
		if err := decode(d.s, d.v); err != nil {
			return w, "", fmt.Errorf("decode workflow %s: %w", w.Slug, err)
		}
	}
	if len(w.Targets) == 0 {
		w.Targets = nil
	}
	if len(w.Tags) == 0 {
		w.Tags = nil
	}
	w.Steps = orEmpty(w.Steps)
	return w, src, nil
}

// ListWorkflows returns every non-deleted workflow (steps included), by slug.
func (s *Store) ListWorkflows(ctx context.Context) ([]model.Workflow, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+workflowCols+` FROM workflows WHERE deleted=0 ORDER BY slug`)
	if err != nil {
		return nil, fmt.Errorf("store: list workflows: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []model.Workflow{}
	for rows.Next() {
		w, _, err := scanWorkflow(rows)
		if err != nil {
			return nil, fmt.Errorf("store: scan workflow: %w", err)
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

// GetWorkflow returns a non-deleted workflow and its source, or ErrNotFound.
func (s *Store) GetWorkflow(ctx context.Context, slug string) (model.Workflow, string, error) {
	w, src, err := scanWorkflow(s.db.QueryRowContext(ctx, `SELECT `+workflowCols+` FROM workflows WHERE slug=? AND deleted=0`, slug))
	if errors.Is(err, sql.ErrNoRows) {
		return w, "", ErrNotFound
	}
	if err != nil {
		return w, "", fmt.Errorf("store: get workflow: %w", err)
	}
	return w, src, nil
}

func workflowJSON(w model.Workflow) (targets, tags, steps string, err error) {
	for _, p := range []struct {
		dst *string
		v   any
	}{{&targets, orEmpty(w.Targets)}, {&tags, orEmpty(w.Tags)}, {&steps, orEmpty(w.Steps)}} {
		if *p.dst, err = jsonText(p.v); err != nil {
			return "", "", "", fmt.Errorf("store: encode workflow %s: %w", w.Slug, err)
		}
	}
	return
}

// CreateWorkflow inserts a new source='local' workflow. ErrDuplicate if the
// slug is taken (a tombstoned slug counts as taken).
func (s *Store) CreateWorkflow(ctx context.Context, w model.Workflow) (model.Workflow, error) {
	targets, tags, steps, err := workflowJSON(w)
	if err != nil {
		return w, err
	}
	ts := now()
	w.Created, w.Updated = ts, ts
	_, err = s.db.ExecContext(ctx, `
INSERT INTO workflows (slug,title_uz,title_en,desc_uz,desc_en,targets,risk,tags,steps,author,source,dirty,created,updated)
VALUES (?,?,?,?,?,?,?,?,?,?,'local',1,?,?)`,
		w.Slug, nullable(w.Title.UZ), nullable(w.Title.EN), nullable(w.Description.UZ), nullable(w.Description.EN),
		targets, riskInt(w.Risk), tags, steps, nullable(w.Author), ts, ts)
	if isUnique(err) {
		return w, ErrDuplicate
	}
	if err != nil {
		return w, fmt.Errorf("store: create workflow: %w", err)
	}
	return w, nil
}

// UpdateWorkflow overwrites the editable columns; a core row becomes an override.
func (s *Store) UpdateWorkflow(ctx context.Context, w model.Workflow) error {
	targets, tags, steps, err := workflowJSON(w)
	if err != nil {
		return err
	}
	res, err := s.db.ExecContext(ctx, `
UPDATE workflows SET title_uz=?, title_en=?, desc_uz=?, desc_en=?, targets=?, risk=?, tags=?, steps=?, author=?,
 updated=?, dirty=1, source=CASE WHEN source='core' THEN 'override' ELSE source END
WHERE slug=? AND deleted=0`,
		nullable(w.Title.UZ), nullable(w.Title.EN), nullable(w.Description.UZ), nullable(w.Description.EN),
		targets, riskInt(w.Risk), tags, steps, nullable(w.Author), now(), w.Slug)
	return affected(res, err, "update workflow")
}

// DeleteWorkflow hard-deletes local workflows and tombstones core/override ones.
func (s *Store) DeleteWorkflow(ctx context.Context, slug string) error {
	_, src, err := s.GetWorkflow(ctx, slug)
	if err != nil {
		return err
	}
	if src == "local" {
		_, err = s.db.ExecContext(ctx, `DELETE FROM workflows WHERE slug=?`, slug)
	} else {
		_, err = s.db.ExecContext(ctx, `UPDATE workflows SET deleted=1, dirty=1, updated=? WHERE slug=?`, now(), slug)
	}
	if err != nil {
		return fmt.Errorf("store: delete workflow: %w", err)
	}
	return nil
}
