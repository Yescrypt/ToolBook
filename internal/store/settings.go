// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/Yescrypt/ToolBook/internal/placeholder"
)

// GetSetting reads one setting; ok is false when the key is unset.
func (s *Store) GetSetting(ctx context.Context, key string) (value string, ok bool, err error) {
	err = s.db.QueryRowContext(ctx, `SELECT value FROM settings WHERE key=?`, key).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("store: get setting: %w", err)
	}
	return value, true, nil
}

// SetSetting upserts one setting.
func (s *Store) SetSetting(ctx context.Context, key, value string) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO settings (key,value) VALUES (?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value`, key, value)
	if err != nil {
		return fmt.Errorf("store: set setting: %w", err)
	}
	return nil
}

func placeholderFields(d *placeholder.Defaults) map[string]*string {
	return map[string]*string{
		"port": &d.Port, "ports": &d.Ports, "wordlist": &d.Wordlist, "output": &d.Output,
		"lhost": &d.LHost, "lport": &d.LPort, "user": &d.User, "userlist": &d.UserList,
		"passlist": &d.PassList, "threads": &d.Threads,
	}
}

// GetPlaceholderDefaults returns the built-in defaults overridden by stored settings.
func (s *Store) GetPlaceholderDefaults(ctx context.Context) (placeholder.Defaults, error) {
	d := placeholder.DefaultSettings()
	for name, p := range placeholderFields(&d) {
		v, ok, err := s.GetSetting(ctx, "placeholder."+name)
		if err != nil {
			return d, err
		}
		if ok {
			*p = v
		}
	}
	return d, nil
}

// SetPlaceholderDefaults stores only the keys present in patch (short names, e.g. "port").
func (s *Store) SetPlaceholderDefaults(ctx context.Context, patch map[string]string) error {
	var d placeholder.Defaults
	known := placeholderFields(&d)
	for name, v := range patch {
		if _, ok := known[name]; !ok {
			return fmt.Errorf("store: unknown placeholder setting %q", name)
		}
		if err := s.SetSetting(ctx, "placeholder."+name, v); err != nil {
			return err
		}
	}
	return nil
}

// CompareAndSwapSetting saves value only if the setting still has the expected
// value. A nil previous means the setting must not exist.
func (s *Store) CompareAndSwapSetting(ctx context.Context, key string, previous *string, value string) (bool, error) {
	var result sql.Result
	var err error
	if previous == nil {
		result, err = s.db.ExecContext(ctx, `INSERT INTO settings (key,value) VALUES (?,?) ON CONFLICT(key) DO NOTHING`, key, value)
	} else {
		result, err = s.db.ExecContext(ctx, `UPDATE settings SET value=? WHERE key=? AND value=?`, value, key, *previous)
	}
	if err != nil {
		return false, fmt.Errorf("store: update setting: %w", err)
	}
	n, err := result.RowsAffected()
	return n == 1, err
}
