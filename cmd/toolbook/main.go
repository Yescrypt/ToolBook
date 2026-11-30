// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026 outis (Yescrypt). MIT License.

// Command toolbook is the ToolBook CLI entry point (serve, version, …).
package main

import (
	"context"
	"crypto/rand"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sort"
	"syscall"
	"time"

	"github.com/Yescrypt/ToolBook/internal/app"
	"github.com/Yescrypt/ToolBook/internal/server"
	"github.com/Yescrypt/ToolBook/internal/validate"
	"github.com/Yescrypt/ToolBook/internal/version"
	"github.com/oklog/ulid/v2"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "serve":
		os.Exit(runServe(os.Args[2:]))
	case "validate":
		os.Exit(runValidate(os.Args[2:]))
	case "new-id":
		fmt.Println(ulid.MustNew(ulid.Timestamp(time.Now()), ulid.Monotonic(rand.Reader, 0)).String())
	case "version", "--version":
		fmt.Println(version.Banner())
	default:
		usage()
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "ToolBook — "+version.Author)
	fmt.Fprintln(os.Stderr, "Usage: toolbook <serve|validate|new-id|version> [flags]")
}

func runServe(args []string) int {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	port := fs.Int("port", 7777, "listen port (127.0.0.1 only)")
	dataDir := fs.String("data-dir", "", "data directory (default: OS config dir)")
	// shortcut: --open and --data-dir-repo are accepted but not wired up yet
	// (no browser store/importer exists before P1/P2); upgrade once those land.
	_ = fs.Bool("open", false, "open the browser on start")
	_ = fs.String("data-dir-repo", "", "load data/*.json from this repo path instead of embedded seed data (dev)")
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

	host := app.ListenHost()
	addr := net.JoinHostPort(host, fmt.Sprintf("%d", *port))

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Error("listen", "addr", addr, "error", err)
		return 1
	}

	assets := app.WebAssets()
	hashes := server.LoadHashes(assets)
	srv := server.New(server.Config{
		Addr:         addr,
		AllowedHosts: app.AllowedHosts(*port),
		Version:      version.Version,
	}, assets, hashes, log)
	httpSrv := srv.HTTPServer()

	fmt.Println(version.Banner())
	fmt.Printf("ToolBook http://%s (data: %s)\n", addr, dir)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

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

// loadList opens a ci/ list file; a missing file is skipped (nil, nil).
func loadList[T any](path string, load func(io.Reader) (T, error)) (T, error) {
	var zero T
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return zero, nil
	}
	if err != nil {
		return zero, err
	}
	defer func() { _ = f.Close() }()
	return load(f)
}

func runValidate(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "Usage: toolbook validate PATH...")
		return 1
	}
	var opts validate.Options
	var err error
	if opts.AllowedDomains, err = loadList("ci/allowed-domains.txt", validate.LoadAllowedDomains); err != nil {
		fmt.Fprintln(os.Stderr, "validate: allowed-domains:", err)
		return 1
	}
	if opts.Forbidden, err = loadList("ci/forbidden-patterns.txt", validate.LoadForbiddenPatterns); err != nil {
		fmt.Fprintln(os.Stderr, "validate: forbidden-patterns:", err)
		return 1
	}
	var lines []string
	failed := false
	for _, p := range args {
		rep, err := validate.Dir(p, opts)
		if err != nil {
			fmt.Fprintln(os.Stderr, "validate:", err)
			return 1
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
