// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 outis (Yescrypt). MIT License.

package app

import (
	"os/exec"
	"runtime"
)

// OpenBrowser opens url in the default browser. The program names are fixed
// and url is always ToolBook's own loopback address — no user-supplied
// command data ever reaches exec (CLAUDE.md non-negotiable 1).
func OpenBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if cmd.Start() == nil {
		go func() { _ = cmd.Wait() }()
	}
}
