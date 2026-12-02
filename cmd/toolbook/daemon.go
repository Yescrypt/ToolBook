// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 outis (Yescrypt). MIT License.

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

func pidPath(dir string) string { return filepath.Join(dir, "toolbook.pid") }
func logPath(dir string) string { return filepath.Join(dir, "toolbook.log") }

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
	if err := fs.Parse(args); err != nil {
		return 1
	}
	url := "http://" + net.JoinHostPort(app.ListenHost(), strconv.Itoa(*port))
	fmt.Println(bigName)
	fmt.Println("  Local, copy-only command reference · by " + version.Author)

	if ver, ok := running(*port); ok {
		fmt.Printf("\n  Already running (%s): %s\n", ver, url)
	} else {
		dir, ok := dataDirOrExit()
		if !ok {
			return 1
		}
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
		_ = cmd.Process.Release()
		for i := 0; i < 50; i++ { // up to ~10 s: first start imports the built-in data
			if _, ok := running(*port); ok {
				break
			}
			time.Sleep(200 * time.Millisecond)
		}
		if _, ok := running(*port); !ok {
			fmt.Fprintf(os.Stderr, "\n  ToolBook did not start. See the log: %s\n", logPath(dir))
			return 1
		}
		fmt.Printf("\n  Started in the background: %s\n", url)
	}
	if !*noOpen {
		app.OpenBrowser(url)
	}
	fmt.Println("  Closed the tab? Run  toolbook  again.   Stop:  toolbook stop   ·   Status:  toolbook status")
	return 0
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
	if _, up := running(*port); !up {
		_ = os.Remove(pidPath(dir))
		fmt.Println("ToolBook is not running.")
		return 0
	}
	pid := readPID(dir)
	if pid <= 0 {
		fmt.Fprintln(os.Stderr, "ToolBook is running, but not under a background start (press Ctrl+C in its window).")
		return 1
	}
	p, err := os.FindProcess(pid)
	if err == nil {
		err = terminate(p)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "toolbook: could not stop it:", err)
		return 1
	}
	for i := 0; i < 50; i++ {
		if _, up := running(*port); !up {
			_ = os.Remove(pidPath(dir))
			fmt.Println("ToolBook stopped.")
			return 0
		}
		time.Sleep(200 * time.Millisecond)
	}
	fmt.Fprintln(os.Stderr, "toolbook: it is still running; try again.")
	return 1
}

// defaultBackground: plain `toolbook` detaches everywhere except Windows, where
// a double-clicked .exe has no terminal to give back (its window is the app).
func defaultBackground() bool { return runtime.GOOS != "windows" }
