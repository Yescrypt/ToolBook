// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Yescrypt/ToolBook/internal/model"
	"github.com/Yescrypt/ToolBook/internal/validate"
)

// ErrDuplicate is returned when a command with the same norm_hash already
// exists in the tool.
var ErrDuplicate = errors.New("store: duplicate command")

// maxSearchResults mirrors api.maxSearchResults (SPEC §8.3: global search
// truncates past 10,000 results) — kept in sync by hand since store can't
// import api (api already imports store).
const maxSearchResults = 100 * 100

// CommandFilter holds the optional list/search filters. Empty fields are
// ignored. Tags is matched with ANY semantics.
type CommandFilter struct {
	Category  string
	Query     string // raw user text; blank means no FTS
	Tags      []model.Tag
	Risk      *model.Risk
	Target    model.TargetKind // orders matches first; filters only with MatchOnly
	MatchOnly bool             // with Target: hide commands that need a different target
	Section   string           // search only
	Tool      string           // search only
}

// SearchHit is a command plus its owning tool, for global search.
type SearchHit struct {
	Command  model.Command
	Source   string
	ToolSlug string
	ToolName string
}

// CommandDetail is a command plus its row source (core/local/override).
type CommandDetail struct {
	model.Command
	Source string `json:"source"`
}

// IDCommand is an id/command-text pair for duplicate scans.
type IDCommand struct{ ID, Command string }

const cmdCols = `commands.id, commands.category, commands.title_uz, commands.title_en, commands.command,
 commands.expl_uz, commands.expl_en, commands.targets, commands.tag_mask, commands.risk, commands.os,
 commands.author, commands.created, commands.updated, commands.tool_slug, commands.source`

var tagOrder = []model.Tag{model.TagReal, model.TagBeginner, model.TagNoisy, model.TagStealth}

type rowScanner interface{ Scan(dest ...any) error }

func scanCommand(sc rowScanner, extra ...any) (model.Command, string, string, error) {
	var c model.Command
	var tuz, ten, euz, een, tg, osT, author sql.NullString
	var mask, risk int
	var slug, source string
	dest := append([]any{&c.ID, &c.Category, &tuz, &ten, &c.Command, &euz, &een, &tg, &mask, &risk, &osT,
		&author, &c.Created, &c.Updated, &slug, &source}, extra...)
	if err := sc.Scan(dest...); err != nil {
		return c, "", "", err
	}
	c.Title = model.LangText{UZ: str(tuz), EN: str(ten)}
	c.Author = str(author)
	c.Risk = riskFromInt(risk)
	for i, p := range []struct {
		s  sql.NullString
		pp **model.ExplanationBody
	}{{euz, &c.Explanation.UZ}, {een, &c.Explanation.EN}} {
		if p.s.Valid && p.s.String != "" {
			var b model.ExplanationBody
			if err := decode(p.s.String, &b); err != nil {
				return c, "", "", fmt.Errorf("store: decode explanation %d of %s: %w", i, c.ID, err)
			}
			*p.pp = &b
		}
	}
	if err := decode(tg.String, &c.Targets); err != nil {
		return c, "", "", fmt.Errorf("store: decode targets of %s: %w", c.ID, err)
	}
	if err := decode(osT.String, &c.OS); err != nil {
		return c, "", "", fmt.Errorf("store: decode os of %s: %w", c.ID, err)
	}
	for _, t := range tagOrder {
		if mask&tagBits[t] != 0 {
			c.Tags = append(c.Tags, t)
		}
	}
	return c, slug, source, nil
}

