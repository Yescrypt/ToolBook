// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/Yescrypt/ToolBook/internal/model"
	"github.com/Yescrypt/ToolBook/internal/validate"
)

func jsonText(v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func riskInt(r model.Risk) int {
	switch r {
	case model.RiskNoisy:
		return 1
	case model.RiskAttack:
		return 2
	}
	return 0
}

func riskFromInt(i int) model.Risk {
	switch i {
	case 1:
		return model.RiskNoisy
	case 2:
		return model.RiskAttack
	}
	return model.RiskPassive
}

var targetBits = map[model.TargetKind]int{
	model.TargetIP: 1, model.TargetCIDR: 2, model.TargetDomain: 4,
	model.TargetSubdomain: 8, model.TargetURL: 16, model.TargetFile: 32,
}

var tagBits = map[model.Tag]int{
	model.TagReal: 1, model.TagBeginner: 2, model.TagNoisy: 4, model.TagStealth: 8,
}

// UpsertToolFile writes one tool with its categories and commands as
// source='core' rows in a single transaction. Rows whose source is local or
// override are never overwritten (SPEC §6.8). The file's text must already be
// sanitized by the caller.
func (s *Store) UpsertToolFile(ctx context.Context, f model.ToolFile) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	t := f.Tool
	vals := map[string]string{}
	for k, v := range map[string]any{
		"extra": orEmpty(t.ExtraSections), "os": orEmpty(t.OS),
		"install": orEmpty(t.Install), "tags": orEmpty(t.Tags),
	} {
		if vals[k], err = jsonText(v); err != nil {
			return fmt.Errorf("store: encode tool %s: %w", t.Slug, err)
		}
	}
	iconType, iconValue := string(model.IconLetter), ""
	if t.Icon != nil {
		iconType, iconValue = string(t.Icon.Type), t.Icon.Value
	}
	created, updated := "", ""
	for _, c := range f.Commands {
		if created == "" || (c.Created != "" && c.Created < created) {
			created = c.Created
		}
		if c.Updated > updated {
			updated = c.Updated
		}
	}
	if _, err := tx.ExecContext(ctx, `
INSERT INTO tools (slug,name,section,extra_sections,desc_uz,desc_en,homepage,repo,icon_type,icon_value,os,install,tags,source,created,updated)
VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,'core',?,?)
ON CONFLICT(slug) DO UPDATE SET name=excluded.name, section=excluded.section,
 extra_sections=excluded.extra_sections, desc_uz=excluded.desc_uz, desc_en=excluded.desc_en,
 homepage=excluded.homepage, repo=excluded.repo, icon_type=excluded.icon_type,
 icon_value=excluded.icon_value, os=excluded.os, install=excluded.install, tags=excluded.tags,
 created=excluded.created, updated=excluded.updated
WHERE tools.source='core'`,
		t.Slug, t.Name, t.Section, vals["extra"], nullable(t.Description.UZ), nullable(t.Description.EN),
		nullable(t.Homepage), nullable(t.Repo), iconType, nullable(iconValue),
		vals["os"], vals["install"], vals["tags"], created, updated); err != nil {
		return fmt.Errorf("store: upsert tool %s: %w", t.Slug, err)
	}

	// A user's edit pins the tool's text fields, but the section is not editable
	// by the user, so it must keep following the built-in data across updates.
	if _, err := tx.ExecContext(ctx, `UPDATE tools SET section=? WHERE slug=? AND source='override'`, t.Section, t.Slug); err != nil {
		return fmt.Errorf("store: move tool %s: %w", t.Slug, err)
	}

	for _, c := range f.Categories {
		if _, err := tx.ExecContext(ctx, `
INSERT INTO categories (tool_slug,slug,name_uz,name_en,ord) VALUES (?,?,?,?,?)
ON CONFLICT(tool_slug,slug) DO UPDATE SET name_uz=excluded.name_uz, name_en=excluded.name_en, ord=excluded.ord
WHERE (SELECT source FROM tools WHERE slug=excluded.tool_slug)='core'`,
			t.Slug, c.Slug, nullable(c.Name.UZ), nullable(c.Name.EN), c.Order); err != nil {
			return fmt.Errorf("store: upsert category %s/%s: %w", t.Slug, c.Slug, err)
		}
	}

	for _, c := range f.Commands {
		if err := upsertCommand(ctx, tx, t.Slug, c); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func orEmpty[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

func upsertCommand(ctx context.Context, tx *sql.Tx, toolSlug string, c model.Command) error {
	targetMask, tagMask := 0, 0
	for _, k := range c.Targets {
		targetMask |= targetBits[k]
	}
	for _, g := range c.Tags {
		tagMask |= tagBits[g]
	}
	targets, err := jsonText(orEmpty(c.Targets))
	if err != nil {
		return fmt.Errorf("store: encode command %s: %w", c.ID, err)
	}
	var osText any
	if len(c.OS) > 0 {
		s, err := jsonText(c.OS)
		if err != nil {
			return fmt.Errorf("store: encode command %s: %w", c.ID, err)
		}
		osText = s
	}
	expl := [2]any{}
	for i, b := range []*model.ExplanationBody{c.Explanation.UZ, c.Explanation.EN} {
		if b == nil {
			continue
		}
		s, err := jsonText(b)
		if err != nil {
			return fmt.Errorf("store: encode command %s: %w", c.ID, err)
		}
		expl[i] = s
	}
	// Another row of this tool may already hold the same normalized command
	// (e.g. an older release shipped it under a different id, or the user
	// typed it in themselves). UNIQUE(tool_slug, norm_hash) would otherwise
	// abort the whole startup import.
	hash := validate.NormHash(c.Command)
	var dupID, dupSource string
	switch err := tx.QueryRowContext(ctx,
		`SELECT id, source FROM commands WHERE tool_slug=? AND norm_hash=? AND id<>?`,
		toolSlug, hash, c.ID).Scan(&dupID, &dupSource); {
	case err == nil && dupSource != "core":
		return nil // the user's own copy wins; the core command is skipped
	case err == nil:
		// stale core row under an old id: hand its favorites/history to the new id
		for _, q := range []string{
			`UPDATE OR IGNORE favorites SET command_id=? WHERE command_id=?`,
			`UPDATE history SET command_id=? WHERE command_id=?`,
			`DELETE FROM favorites WHERE command_id=?`,
		} {
			args := []any{c.ID, dupID}
			if q[:6] == "DELETE" {
				args = []any{dupID}
			}
			if _, err := tx.ExecContext(ctx, q, args...); err != nil {
				return fmt.Errorf("store: move user data of %s: %w", dupID, err)
			}
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM commands WHERE id=?`, dupID); err != nil {
			return fmt.Errorf("store: replace stale core command %s: %w", dupID, err)
		}
	case !errors.Is(err, sql.ErrNoRows):
		return fmt.Errorf("store: check duplicate of %s: %w", c.ID, err)
	}
	if _, err := tx.ExecContext(ctx, `
INSERT INTO commands (id,tool_slug,category,title_uz,title_en,command,norm_hash,expl_uz,expl_en,targets,target_mask,tag_mask,risk,os,author,source,created,updated)
VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,'core',?,?)
ON CONFLICT(id) DO UPDATE SET tool_slug=excluded.tool_slug, category=excluded.category,
 title_uz=excluded.title_uz, title_en=excluded.title_en, command=excluded.command,
 norm_hash=excluded.norm_hash, expl_uz=excluded.expl_uz, expl_en=excluded.expl_en,
 targets=excluded.targets, target_mask=excluded.target_mask, tag_mask=excluded.tag_mask,
 risk=excluded.risk, os=excluded.os, author=excluded.author, created=excluded.created, updated=excluded.updated
WHERE commands.source='core'`,
		c.ID, toolSlug, c.Category, nullable(c.Title.UZ), nullable(c.Title.EN), c.Command,
		hash, expl[0], expl[1], targets, targetMask, tagMask,
		riskInt(c.Risk), osText, nullable(c.Author), c.Created, c.Updated); err != nil {
		return fmt.Errorf("store: upsert command %s: %w", c.ID, err)
	}
	return nil
}

// UpsertWorkflow writes a workflow as a source='core' row; local/override
// rows are left untouched.
func (s *Store) UpsertWorkflow(ctx context.Context, w model.Workflow) error {
	targets, err := jsonText(orEmpty(w.Targets))
	if err != nil {
		return fmt.Errorf("store: encode workflow %s: %w", w.Slug, err)
	}
	tags, err := jsonText(orEmpty(w.Tags))
	if err != nil {
		return fmt.Errorf("store: encode workflow %s: %w", w.Slug, err)
	}
	steps, err := jsonText(orEmpty(w.Steps))
	if err != nil {
		return fmt.Errorf("store: encode workflow %s: %w", w.Slug, err)
	}
	_, err = s.db.ExecContext(ctx, `
INSERT INTO workflows (slug,title_uz,title_en,desc_uz,desc_en,targets,risk,tags,steps,author,source,created,updated)
VALUES (?,?,?,?,?,?,?,?,?,?,'core',?,?)
ON CONFLICT(slug) DO UPDATE SET title_uz=excluded.title_uz, title_en=excluded.title_en,
 desc_uz=excluded.desc_uz, desc_en=excluded.desc_en, targets=excluded.targets, risk=excluded.risk,
 tags=excluded.tags, steps=excluded.steps, author=excluded.author, created=excluded.created, updated=excluded.updated
WHERE workflows.source='core'`,
		w.Slug, nullable(w.Title.UZ), nullable(w.Title.EN), nullable(w.Description.UZ), nullable(w.Description.EN),
		targets, riskInt(w.Risk), tags, steps, nullable(w.Author), w.Created, w.Updated)
	if err != nil {
		return fmt.Errorf("store: upsert workflow %s: %w", w.Slug, err)
	}
	return nil
}

func str(n sql.NullString) string { return n.String }

func decode(text string, v any) error {
	if text == "" {
		return nil
	}
	return json.Unmarshal([]byte(text), v)
}

// ToolFiles returns every non-deleted tool as a model.ToolFile, ordered by
// slug (categories by ord,slug; commands by id), ready for export. Upload
// icons are downgraded to letter icons (SPEC §6.3).
func (s *Store) ToolFiles(ctx context.Context) ([]model.ToolFile, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT slug,name,section,extra_sections,desc_uz,desc_en,homepage,repo,icon_type,icon_value,os,install,tags FROM tools WHERE deleted=0 ORDER BY slug`)
	if err != nil {
		return nil, fmt.Errorf("store: list tools: %w", err)
	}
	var files []model.ToolFile
	for rows.Next() {
		var t model.Tool
		var du, de, hp, rp, iv sql.NullString
		var it, extra, osT, inst, tags string
		if err := rows.Scan(&t.Slug, &t.Name, &t.Section, &extra, &du, &de, &hp, &rp, &it, &iv, &osT, &inst, &tags); err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("store: scan tool: %w", err)
		}
		t.Description = model.LangText{UZ: str(du), EN: str(de)}
		t.Homepage, t.Repo = str(hp), str(rp)
		if it == string(model.IconUpload) {
			t.Icon = &model.Icon{Type: model.IconLetter}
		} else {
			t.Icon = &model.Icon{Type: model.IconType(it), Value: str(iv)}
		}
		for _, d := range []struct {
			s string
			v any
		}{{extra, &t.ExtraSections}, {osT, &t.OS}, {inst, &t.Install}, {tags, &t.Tags}} {
			if err := decode(d.s, d.v); err != nil {
				_ = rows.Close()
				return nil, fmt.Errorf("store: decode tool %s: %w", t.Slug, err)
			}
		}
		if len(t.ExtraSections) == 0 {
			t.ExtraSections = nil
		}
		if len(t.Install) == 0 {
			t.Install = nil
		}
		if len(t.Tags) == 0 {
			t.Tags = nil
		}
		files = append(files, model.ToolFile{Schema: "../../schema/tool.v1.json", SchemaVersion: 1, Tool: t})
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, fmt.Errorf("store: list tools: %w", err)
	}
	_ = rows.Close()

	for i := range files {
		f := &files[i]
		f.Categories = []model.Category{}
		f.Commands = []model.Command{}
		crows, err := s.db.QueryContext(ctx, `SELECT slug,name_uz,name_en,ord FROM categories WHERE tool_slug=? ORDER BY ord,slug`, f.Tool.Slug)
		if err != nil {
			return nil, fmt.Errorf("store: list categories: %w", err)
		}
		for crows.Next() {
			var c model.Category
			var nu, ne sql.NullString
			if err := crows.Scan(&c.Slug, &nu, &ne, &c.Order); err != nil {
				_ = crows.Close()
				return nil, fmt.Errorf("store: scan category: %w", err)
			}
			c.Name = model.LangText{UZ: str(nu), EN: str(ne)}
			f.Categories = append(f.Categories, c)
		}
		if err := crows.Close(); err != nil {
			return nil, err
		}

		mrows, err := s.db.QueryContext(ctx, `SELECT id,category,title_uz,title_en,command,expl_uz,expl_en,targets,tag_mask,risk,os,author,created,updated FROM commands WHERE tool_slug=? AND deleted=0 ORDER BY id`, f.Tool.Slug)
		if err != nil {
			return nil, fmt.Errorf("store: list commands: %w", err)
		}
		for mrows.Next() {
			var c model.Command
			var tu, te, eu, ee, osT, au sql.NullString
			var targets string
			var tagMask, risk int
			if err := mrows.Scan(&c.ID, &c.Category, &tu, &te, &c.Command, &eu, &ee, &targets, &tagMask, &risk, &osT, &au, &c.Created, &c.Updated); err != nil {
				_ = mrows.Close()
				return nil, fmt.Errorf("store: scan command: %w", err)
			}
			c.Title = model.LangText{UZ: str(tu), EN: str(te)}
			c.Risk, c.Author = riskFromInt(risk), str(au)
			c.Created, c.Updated = dateOnly(c.Created), dateOnly(c.Updated)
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
					_ = mrows.Close()
					return nil, fmt.Errorf("store: decode command %s: %w", c.ID, err)
				}
			}
			if len(c.Targets) == 0 {
				c.Targets = nil
			}
			// Enum order (SPEC §13.3) comes from the bitmask, not from storage.
			for _, g := range []model.Tag{model.TagReal, model.TagBeginner, model.TagNoisy, model.TagStealth} {
				if tagMask&tagBits[g] != 0 {
					c.Tags = append(c.Tags, g)
				}
			}
			f.Commands = append(f.Commands, c)
		}
		if err := mrows.Close(); err != nil {
			return nil, err
		}
	}
	return files, nil
}

