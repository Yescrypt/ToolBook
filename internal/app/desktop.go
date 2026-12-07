// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package app

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

//go:embed icon.svg
var iconSVG []byte

const desktopEntry = `[Desktop Entry]
Type=Application
Name=ToolBook
GenericName=Command reference
Comment=Local, copy-only pentest command reference
Exec=%s start --app
Icon=toolbook
Terminal=false
Categories=System;Security;Utility;
Keywords=pentest;security;cheatsheet;nmap;
`

// InstallDesktopEntry adds ToolBook to the Linux application menu for the
// current user (~/.local/share) and returns the .desktop path.
func InstallDesktopEntry() (string, error) {
	if runtime.GOOS != "linux" {
		return "", fmt.Errorf("the application menu entry is only needed on Linux")
	}
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	share := filepath.Join(home, ".local", "share")
	iconDir := filepath.Join(share, "icons", "hicolor", "scalable", "apps")
	appDir := filepath.Join(share, "applications")
	for _, d := range []string{iconDir, appDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return "", err
		}
	}
	if err := os.WriteFile(filepath.Join(iconDir, "toolbook.svg"), iconSVG, 0o644); err != nil {
		return "", err
	}
	path := filepath.Join(appDir, "toolbook.desktop")
	return path, os.WriteFile(path, []byte(fmt.Sprintf(desktopEntry, exe)), 0o644)
}