// where builds the shared WHERE tail (everything after the base conditions).
func (f CommandFilter) where() (string, []any) {
	var sb strings.Builder
	var args []any
	if f.Category != "" {
		sb.WriteString(" AND commands.category=?")
		args = append(args, f.Category)
	}
	if m := tagMaskOf(f.Tags); m != 0 {
		sb.WriteString(" AND commands.tag_mask & ? != 0")
		args = append(args, m)
	}
	if f.Risk != nil {
		sb.WriteString(" AND commands.risk=?")
		args = append(args, riskInt(*f.Risk))
	}
	if b := targetBits[f.Target]; f.MatchOnly && b != 0 {
		sb.WriteString(" AND (commands.target_mask & ? != 0 OR commands.target_mask = 0)")
		args = append(args, b)
	}
	return sb.String(), args
}

// targetOrderTerm is the ORDER BY term that sorts target-matching rows first
// (false/0 sorts first); empty when no valid target is set.
func (f CommandFilter) targetOrderTerm() (string, []any) {
	if b := targetBits[f.Target]; b != 0 {
		return "(commands.target_mask & ?) = 0", []any{b}
	}
	return "", nil
}

func tagMaskOf(tags []model.Tag) int {
	m := 0
	for _, t := range tags {
		m |= tagBits[t]
	}
	return m
}

// ftsOrNone returns the MATCH expression, or "" when the query is blank.
func ftsOrNone(q string) (string, error) {
	m, err := BuildFTSQuery(q)
	if errors.Is(err, ErrEmptyQuery) {
		return "", nil
	}
	return m, err
}

// ActiveToolExists reports whether a non-deleted tool with the slug exists
// (ToolExists also counts tombstones).
func (s *Store) ActiveToolExists(ctx context.Context, slug string) (bool, error) {
	var one int
	err := s.db.QueryRowContext(ctx, `SELECT 1 FROM tools WHERE slug=? AND deleted=0`, slug).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("store: tool exists: %w", err)
	}
	return true, nil
}

