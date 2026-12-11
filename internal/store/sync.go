// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

package store

import (
	"context"
	"database/sql"
	"fmt"
)

// DirtyCounts summarizes pending sync changes across tools, commands and
// workflows: freshly created rows (created==updated) count as added, rows
// touched after creation count as edited, tombstoned rows count as removed.
type DirtyCounts struct {
	Added, Edited, Removed int
}

var dirtyTables = []string{"tools", "commands", "workflows"}

// IsDirty reports whether any tool, command or workflow is pending sync.
func (s *Store) IsDirty(ctx context.Context) (bool, error) {
	for _, t := range dirtyTables {
		var n int
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM `+t+` WHERE dirty=1`).Scan(&n); err != nil {
			return false, fmt.Errorf("store: is dirty: %w", err)
		}
		if n > 0 {
			return true, nil
		}
	}
	return false, nil
}

// SyncDirtyCounts classifies every dirty row for the sync commit message.
func (s *Store) SyncDirtyCounts(ctx context.Context) (DirtyCounts, error) {
	var c DirtyCounts
	for _, t := range dirtyTables {
		rows, err := s.db.QueryContext(ctx, `SELECT deleted, created=updated FROM `+t+` WHERE dirty=1`)
		if err != nil {
			return c, fmt.Errorf("store: dirty counts: %w", err)
		}
		for rows.Next() {
			var deleted, fresh int
			if err := rows.Scan(&deleted, &fresh); err != nil {
				_ = rows.Close()
				return c, fmt.Errorf("store: dirty counts: %w", err)
			}
			switch {
			case deleted == 1:
				c.Removed++
			case fresh == 1:
				c.Added++
			default:
				c.Edited++
			}
		}
		if err := rows.Err(); err != nil {
			return c, fmt.Errorf("store: dirty counts: %w", err)
		}
	}
	return c, nil
}

// DirtySet names what a contribution must write (changed) or remove
// (tombstoned): a tool counts as changed when the tool row or any of its
// commands is dirty.
type DirtySet struct {
	Tools, DeletedTools, Workflows, DeletedWorkflows []string
}

// DirtySlugs returns the pending changes by slug.
func (s *Store) DirtySlugs(ctx context.Context) (DirtySet, error) {
	var d DirtySet
	collect := func(q string, live, gone *[]string) error {
		rows, err := s.db.QueryContext(ctx, q)
		if err != nil {
			return fmt.Errorf("store: dirty slugs: %w", err)
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var slug string
			var deleted int
			if err := rows.Scan(&slug, &deleted); err != nil {
				return fmt.Errorf("store: dirty slugs: %w", err)
			}
			if deleted == 1 {
				*gone = append(*gone, slug)
			} else {
				*live = append(*live, slug)
			}
		}
		return rows.Err()
	}
	if err := collect(`SELECT slug, deleted FROM tools WHERE dirty=1 OR (deleted=0 AND slug IN (SELECT tool_slug FROM commands WHERE dirty=1)) ORDER BY slug`,
		&d.Tools, &d.DeletedTools); err != nil {
		return d, err
	}
	err := collect(`SELECT slug, deleted FROM workflows WHERE dirty=1 ORDER BY slug`, &d.Workflows, &d.DeletedWorkflows)
	return d, err
}

// ClearDirty marks every pending row as synced. Call only after a
// successful commit+push.
func (s *Store) ClearDirty(ctx context.Context) error {
	for _, t := range dirtyTables {
		if _, err := s.db.ExecContext(ctx, `UPDATE `+t+` SET dirty=0 WHERE dirty=1`); err != nil {
			return fmt.Errorf("store: clear dirty: %w", err)
		}
	}
	return nil
}

// SyncLogEntry is one row of the sync_log table (SPEC §13).
type SyncLogEntry struct {
	ID        int64  `json:"id"`
	Started   string `json:"started"`
	Finished  string `json:"finished"`
	Status    string `json:"status"` // success|error
	CommitSHA string `json:"commit_sha,omitempty"`
	PRURL     string `json:"pr_url,omitempty"`
	Message   string `json:"message,omitempty"`
}

// InsertSyncLog records the outcome of one sync run.
func (s *Store) InsertSyncLog(ctx context.Context, e SyncLogEntry) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO sync_log (started,finished,status,commit_sha,pr_url,message) VALUES (?,?,?,?,?,?)`,
		e.Started, e.Finished, e.Status, nullable(e.CommitSHA), nullable(e.PRURL), nullable(e.Message))
	if err != nil {
		return fmt.Errorf("store: insert sync log: %w", err)
	}
	return nil
}

