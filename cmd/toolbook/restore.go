// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package main

import (
	"bytes"
	"context"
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
	raw, err := os.ReadFile(file)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}
	dbPath := filepath.Join(dir, "toolbook.db")

	if strings.HasSuffix(strings.ToLower(file), ".db") {
		if !bytes.HasPrefix(raw, []byte("SQLite format 3\x00")) {
			fmt.Fprintln(os.Stderr, "error: not a ToolBook database file")
			return 1
		}
		if _, err := os.Stat(dbPath); err == nil { // keep what is there
			keep := dbPath + ".before-restore-" + time.Now().Format("20060102-150405")
			if err := os.Rename(dbPath, keep); err != nil {
				fmt.Fprintln(os.Stderr, "error:", err)
				return 1
			}
			fmt.Println("previous database kept as", keep)
		}
		_ = os.Remove(dbPath + "-wal")
		_ = os.Remove(dbPath + "-shm")
		if err := os.WriteFile(dbPath, raw, 0o600); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			return 1
		}
		fmt.Println("restored database from", file)
		return 0
	}

	st, err := store.Open(dbPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}
	defer func() { _ = st.Close() }()
	rep, err := backup.Import(context.Background(), st, dir, raw, false)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}
	fmt.Printf("restored: %d tools added, %d updated, %d workflows, local data: %v, %d problems\n",
		rep.ToolsAdded, rep.ToolsUpdated, rep.WorkflowsAdded+rep.WorkflowsUpdated, rep.LocalOnlyRestored, len(rep.Errors))
	for _, e := range rep.Errors {
		fmt.Fprintf(os.Stderr, "  %+v\n", e)
	}
	return 0
}
