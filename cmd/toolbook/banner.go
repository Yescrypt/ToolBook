// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package main

import (
	"fmt"
	"os"
	"runtime"
	"strings"

	"github.com/mattn/go-isatty"
)

// useColor: only on a real terminal, never with NO_COLOR, and on Windows only
// in Windows Terminal (the legacy console may print raw escape codes).
var useColor = func() bool {
	if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" || !isatty.IsTerminal(os.Stdout.Fd()) {
		return false
	}
	return runtime.GOOS != "windows" || os.Getenv("WT_SESSION") != ""
}()

func paint(code, s string) string {
	if !useColor {
		return s
	}
	return "\x1b[" + code + "m" + s + "\x1b[0m"
}

func bold(s string) string  { return paint("1", s) }
func green(s string) string { return paint("1;32", s) }
func cyan(s string) string  { return paint("36", s) }
func dim(s string) string   { return paint("2", s) }
func warn(s string) string  { return paint("1;33", s) }

// cmdLine prints one "command   what it does" row, command in color.
func cmdLine(cmd, what string) {
	fmt.Printf("    %s%s%s\n", cyan(cmd), strings.Repeat(" ", max(2, 24-len(cmd))), dim(what))
}

// printQuickCommands is shown after every `toolbook` start, so nobody is
// left wondering what to do next.
func printQuickCommands() {
	fmt.Println()
	fmt.Println("  " + bold("Useful commands:"))
	cmdLine("toolbook", "open again (closed the tab?)")
	cmdLine("toolbook stop", "stop the background server")
	cmdLine("toolbook status", "is it running?")
	if runtime.GOOS == "windows" {
		cmdLine("irm https://raw.githubusercontent.com/Yescrypt/ToolBook/main/install.ps1 | iex", "")
		fmt.Println("    " + dim("  ↑ update to the latest version"))
	} else {
		cmdLine("sudo apt update && sudo apt upgrade", "update")
	}
	cmdLine("toolbook help", "all commands")
	fmt.Println()
}