// LatestSyncLog returns the most recent sync run, or ok=false if none yet.
func (s *Store) LatestSyncLog(ctx context.Context) (e SyncLogEntry, ok bool, err error) {
	var sha, pr, msg sql.NullString
	row := s.db.QueryRowContext(ctx,
		`SELECT id,started,finished,status,commit_sha,pr_url,message FROM sync_log ORDER BY id DESC LIMIT 1`)
	if scanErr := row.Scan(&e.ID, &e.Started, &e.Finished, &e.Status, &sha, &pr, &msg); scanErr != nil {
		if scanErr == sql.ErrNoRows {
			return SyncLogEntry{}, false, nil
		}
		return SyncLogEntry{}, false, fmt.Errorf("store: latest sync log: %w", scanErr)
	}
	e.CommitSHA, e.PRURL, e.Message = sha.String, pr.String, msg.String
	return e, true, nil
}

// SyncSettings is Settings → Sync (SPEC §13.1). The token lives in the OS
// keyring, never here.
type SyncSettings struct {
	Enabled  bool   `json:"enabled"`
	Base     string `json:"base"`
	Branch   string `json:"branch"`
	Upstream string `json:"upstream"`
	Time     string `json:"time"` // "HH:MM" local
}

func defaultSyncSettings() SyncSettings {
	return SyncSettings{Base: "main", Branch: "data-sync", Upstream: "Yescrypt/ToolBook", Time: "21:00"}
}

func syncSettingFields(d *SyncSettings) map[string]*string {
	return map[string]*string{
		"sync.base":   &d.Base,
		"sync.branch": &d.Branch, "sync.upstream": &d.Upstream, "sync.time": &d.Time,
	}
}

// GetSyncSettings returns the stored sync settings over the built-in defaults.
func (s *Store) GetSyncSettings(ctx context.Context) (SyncSettings, error) {
	d := defaultSyncSettings()
	for key, p := range syncSettingFields(&d) {
		v, ok, err := s.GetSetting(ctx, key)
		if err != nil {
			return d, err
		}
		if ok {
			*p = v
		}
	}
	if v, ok, err := s.GetSetting(ctx, "sync.enabled"); err != nil {
		return d, err
	} else if ok {
		d.Enabled = v == "1"
	}
	return d, nil
}

// SetSyncSettings upserts only the fields present in patch.
func (s *Store) SetSyncSettings(ctx context.Context, patch map[string]string) error {
	var d SyncSettings
	known := syncSettingFields(&d)
	for name, v := range patch {
		if name == "enabled" {
			enabled := "0"
			if v == "1" || v == "true" {
				enabled = "1"
			}
			if err := s.SetSetting(ctx, "sync.enabled", enabled); err != nil {
				return err
			}
			continue
		}
		if _, ok := known["sync."+name]; !ok {
			return fmt.Errorf("store: unknown sync setting %q", name)
		}
		if err := s.SetSetting(ctx, "sync."+name, v); err != nil {
			return err
		}
	}
	return nil
}

// CatalogueEdit describes local work, whether or not it is still pending sync.
type CatalogueEdit struct {
	Slug         string `json:"slug"`
	Source       string `json:"source"`
	Commands     int    `json:"commands"`
	UploadedIcon bool   `json:"uploaded_icon"`
}

func (s *Store) CatalogueEdits(ctx context.Context) ([]CatalogueEdit, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT t.slug, t.source, t.icon_type='upload',
		 (SELECT COUNT(*) FROM commands c WHERE c.tool_slug=t.slug AND (c.source!='core' OR c.deleted=1)) AS edits
		FROM tools t WHERE t.deleted=0 AND (t.source!='core' OR edits>0)
		ORDER BY t.slug`)
	if err != nil {
		return nil, fmt.Errorf("store: catalogue edits: %w", err)
	}
	defer func() { _ = rows.Close() }()
	edits := []CatalogueEdit{}
	for rows.Next() {
		var edit CatalogueEdit
		if err := rows.Scan(&edit.Slug, &edit.Source, &edit.UploadedIcon, &edit.Commands); err != nil {
			return nil, err
		}
		edits = append(edits, edit)
	}
	return edits, rows.Err()
}
