// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/Yescrypt/ToolBook/internal/app"
	"github.com/Yescrypt/ToolBook/internal/model"
	"github.com/Yescrypt/ToolBook/internal/store"
)

// The profile lock lasts as long as the open handle, including server shutdown.
func lockProfile(dir string) (func(), error) {
	file, err := os.OpenFile(filepath.Join(dir, "profile.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := lockProfileFile(file); err != nil {
		_ = file.Close()
		return nil, fmt.Errorf("profile is in use (%w). Stop ToolBook and try again", err)
	}
	return func() { _ = file.Close() }, nil
}

func runBackup(args []string) int {
	fs := flag.NewFlagSet("backup", flag.ContinueOnError)
	dataDir := fs.String("data-dir", "", "source profile directory (default: OS config directory)")
	if err := fs.Parse(args); err != nil || fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "Usage: toolbook backup [--data-dir DIR] NEW_BACKUP_DIRECTORY")
		return 1
	}
	dir := *dataDir
	if dir == "" {
		var err error
		dir, err = app.DefaultDataDir()
		if err != nil {
			fmt.Fprintln(os.Stderr, "backup:", err)
			return 1
		}
	}
	if err := backupProfile(context.Background(), dir, fs.Arg(0)); err != nil {
		fmt.Fprintln(os.Stderr, "backup:", err)
		return 1
	}
	fmt.Println("Saved complete local profile to", fs.Arg(0))
	return 0
}

func backupProfile(ctx context.Context, source, destination string) error {
	source, err := filepath.Abs(source)
	if err != nil {
		return err
	}
	unlock, err := lockProfile(source)
	if err != nil {
		return err
	}
	defer unlock()
	// Older releases write a PID but do not yet acquire the profile lock.
	if readPID(source) != 0 {
		return fmt.Errorf("server PID file exists in %s. Stop ToolBook before copying this profile", source)
	}
	db := filepath.Join(source, "toolbook.db")
	if _, err := os.Stat(db); err != nil {
		return err
	}
	if _, err := os.Lstat(destination); !os.IsNotExist(err) {
		return fmt.Errorf("backup destination must be a new directory: %s", destination)
	}
	stage, err := os.MkdirTemp(filepath.Dir(destination), ".toolbook-backup-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(stage) }()

	snapshot := filepath.Join(stage, "toolbook.db")
	if err := store.SnapshotFile(ctx, db, snapshot); err != nil {
		return err
	}
	if err := store.CheckSnapshot(ctx, snapshot); err != nil {
		return err
	}
	// Tokens and transient state live outside this explicit allowlist.
	if err := copyProfileFiles(ctx, source, stage, snapshot); err != nil {
		return err
	}
	if err := writeProfileChecksums(stage); err != nil {
		return err
	}
	if _, err := os.Lstat(destination); !os.IsNotExist(err) {
		return fmt.Errorf("backup destination must be a new directory: %s", destination)
	}
	return os.Rename(stage, destination)
}

func copyProfileFiles(ctx context.Context, source, stage, snapshot string) (result error) {
	saved, err := store.Open(snapshot)
	if err != nil {
		return err
	}
	defer func() { result = errors.Join(result, saved.Close()) }()
	books, err := saved.ExternalBookFiles(ctx)
	if err != nil {
		return err
	}
	for _, name := range books {
		if !filepath.IsLocal(name) || filepath.Base(name) != name {
			return fmt.Errorf("invalid book storage filename %q", name)
		}
		if err := copyProfileFile(filepath.Join(app.BooksDir(source), name), filepath.Join(stage, "books", name)); err != nil {
			return err
		}
	}

	icons := filepath.Join(source, "uploads", "icons")
	if _, err := os.Stat(icons); err == nil {
		out := filepath.Join(stage, "uploads", "icons")
		if err := os.MkdirAll(out, 0o700); err != nil {
			return err
		}
		if err := os.CopyFS(out, os.DirFS(icons)); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}

	targets, err := saved.ListTargets(ctx)
	if err != nil {
		return err
	}
	copiedTargets := map[string]bool{}
	for _, target := range targets {
		if target.Kind != model.TargetFile {
			continue
		}
		original := app.TargetFilePath(source, target.Value)
		if !filepath.IsAbs(original) {
			return fmt.Errorf("missing managed file path for target %d", target.ID)
		}
		name := filepath.Base(original)
		if filepath.Clean(original) != filepath.Join(source, "targets", name) ||
			!filepath.IsLocal(name) || strings.ToLower(filepath.Ext(name)) != ".txt" {
			return fmt.Errorf("invalid file target %d", target.ID)
		}
		relative := "targets/" + name
		if !copiedTargets[name] {
			if err := copyProfileFile(original, filepath.Join(stage, filepath.FromSlash(relative))); err != nil {
				return err
			}
			copiedTargets[name] = true
		}
		if err := saved.SetTargetFileReference(ctx, target.ID, relative); err != nil {
			return err
		}
	}
	return nil
}

func copyProfileFile(source, destination string) error {
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	info, err := in.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s is not a regular file", source)
	}
	if err := os.MkdirAll(filepath.Dir(destination), 0o700); err != nil {
		return err
	}
	out, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	_, writeErr := io.Copy(out, in)
	if writeErr == nil {
		writeErr = out.Sync()
	}
	closeErr := out.Close()
	if writeErr != nil {
		return writeErr
	}
	return closeErr
}

func writeProfileChecksums(root string) error {
	var lines strings.Builder
	if err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		name, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		name = filepath.ToSlash(name)
		if strings.ContainsAny(name, "\r\n\\") || !entry.Type().IsRegular() {
			return fmt.Errorf("cannot catalogue profile file %q", name)
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer func() { _ = in.Close() }()
		hash := sha256.New()
		if _, err := io.Copy(hash, in); err != nil {
			return err
		}
		_, err = fmt.Fprintf(&lines, "%x  %s\n", hash.Sum(nil), name)
		return err
	}); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(root, "SHA256SUMS"), []byte(lines.String()), 0o600)
}
