// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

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

// OpenAppWindow opens url in a standalone, chrome-less window (Chromium-family
// "--app" mode) so ToolBook feels like a desktop app; it falls back to the
// default browser when none is installed. Program names are fixed.
func OpenAppWindow(url string) {
	arg := "--app=" + url
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows": // Edge ships with Windows; `start` resolves it through App Paths
		cmd = exec.Command("cmd", "/c", "start", "", "msedge", arg)
	case "darwin":
		cmd = exec.Command("open", "-na", "Google Chrome", "--args", arg)
	default:
		for _, name := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "microsoft-edge", "brave-browser"} {
			if p, err := exec.LookPath(name); err == nil {
				cmd = exec.Command(p, arg)
				break
			}
		}
	}
	if cmd != nil && cmd.Start() == nil {
		go func() { _ = cmd.Wait() }()
		return
	}
	OpenBrowser(url)
}
