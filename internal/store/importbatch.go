// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package store

import (
	"context"
	"fmt"

	"github.com/Yescrypt/ToolBook/internal/model"
	"github.com/Yescrypt/ToolBook/internal/validate"
)

// ImportBatch is everything one bulk import writes (SPEC §14.1.5).
type ImportBatch struct {
	ToolSlug string
	// NewTool, if set, is created first (source='local').
	NewTool *model.Tool
	// Categories to create; ones that already exist are left alone.
	Categories []model.Category
	// Add are brand-new commands (ID set by the caller).
	Add []model.Command
	// Overwrite replaces the content of existing commands (matched by ID).
	Overwrite []model.Command
}

// ImportBatchResult counts what an ImportBatch did.
type ImportBatchResult struct {
	Added, Overwritten int
}

// ImportBatch writes b in a single transaction: either every row lands or
// none do. All rows are source='local' (or a core row flips to override)
// and the tool is marked dirty so the next sync picks the change up.
func (s *Store) ImportBatch(ctx context.Context, b ImportBatch) (ImportBatchResult, error) {
	var res ImportBatchResult
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return res, fmt.Errorf("store: import: begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if t := b.NewTool; t != nil {
		extra, osS, tags, install, err := toolJSON(*t)
		if err != nil {
			return res, fmt.Errorf("store: import: encode tool: %w", err)
		}
		ts := now()
		if _, err := tx.ExecContext(ctx, `
INSERT INTO tools (slug,name,section,extra_sections,desc_uz,desc_en,homepage,repo,icon_type,os,install,tags,source,dirty,created,updated)
VALUES (?,?,?,?,?,?,?,?,'letter',?,?,?,'local',1,?,?)`,
			t.Slug, t.Name, t.Section, extra, nullable(t.Description.UZ), nullable(t.Description.EN),
			nullable(t.Homepage), nullable(t.Repo), osS, install, tags, ts, ts); err != nil {
			if isUnique(err) {
				return res, ErrDuplicate
			}
			return res, fmt.Errorf("store: import: create tool: %w", err)
		}
	}

	for _, c := range b.Categories {
		if _, err := tx.ExecContext(ctx,
			`INSERT OR IGNORE INTO categories (tool_slug,slug,name_uz,name_en,ord) VALUES (?,?,?,?,?)`,
			b.ToolSlug, c.Slug, nullable(c.Name.UZ), nullable(c.Name.EN), c.Order); err != nil {
			return res, fmt.Errorf("store: import: category %s: %w", c.Slug, err)
		}
	}

	for _, c := range b.Add {
		e, err := encodeCommand(c)
		if err != nil {
			return res, err
		}
		if _, err := tx.ExecContext(ctx, `
INSERT INTO commands (id,tool_slug,category,title_uz,title_en,command,norm_hash,expl_uz,expl_en,targets,target_mask,tag_mask,risk,os,author,source,dirty,created,updated)
VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,'local',1,?,?)`,
			c.ID, b.ToolSlug, c.Category, nullable(c.Title.UZ), nullable(c.Title.EN), c.Command,
			validate.NormHash(c.Command), e.uz, e.en, e.targets, e.targetMask, e.tagMask,
			riskInt(c.Risk), e.osText, nullable(c.Author), c.Created, c.Updated); err != nil {
			if isUnique(err) {
				return res, ErrDuplicate
			}
			return res, fmt.Errorf("store: import: add command: %w", err)
		}
		res.Added++
	}

	for _, c := range b.Overwrite {
		e, err := encodeCommand(c)
		if err != nil {
			return res, err
		}
		r, err := tx.ExecContext(ctx, `
UPDATE commands SET category=?, title_uz=?, title_en=?, command=?, norm_hash=?, expl_uz=?, expl_en=?,
 targets=?, target_mask=?, tag_mask=?, risk=?, os=?, updated=?, dirty=1,
 source = CASE WHEN source='core' THEN 'override' ELSE source END
WHERE id=? AND tool_slug=? AND deleted=0`,
			c.Category, nullable(c.Title.UZ), nullable(c.Title.EN), c.Command, validate.NormHash(c.Command),
			e.uz, e.en, e.targets, e.targetMask, e.tagMask, riskInt(c.Risk), e.osText, c.Updated, c.ID, b.ToolSlug)
		if err != nil {
			if isUnique(err) {
				return res, ErrDuplicate
			}
			return res, fmt.Errorf("store: import: overwrite command: %w", err)
		}
		if n, _ := r.RowsAffected(); n == 0 {
			return res, ErrNotFound
		}
		res.Overwritten++
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE tools SET dirty=1, updated=?, source=CASE WHEN source='core' THEN 'override' ELSE source END WHERE slug=?`,
		now(), b.ToolSlug); err != nil {
		return res, fmt.Errorf("store: import: mark dirty: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return res, fmt.Errorf("store: import: commit: %w", err)
	}
	return res, nil
}
