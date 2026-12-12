// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

// Command toolbook is the ToolBook CLI entry point (serve, version, …).
package main

import (
	"context"
	"crypto/rand"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"syscall"
	"time"

	"github.com/Yescrypt/ToolBook/internal/app"
	"github.com/Yescrypt/ToolBook/internal/backup"
	"github.com/Yescrypt/ToolBook/internal/coredata"
	"github.com/Yescrypt/ToolBook/internal/exporter"
	"github.com/Yescrypt/ToolBook/internal/importer"
	"github.com/Yescrypt/ToolBook/internal/security"
	"github.com/Yescrypt/ToolBook/internal/server"
	"github.com/Yescrypt/ToolBook/internal/store"
	"github.com/Yescrypt/ToolBook/internal/sync"
	"github.com/Yescrypt/ToolBook/internal/update"
	"github.com/Yescrypt/ToolBook/internal/validate"
	"github.com/Yescrypt/ToolBook/internal/version"
	"github.com/oklog/ulid/v2"
)

func main() {
	if len(os.Args) < 2 { // plain `toolbook`: start (in the background where possible) and open the browser
		if defaultBackground() {
			os.Exit(runStart(nil))
		}
		os.Exit(runServe([]string{"--open"}))
	}

	switch os.Args[1] {
	case "start":
		os.Exit(runStart(os.Args[2:]))
	case "desktop":
		p, err := app.InstallDesktopEntry()
		if err != nil {
			fmt.Fprintln(os.Stderr, "toolbook:", err)
			os.Exit(1)
		}
		fmt.Println("Added to the application menu:", p)
		os.Exit(0)
	case "stop":
		os.Exit(runStop(os.Args[2:]))
	case "status":
		os.Exit(runStatus(os.Args[2:]))
	case "serve":
		os.Exit(runServe(os.Args[2:]))
	case "validate":
		os.Exit(runValidate(os.Args[2:]))
	case "backup":
		os.Exit(runBackup(os.Args[2:]))
	case "restore":
		os.Exit(runRestore(os.Args[2:]))
	case "export":
		os.Exit(runExport(os.Args[2:]))
	case "sync":
		os.Exit(runSync(os.Args[2:]))
	case "new-id":
		fmt.Println(ulid.MustNew(ulid.Timestamp(time.Now()), ulid.Monotonic(rand.Reader, 0)).String())
	case "version", "--version":
		fmt.Println(version.Banner())
	case "help", "-h", "--help":
		printHelp()
	default:
		usage()
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "ToolBook — "+version.Author)
	fmt.Fprintln(os.Stderr, "Usage: toolbook <start|stop|status|serve|backup|restore|export|validate|sync|new-id|version|help> [flags]")
}

// printHelp mirrors the OS-aware cheat-sheet in Settings → Help
// (web/src/app/settings/HelpSection.tsx), for anyone working from a terminal.
func printHelp() {
	fmt.Println("ToolBook — " + version.Author)
	fmt.Println()
	fmt.Println(bold("Run:"))
	cmdLine("toolbook", "Start in the background and open the browser")
	cmdLine("toolbook start --app", "Start and open as a standalone app window")
	if runtime.GOOS != "windows" {
		cmdLine("toolbook desktop", "Add a shortcut to the application menu")
	}
	cmdLine("toolbook stop", "Stop the background server")
	cmdLine("toolbook status", "Check whether it's running")
	cmdLine("toolbook start --port 8080", "Use a different port")
	fmt.Println()
	fmt.Println(bold("Update:"))
	if runtime.GOOS == "windows" {
		fmt.Println("  irm https://raw.githubusercontent.com/Yescrypt/ToolBook/main/install.ps1 | iex")
		fmt.Println("                                Reinstall with the latest version")
	} else {
		cmdLine("sudo apt update && sudo apt upgrade", "Update via the apt repo")
	}
	cmdLine("toolbook version", "Show the installed version")
	fmt.Println()
	fmt.Println(bold("Data:"))
	cmdLine("toolbook backup NEW_DIRECTORY", "Copy the stopped profile, including PDFs and target files")
	cmdLine("toolbook restore FILE.zip", "Restore from a backup")
	cmdLine("toolbook sync", "Back up catalogue and local records to your private GitHub repo")
	cmdLine("toolbook sync --share", "Share your new/changed tools as a pull request")
	cmdLine("toolbook export data/", "Add your new tools/workflows and uploaded icons to repo files")
	cmdLine("toolbook validate data/", "Validate tool/workflow JSON files")
	fmt.Println()
	fmt.Println(bold("Data directory:"))
	fmt.Println("  Linux:   ~/.config/ToolBook/")
	fmt.Println("  macOS:   ~/Library/Application Support/ToolBook/")
	fmt.Println("  Windows: %AppData%\\ToolBook\\")
}

