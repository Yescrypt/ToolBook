// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/Yescrypt/ToolBook/internal/app"
	"github.com/Yescrypt/ToolBook/internal/version"
)

const bigName = `
 _____           _ ____              _
|_   _|__   ___ | | __ )  ___   ___ | | __
  | |/ _ \ / _ \| |  _ \ / _ \ / _ \| |/ /
  | | (_) | (_) | | |_) | (_) | (_) |   <
  |_|\___/ \___/|_|____/ \___/ \___/|_|\_\`

func pidPath(dir string) string  { return filepath.Join(dir, "toolbook.pid") }
func logPath(dir string) string  { return filepath.Join(dir, "toolbook.log") }
func lockPath(dir string) string { return filepath.Join(dir, "toolbook.lock") }

// acquireLock serializes start/stop so two invocations racing (e.g. "tbook"
// and "toolbook" run at nearly the same time - they are the same binary) can't
// both act on the old server at once: one would read a pid the other already
// killed ("process already finished"), or worse, kill the replacement the
// other just started. The loser waits; by the time it gets the lock, the
// winner's result is already in place. A lock file older than the longest
// start can take is treated as left over from a crash and reclaimed.
func acquireLock(dir string) (func(), error) {
	path := lockPath(dir)
	deadline := time.Now().Add(45 * time.Second)
	for {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			_, _ = f.WriteString(strconv.Itoa(os.Getpid()))
			_ = f.Close()
			return func() { _ = os.Remove(path) }, nil
		}
		if !os.IsExist(err) {
			return nil, err
		}
		if fi, serr := os.Stat(path); serr == nil && time.Since(fi.ModTime()) > 45*time.Second {
			_ = os.Remove(path)
			continue
		}
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("another toolbook start/stop is already in progress; try again in a moment")
		}
		time.Sleep(200 * time.Millisecond)
	}
}

// running asks the local server for its health; true only for a ToolBook answer.
func running(port int) (ver string, ok bool) {
	c := http.Client{Timeout: 700 * time.Millisecond}
	resp, err := c.Get("http://" + net.JoinHostPort(app.ListenHost(), strconv.Itoa(port)) + "/api/v1/health")
	if err != nil {
		return "", false
	}
	defer func() { _ = resp.Body.Close() }()
	var h struct{ Status, Version string }
	if json.NewDecoder(resp.Body).Decode(&h) != nil || h.Status != "ok" {
		return "", false
	}
	return h.Version, true
}

func readPID(dir string) int {
	b, err := os.ReadFile(pidPath(dir))
	if err != nil {
		return 0
	}
	n, _ := strconv.Atoi(strings.TrimSpace(string(b)))
	return n
}

func dataDirOrExit() (string, bool) {
	dir, err := app.DefaultDataDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, "toolbook:", err)
		return "", false
	}
	if err := app.EnsureDataDir(dir); err != nil {
		fmt.Fprintln(os.Stderr, "toolbook:", err)
		return "", false
	}
	return dir, true
}

// runStart starts the server in the background (unless it already runs),
// shows the banner and opens the browser. The terminal is free afterwards.
func runStart(args []string) int {
	fs := flag.NewFlagSet("start", flag.ExitOnError)
	port := fs.Int("port", 7777, "listen port (127.0.0.1 only)")
	noOpen := fs.Bool("no-open", false, "do not open the browser")
	appWin := fs.Bool("app", false, "open in a standalone app window (Chrome/Edge/Chromium) instead of a browser tab")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	url := "http://" + net.JoinHostPort(app.ListenHost(), strconv.Itoa(*port))
	fmt.Println(bigName)
	fmt.Println("  Local, copy-only command reference · by " + version.Author)

	dir, ok := dataDirOrExit()
	if !ok {
		return 1
	}
	release, err := acquireLock(dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "toolbook:", err)
		return 1
	}
	defer release()

	ver, up := running(*port)
	if up && ver != version.Version {
		// an older (or newer) build is still serving: replace it so the user always sees this version
		if err := stopServer(dir, *port); err != nil {
			fmt.Printf("\n  An older ToolBook (%s) is still running and could not be replaced: %v\n", ver, err)
		} else {
			fmt.Printf("\n  Replaced the running ToolBook %s with %s.\n", ver, version.Version)
			up = false
		}
	}
	if up {
		fmt.Printf("\n  %s %s  %s\n", green("✔ Already running:"), bold(url), dim("("+ver+")"))
	} else {
		exe, err := os.Executable()
		if err != nil {
			fmt.Fprintln(os.Stderr, "toolbook:", err)
			return 1
		}
		logf, err := os.OpenFile(logPath(dir), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
		if err != nil {
			fmt.Fprintln(os.Stderr, "toolbook:", err)
			return 1
		}
		defer func() { _ = logf.Close() }()
		cmd := exec.Command(exe, "serve", "--port", strconv.Itoa(*port))
		cmd.Stdout, cmd.Stderr = logf, logf
		detach(cmd)
		if err := cmd.Start(); err != nil {
			fmt.Fprintln(os.Stderr, "toolbook: could not start:", err)
			return 1
		}
		exited := make(chan struct{})
		go func() { _ = cmd.Wait(); close(exited) }()
		// The first start after an update re-imports the built-in library, which
		// can take a while: wait as long as the server process is alive.
		deadline, slow := time.After(3*time.Minute), time.After(4*time.Second)
		for ready := false; !ready; {
			select {
			case <-exited:
				fmt.Fprintln(os.Stderr, "\n  "+warn("ToolBook stopped while starting.")+" Last lines of "+logPath(dir)+":")
				fmt.Fprintln(os.Stderr, logTail(logPath(dir), 8))
				return 1
			case <-deadline:
				fmt.Fprintln(os.Stderr, "\n  "+warn("ToolBook is still starting.")+" Check in a moment with  "+cyan("toolbook status")+"  · log: "+logPath(dir))
				printQuickCommands()
				return 1
			case <-slow:
				fmt.Println("\n  " + dim("Updating the built-in library (first start after an update) — this can take a minute…"))
			case <-time.After(200 * time.Millisecond):
				_, ready = running(*port)
			}
		}
		fmt.Printf("\n  %s %s\n", green("✔ Started:"), bold(url))
	}
	if !*noOpen {
		if *appWin {
			app.OpenAppWindow(url)
		} else {
			app.OpenBrowser(url)
		}
	}
	printQuickCommands()
	return 0
}

// logTail returns the last n lines of the log, indented, for start errors.
func logTail(path string, n int) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return "    (no log)"
	}
	lines := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return "    " + strings.Join(lines, "\n    ")
}

func runStatus(args []string) int {
	fs := flag.NewFlagSet("status", flag.ExitOnError)
	port := fs.Int("port", 7777, "port to check")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	if ver, ok := running(*port); ok {
		fmt.Printf("ToolBook %s is running: http://%s\n", ver, net.JoinHostPort(app.ListenHost(), strconv.Itoa(*port)))
		return 0
	}
	fmt.Println("ToolBook is not running. Start it with: toolbook")
	return 1
}

func runStop(args []string) int {
	fs := flag.NewFlagSet("stop", flag.ExitOnError)
	port := fs.Int("port", 7777, "port to check")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	dir, ok := dataDirOrExit()
	if !ok {
		return 1
	}
	release, err := acquireLock(dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "toolbook:", err)
		return 1
	}
	defer release()

	if _, up := running(*port); !up {
		_ = os.Remove(pidPath(dir))
		fmt.Println("ToolBook is not running.")
		return 0
	}
	if err := stopServer(dir, *port); err != nil {
		fmt.Fprintln(os.Stderr, "toolbook:", err)
		return 1
	}
	fmt.Println("ToolBook stopped.")
	return 0
}

// stopServer ends the background server recorded in the pid file and waits until it is gone.
// Call this only while holding acquireLock(dir), so the pid file can't be
// rewritten underneath it by a concurrent start/stop.
func stopServer(dir string, port int) error {
	pid := readPID(dir)
	if pid <= 0 {
		return fmt.Errorf("it is running, but not under a background start (press Ctrl+C in its window)")
	}
	if p, err := os.FindProcess(pid); err != nil || terminate(p) != nil {
		// the pid file was already stale (e.g. left behind by an earlier
		// crash that skipped cleanup) - nothing to signal under it, so drop
		// it and fall through to check whether the port is still held by
		// something else instead of reporting a confusing "already finished"
		_ = os.Remove(pidPath(dir))
	}
	for i := 0; i < 50; i++ {
		if _, up := running(port); !up {
			_ = os.Remove(pidPath(dir))
			return nil
		}
		time.Sleep(200 * time.Millisecond)
	}
	return fmt.Errorf("it is still running; try again")
}

// defaultBackground: plain `toolbook` detaches everywhere except Windows, where
// a double-clicked .exe has no terminal to give back (its window is the app).
func defaultBackground() bool { return runtime.GOOS != "windows" }

// restartOnNewBinary hands over to the freshly installed binary after a
// one-click update: `start` sees this (older) server still running, stops it
// and starts the new one, exactly like running `toolbook` by hand.
func restartOnNewBinary(port int) {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	cmd := exec.Command(exe, "start", "--no-open", "--port", strconv.Itoa(port))
	detach(cmd)
	if cmd.Start() == nil {
		_ = cmd.Process.Release()
	}
}
