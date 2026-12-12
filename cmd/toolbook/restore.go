// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Yescrypt/ToolBook/internal/app"
	"github.com/Yescrypt/ToolBook/internal/backup"
	"github.com/Yescrypt/ToolBook/internal/store"
)

// runRestore brings back a backup .zip (Settings → Download backup) or an
// automatic snapshot (.db from <data dir>/backups/). Stop ToolBook first.
func runRestore(args []string) int {
	fs := flag.NewFlagSet("restore", flag.ExitOnError)
	dataDir := fs.String("data-dir", "", "data directory (default: OS config dir)")
	if err := fs.Parse(args); err != nil || fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "Usage: toolbook restore [--data-dir DIR] FILE.zip|FILE.db   (stop ToolBook first)")
		return 1
	}
	file := fs.Arg(0)
	dir := *dataDir
	if dir == "" {
		d, err := app.DefaultDataDir()
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			return 1
		}
		dir = d
	} else if err := app.EnsureDataDir(dir); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}
	unlock, err := lockProfile(dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}
	defer unlock()
	if readPID(dir) != 0 {
		fmt.Fprintln(os.Stderr, "error: stop ToolBook before restoring this profile")
		return 1
	}
	dbPath := filepath.Join(dir, "toolbook.db")
	if strings.HasSuffix(strings.ToLower(file), ".db") {
		if err := restoreDatabase(context.Background(), file, dbPath); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			return 1
		}
		fmt.Println("restored database from", file)
		return 0
	}
	archive, err := os.Open(file)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}

	defer func() { _ = archive.Close() }()
	info, err := archive.Stat()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}

	st, err := store.Open(dbPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}
	defer func() { _ = st.Close() }()
	rep, err := backup.ImportFrom(context.Background(), st, dir, archive, info.Size(), false)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}
	fmt.Printf("restored: %d tools added, %d updated, %d workflows, local data: %v, %d problems\n",
		rep.ToolsAdded, rep.ToolsUpdated, rep.WorkflowsAdded+rep.WorkflowsUpdated, rep.LocalOnlyRestored, len(rep.Errors))
	for _, e := range rep.Errors {
		fmt.Fprintf(os.Stderr, "  %+v\n", e)
	}
	if len(rep.Errors) > 0 {
		return 1
	}
	return 0
}

func restoreDatabase(ctx context.Context, source, destination string) error {
	stage, err := os.MkdirTemp(filepath.Dir(destination), ".toolbook-restore-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(stage) }()
	candidate := filepath.Join(stage, "toolbook.db")
	if err := copyProfileFile(source, candidate); err != nil {
		return err
	}
	if err := store.CheckSnapshot(ctx, candidate); err != nil {
		return err
	}
	if _, err := os.Stat(destination); err == nil {
		// Open and close the current store to checkpoint any recoverable WAL.
		keep := destination + ".before-restore-" + time.Now().UTC().Format("20060102-150405.000000000")
		previous, openErr := store.Open(destination)
		if openErr != nil {
			// Preserve a corrupt original as well. The sidecar check below
			// prevents replacement if it still has a separate WAL.
			if err := copyProfileFile(destination, keep); err != nil {
				return errors.Join(openErr, err)
			}
		} else {
			snapshotErr := previous.Snapshot(ctx, keep)
			closeErr := previous.Close()
			if err := errors.Join(snapshotErr, closeErr); err != nil {
				return err
			}
		}
		_ = os.Chmod(keep, 0o600)
		fmt.Println("previous database kept as", keep)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	for _, suffix := range []string{"-wal", "-shm"} {
		if _, err := os.Stat(destination + suffix); !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("database sidecar %s still exists, repair or checkpoint the original database first", suffix)
		}
	}
	return os.Rename(candidate, destination)
}