func runServe(args []string) int {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	port := fs.Int("port", 7777, "listen port (127.0.0.1 only)")
	dataDir := fs.String("data-dir", "", "data directory (default: OS config dir)")
	dataDirRepo := fs.String("data-dir-repo", "", "load data/*.json from this repo path on start (dev)")
	open := fs.Bool("open", false, "open the browser on start")
	if err := fs.Parse(args); err != nil {
		return 1
	}

	log := slog.New(slog.NewTextHandler(os.Stderr, nil))

	dir := *dataDir
	if dir == "" {
		d, err := app.DefaultDataDir()
		if err != nil {
			log.Error("resolve data dir", "error", err)
			return 1
		}
		dir = d
	} else if err := app.EnsureDataDir(dir); err != nil {
		log.Error("prepare data dir", "error", err)
		return 1
	}

	dir, err := filepath.Abs(dir)
	if err != nil {
		log.Error("resolve profile path", "error", err)
		return 1
	}
	unlock, err := lockProfile(dir)
	if err != nil {
		log.Error("lock profile", "error", err)
		return 1
	}
	defer unlock()

	st, err := store.Open(filepath.Join(dir, "toolbook.db"))
	if err != nil {
		log.Error("open store", "error", err)
		return 1
	}
	defer func() { _ = st.Close() }()

	if *dataDirRepo != "" {
		if err := importer.Dir(context.Background(), st, filepath.Join(*dataDirRepo, "data")); err != nil {
			log.Error("import data-dir-repo", "error", err)
			return 1
		}
	} else if changed, err := importer.SyncCore(context.Background(), st, coredata.FS()); err != nil {
		log.Error("load built-in data", "error", err)
		return 1
	} else if changed {
		log.Info("built-in tools and commands updated (your own entries were kept)")
	}

	host := app.ListenHost()
	addr := net.JoinHostPort(host, fmt.Sprintf("%d", *port))

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Error("listen", "addr", addr, "error", err)
		return 1
	}

	var devOrigins map[string]struct{}
	if *dataDirRepo != "" {
		devOrigins = app.DevOrigins()
	}

	_ = os.WriteFile(pidPath(dir), []byte(strconv.Itoa(os.Getpid())), 0o600)
	defer func() { _ = os.Remove(pidPath(dir)) }()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	snapshotDone := make(chan struct{})
	go func() {
		defer close(snapshotDone)
		ticker := time.NewTicker(time.Hour)
		defer ticker.Stop()
		for {
			if p, err := backup.AutoSnapshot(ctx, st, dir, time.Now()); err != nil && ctx.Err() == nil {
				log.Warn("automatic backup copy failed", "error", err)
			} else if p != "" {
				log.Info("database copy saved", "file", p)
			}
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
	defer func() {
		stop()
		<-snapshotDone
	}()

	sync.TokenDir = dir
	syncSvc := sync.NewService(st, dir, log)
	syncSvc.Start(ctx)

	updater := update.New(version.Version)
	assets := app.WebAssets()
	hashes := server.LoadHashes(assets)
	secSvc := security.New(assets)
	secSvc.Start(ctx, dir, func(ctx context.Context) bool {
		value, _, err := st.GetSetting(ctx, security.AutoCheckKey)
		return err == nil && value != "false"
	})
	srv := server.New(server.Config{
		Addr:         addr,
		AllowedHosts: app.AllowedHosts(*port),
		DevOrigins:   devOrigins,
		Version:      version.Version,
		Store:        st,
		DataDir:      dir,
		Sync:         syncSvc,
		Update:       updater,
		Security:     secSvc,
		OnUpdated:    func() { restartOnNewBinary(*port) },
	}, assets, hashes, log)
	httpSrv := srv.HTTPServer()

	fmt.Println(version.Banner())
	fmt.Printf("ToolBook http://%s (data: %s)\n", addr, dir)
	if *open {
		app.OpenBrowser("http://" + addr)
	}
	go announceUpdate(ctx, st, updater)

	errCh := make(chan error, 1)
	go func() {
		errCh <- httpSrv.Serve(ln)
	}()

	select {
	case err := <-errCh:
		if err != nil && err != http.ErrServerClosed {
			log.Error("serve", "error", err)
			return 1
		}
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := httpSrv.Shutdown(shutdownCtx); err != nil {
			log.Error("graceful shutdown", "error", err)
		}
	}
	return 0
}

func runValidate(args []string) int {
	fs := flag.NewFlagSet("validate", flag.ExitOnError)
	baseDir := fs.String("base-dir", "", "also flag E_ID_CHANGED by comparing against this directory — a plain,\n"+
		"already-checked-out copy of the PR base's data/ (CI produces it itself,\n"+
		"e.g. via `git show origin/main:data > ...`; this command never execs git)")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	paths := fs.Args()
	if len(paths) == 0 {
		fmt.Fprintln(os.Stderr, "Usage: toolbook validate [--base-dir DIR] PATH...")
		return 1
	}
	opts, err := validate.DefaultOptions()
	if err != nil {
		fmt.Fprintln(os.Stderr, "validate: load ci/ lists:", err)
		return 1
	}
	var lines []string
	failed := false
	for _, p := range paths {
		rep, err := validate.Dir(p, opts)
		if err != nil {
			fmt.Fprintln(os.Stderr, "validate:", err)
			return 1
		}
		if *baseDir != "" {
			idFindings, err := validate.CompareBase(p, *baseDir)
			if err != nil {
				fmt.Fprintln(os.Stderr, "validate:", err)
				return 1
			}
			rep.Findings = append(rep.Findings, idFindings...)
		}
		for _, f := range rep.Findings {
			lines = append(lines, f.String())
		}
		failed = failed || rep.HasErrors()
	}
	sort.Strings(lines)
	for _, l := range lines {
		fmt.Println(l)
	}
	if failed {
		return 1
	}
	return 0
}

// runExport merges the local library into a repo data/ dir: new tools and
// workflows, plus uploaded icons (scripts/publish.sh runs it before a release).
func runExport(args []string) int {
	fs := flag.NewFlagSet("export", flag.ExitOnError)
	dataDir := fs.String("data-dir", "", "data directory (default: OS config dir)")
	includeAddedCommands := fs.Bool("include-added-commands", false, "append locally created commands to existing catalogue tools")
	if err := fs.Parse(args); err != nil || fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "Usage: toolbook export [--data-dir DIR] [--include-added-commands] OUT_DIR")
		return 2
	}
	dir := *dataDir
	if dir == "" {
		d, err := app.DefaultDataDir()
		if err != nil {
			fmt.Fprintln(os.Stderr, "export: resolve data dir:", err)
			return 1
		}
		dir = d
	}
	st, err := store.Open(filepath.Join(dir, "toolbook.db"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "export: open store:", err)
		return 1
	}
	defer func() { _ = st.Close() }()
	r, err := exporter.Merge(context.Background(), st, dir, fs.Arg(0), *includeAddedCommands)
	if err != nil {
		fmt.Fprintln(os.Stderr, "export:", err)
		return 1
	}
	fmt.Printf("export: %d new tools, %d new workflows, %d icons, %d commands added to existing tools in %s\n", r.NewTools, r.NewWorkflows, r.Icons, r.AddedCommands, fs.Arg(0))
	return 0
}