// LocalCommandIDs identifies commands created in the app, including ones already backed up.
func (s *Store) LocalCommandIDs(ctx context.Context) (map[string]bool, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id FROM commands WHERE source='local' AND deleted=0")
	if err != nil {
		return nil, fmt.Errorf("store: list local command IDs: %w", err)
	}
	defer func() { _ = rows.Close() }()
	ids := make(map[string]bool)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids[id] = true
	}
	return ids, rows.Err()
}

// WorkflowFiles returns every non-deleted workflow ordered by slug.
func (s *Store) WorkflowFiles(ctx context.Context) ([]model.WorkflowFile, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT slug,title_uz,title_en,desc_uz,desc_en,targets,risk,tags,steps,author,created,updated FROM workflows WHERE deleted=0 ORDER BY slug`)
	if err != nil {
		return nil, fmt.Errorf("store: list workflows: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []model.WorkflowFile
	for rows.Next() {
		w := model.WorkflowFile{Schema: "../../schema/workflow.v1.json", SchemaVersion: 1}
		var tu, te, du, de, au sql.NullString
		var targets, tags, steps string
		var risk int
		if err := rows.Scan(&w.Slug, &tu, &te, &du, &de, &targets, &risk, &tags, &steps, &au, &w.Created, &w.Updated); err != nil {
			return nil, fmt.Errorf("store: scan workflow: %w", err)
		}
		w.Title = model.LangText{UZ: str(tu), EN: str(te)}
		w.Description = model.LangText{UZ: str(du), EN: str(de)}
		w.Risk, w.Author = riskFromInt(risk), str(au)
		w.Created, w.Updated = dateOnly(w.Created), dateOnly(w.Updated) // schema wants YYYY-MM-DD
		for _, d := range []struct {
			s string
			v any
		}{{targets, &w.Targets}, {tags, &w.Tags}, {steps, &w.Steps}} {
			if err := decode(d.s, d.v); err != nil {
				return nil, fmt.Errorf("store: decode workflow %s: %w", w.Slug, err)
			}
		}
		if len(w.Targets) == 0 {
			w.Targets = nil
		}
		if len(w.Tags) == 0 {
			w.Tags = nil
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

// dateOnly trims an RFC3339 timestamp to its YYYY-MM-DD prefix.
func dateOnly(s string) string {
	if len(s) > 10 {
		return s[:10]
	}
	return s
}

// UploadedIcons maps slug → file extension for every live tool whose icon the
// user uploaded (all sections, linux included).
func (s *Store) UploadedIcons(ctx context.Context) (map[string]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT slug, icon_value FROM tools WHERE deleted=0 AND icon_type=?`, string(model.IconUpload))
	if err != nil {
		return nil, fmt.Errorf("store: uploaded icons: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := map[string]string{}
	for rows.Next() {
		var slug string
		var ext sql.NullString
		if err := rows.Scan(&slug, &ext); err != nil {
			return nil, fmt.Errorf("store: uploaded icons: %w", err)
		}
		if ext.String != "" {
			out[slug] = ext.String
		}
	}
	return out, rows.Err()
}