// CategorySlugsForTool returns the tool's category slugs as a set.
func (s *Store) CategorySlugsForTool(ctx context.Context, slug string) (map[string]bool, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT slug FROM categories WHERE tool_slug=?`, slug)
	if err != nil {
		return nil, fmt.Errorf("store: category slugs: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := map[string]bool{}
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			return nil, fmt.Errorf("store: category slugs: %w", err)
		}
		out[c] = true
	}
	return out, rows.Err()
}

// ListCommands returns one page (limit/offset) of a tool's commands and the
// total match count.
func (s *Store) ListCommands(ctx context.Context, toolSlug string, f CommandFilter, limit, offset int) ([]CommandDetail, int, error) {
	match, err := ftsOrNone(f.Query)
	if err != nil {
		return nil, 0, err
	}
	tail, args := f.where()
	const catJoin = ` JOIN categories ON categories.tool_slug=commands.tool_slug AND categories.slug=commands.category`
	from := `FROM commands` + catJoin
	term, orderArgs := f.targetOrderTerm()
	if term != "" {
		term += ", "
	}
	order := term + `categories.ord, commands.id`
	var base []any
	if match != "" {
		from = `FROM commands_fts JOIN commands ON commands.pk=commands_fts.rowid` + catJoin
		order = `bm25(commands_fts), ` + term + `commands.id`
	}
	cond := ` WHERE commands.tool_slug=? AND commands.deleted=0`
	base = append(base, toolSlug)
	if match != "" {
		cond += ` AND commands_fts MATCH ?`
		base = append(base, match)
	}
	cond += tail
	base = append(base, args...)

	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) `+from+cond, base...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("store: count commands: %w", err)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT `+cmdCols+` `+from+cond+` ORDER BY `+order+` LIMIT ? OFFSET ?`,
		append(append(append([]any{}, base...), orderArgs...), limit, offset)...)
	if err != nil {
		return nil, 0, fmt.Errorf("store: list commands: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []CommandDetail
	for rows.Next() {
		c, _, src, err := scanCommand(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("store: list commands: %w", err)
		}
		out = append(out, CommandDetail{c, src})
	}
	return out, total, rows.Err()
}

// Search is the global FTS search across all non-deleted tools. The query
// must be non-blank (ErrEmptyQuery otherwise).
func (s *Store) Search(ctx context.Context, f CommandFilter, limit, offset int) ([]SearchHit, int, error) {
	match, err := BuildFTSQuery(f.Query)
	if err != nil {
		return nil, 0, err
	}
	tail, args := f.where()
	cond := ` FROM commands_fts JOIN commands ON commands.pk=commands_fts.rowid
 JOIN tools ON tools.slug=commands.tool_slug
 WHERE commands_fts MATCH ? AND commands.deleted=0 AND tools.deleted=0`
	base := []any{match}
	if f.Section != "" {
		cond += ` AND tools.section=?`
		base = append(base, f.Section)
	}
	if f.Tool != "" {
		cond += ` AND commands.tool_slug=?`
		base = append(base, f.Tool)
	}
	cond += tail
	base = append(base, args...)

	// searchCountCap bounds the COUNT(*) scan: SPEC §8.3 already truncates
	// global search past 10,000 results, so counting further is wasted
	// work on a broad/low-selectivity query — cap it at one past the
	// truncation threshold, just enough to set Truncated correctly.
	term, orderArgs := f.targetOrderTerm()
	if term != "" {
		term += ", "
	}
	const searchCountCap = maxSearchResults + 1
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM (SELECT 1`+cond+` LIMIT ?)`,
		append(append([]any{}, base...), searchCountCap)...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("store: count search: %w", err)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT `+cmdCols+`, tools.name`+cond+` ORDER BY bm25(commands_fts), `+term+`commands.id LIMIT ? OFFSET ?`,
		append(append(append([]any{}, base...), orderArgs...), limit, offset)...)
	if err != nil {
		return nil, 0, fmt.Errorf("store: search: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []SearchHit
	for rows.Next() {
		var name string
		c, slug, src, err := scanCommand(rows, &name)
		if err != nil {
			return nil, 0, fmt.Errorf("store: search: %w", err)
		}
		out = append(out, SearchHit{Command: c, Source: src, ToolSlug: slug, ToolName: name})
	}
	return out, total, rows.Err()
}

// GetCommand returns a non-deleted command and its tool slug, or ErrNotFound.
func (s *Store) GetCommand(ctx context.Context, id string) (CommandDetail, string, error) {
	c, slug, src, err := scanCommand(s.db.QueryRowContext(ctx,
		`SELECT `+cmdCols+` FROM commands JOIN tools ON tools.slug=commands.tool_slug
WHERE commands.id=? AND commands.deleted=0 AND tools.deleted=0`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return CommandDetail{}, "", ErrNotFound
	}
	if err != nil {
		return CommandDetail{}, "", fmt.Errorf("store: get command: %w", err)
	}
	return CommandDetail{c, src}, slug, nil
}

// CommandsByTool returns id/command pairs of a tool's non-deleted commands.
func (s *Store) CommandsByTool(ctx context.Context, toolSlug string) ([]IDCommand, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, command FROM commands WHERE tool_slug=? AND deleted=0 ORDER BY id`, toolSlug)
	if err != nil {
		return nil, fmt.Errorf("store: commands by tool: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []IDCommand
	for rows.Next() {
		var p IDCommand
		if err := rows.Scan(&p.ID, &p.Command); err != nil {
			return nil, fmt.Errorf("store: commands by tool: %w", err)
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// DuplicateID returns the id of a non-deleted command in the tool with the
// same norm_hash (excluding excludeID), or "".
func (s *Store) DuplicateID(ctx context.Context, toolSlug, command, excludeID string) (string, error) {
	var id string
	err := s.db.QueryRowContext(ctx,
		`SELECT id FROM commands WHERE tool_slug=? AND norm_hash=? AND deleted=0 AND id<>? LIMIT 1`,
		toolSlug, validate.NormHash(command), excludeID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("store: duplicate lookup: %w", err)
	}
	return id, nil
}

type encoded struct {
	targets, osText, uz, en any
	targetMask, tagMask     int
}

func encodeCommand(c model.Command) (encoded, error) {
	var e encoded
	for _, k := range c.Targets {
		e.targetMask |= targetBits[k]
	}
	e.tagMask = tagMaskOf(c.Tags)
	t, err := jsonText(orEmpty(c.Targets))
	if err != nil {
		return e, fmt.Errorf("store: encode command: %w", err)
	}
	e.targets = t
	if len(c.OS) > 0 {
		o, err := jsonText(c.OS)
		if err != nil {
			return e, fmt.Errorf("store: encode command: %w", err)
		}
		e.osText = o
	}
	for i, b := range []*model.ExplanationBody{c.Explanation.UZ, c.Explanation.EN} {
		if b == nil {
			continue
		}
		j, err := jsonText(b)
		if err != nil {
			return e, fmt.Errorf("store: encode command: %w", err)
		}
		if i == 0 {
			e.uz = j
		} else {
			e.en = j
		}
	}
	return e, nil
}

func isUnique(err error) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed")
}

// CreateCommand inserts c (c.ID must be set) as a source='local' row.
func (s *Store) CreateCommand(ctx context.Context, toolSlug string, c model.Command) error {
	e, err := encodeCommand(c)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `
INSERT INTO commands (id,tool_slug,category,title_uz,title_en,command,norm_hash,expl_uz,expl_en,targets,target_mask,tag_mask,risk,os,author,source,dirty,created,updated)
VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,'local',1,?,?)`,
		c.ID, toolSlug, c.Category, nullable(c.Title.UZ), nullable(c.Title.EN), c.Command,
		validate.NormHash(c.Command), e.uz, e.en, e.targets, e.targetMask, e.tagMask,
		riskInt(c.Risk), e.osText, nullable(c.Author), c.Created, c.Updated)
	if isUnique(err) {
		return ErrDuplicate
	}
	if err != nil {
		return fmt.Errorf("store: create command: %w", err)
	}
	return nil
}

// UpdateCommand overwrites the mutable columns of an existing non-deleted
// command; a core row becomes an override.
func (s *Store) UpdateCommand(ctx context.Context, c model.Command) error {
	e, err := encodeCommand(c)
	if err != nil {
		return err
	}
	res, err := s.db.ExecContext(ctx, `
UPDATE commands SET category=?, title_uz=?, title_en=?, command=?, norm_hash=?, expl_uz=?, expl_en=?,
 targets=?, target_mask=?, tag_mask=?, risk=?, os=?, author=?, updated=?, dirty=1,
 source = CASE WHEN source='core' THEN 'override' ELSE source END
WHERE id=? AND deleted=0`,
		c.Category, nullable(c.Title.UZ), nullable(c.Title.EN), c.Command, validate.NormHash(c.Command),
		e.uz, e.en, e.targets, e.targetMask, e.tagMask, riskInt(c.Risk), e.osText, nullable(c.Author),
		c.Updated, c.ID)
	if isUnique(err) {
		return ErrDuplicate
	}
	if err != nil {
		return fmt.Errorf("store: update command: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteCommand hard-deletes local rows and tombstones core/override rows.
func (s *Store) DeleteCommand(ctx context.Context, id string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: delete command: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	var src string
	err = tx.QueryRowContext(ctx, `SELECT source FROM commands WHERE id=? AND deleted=0`, id).Scan(&src)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("store: delete command: %w", err)
	}
	if src == "local" {
		_, err = tx.ExecContext(ctx, `DELETE FROM commands WHERE id=?`, id)
	} else {
		_, err = tx.ExecContext(ctx, `UPDATE commands SET deleted=1, dirty=1, updated=? WHERE id=?`,
			time.Now().UTC().Format(time.RFC3339), id)
	}
	if err != nil {
		return fmt.Errorf("store: delete command: %w", err)
	}
	return tx.Commit()
}