// runSync runs one sync pass and exits — for cron/systemd timer/Task
// Scheduler setups (SPEC §13.2), as an alternative to the in-app scheduler.
func runSync(args []string) int {
	fs := flag.NewFlagSet("sync", flag.ExitOnError)
	dataDir := fs.String("data-dir", "", "data directory (default: OS config dir)")
	share := fs.Bool("share", false, "share new/changed tools as a pull request instead of backing up")
	if err := fs.Parse(args); err != nil {
		return 1
	}

	dir := *dataDir
	if dir == "" {
		d, err := app.DefaultDataDir()
		if err != nil {
			fmt.Fprintln(os.Stderr, "sync: resolve data dir:", err)
			return 1
		}
		dir = d
	}

	st, err := store.Open(filepath.Join(dir, "toolbook.db"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "sync: open store:", err)
		return 1
	}
	defer func() { _ = st.Close() }()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	sync.TokenDir = dir
	svc := sync.NewService(st, dir, nil)
	if *share {
		cfg, err := svc.ShareConfig(ctx)
		if err != nil {
			fmt.Fprintln(os.Stderr, "sync:", err)
			return 1
		}
		res, err := sync.Run(ctx, st, cfg)
		if err != nil {
			fmt.Fprintln(os.Stderr, "sync:", err)
			return 1
		}
		switch res.Status {
		case sync.StatusNoChanges:
			fmt.Println("sync: nothing new to share")
		case sync.StatusSuccess:
			fmt.Printf("sync: shared, PR %s\n", res.PRURL)
		default:
			fmt.Fprintln(os.Stderr, "sync: failed:", res.Message)
			return 1
		}
		return 0
	}
	res, err := svc.BackupNow(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, "sync: backup failed:", err)
		return 1
	}
	if res.Status == sync.StatusNoChanges {
		fmt.Println("sync: backup is already up to date,", res.RepoURL)
	} else {
		fmt.Printf("sync: backed up %d file(s) to %s\n", res.Files, res.RepoURL)
	}
	return 0
}

// announceUpdate prints a one-line hint when a newer release exists (unless
// the user switched the check off in Settings).
func announceUpdate(ctx context.Context, st *store.Store, u *update.Service) {
	if v, ok, err := st.GetSetting(ctx, "update.check"); err == nil && ok && v == "0" {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	info := u.Check(ctx, false)
	if !info.Available {
		return
	}
	fmt.Printf("\n  ★ New version available: v%s (you have v%s)\n", info.Latest, info.Current)
	if info.Command != "" {
		fmt.Printf("    Update:  %s\n", info.Command)
	} else {
		fmt.Println("    Update with one click in the app (banner at the top).")
	}
}
