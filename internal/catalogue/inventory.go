// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

package catalogue

import (
	"bufio"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/Yescrypt/ToolBook/internal/model"
)

type Detection struct {
	Status  string `json:"status"`
	Binary  string `json:"binary,omitempty"`
	Version string `json:"version,omitempty"`
}

type Inventory struct {
	OS        string               `json:"os"`
	Arch      string               `json:"arch"`
	ScannedAt time.Time            `json:"scanned_at"`
	Container bool                 `json:"container"`
	Tools     map[string]Detection `json:"tools"`
}

var executableName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._+-]{0,63}$`)

// A few product names differ from the executable or package name.
var binaries = map[string][]string{
	"clamav":      {"clamscan"},
	"osquery":     {"osqueryi"},
	"volatility3": {"vol", "volatility3"},
	"7z":          {"7z", "7zz"},
}

func Scan(tools []model.Tool) Inventory {
	var packages map[string]string
	if runtime.GOOS == "linux" {
		packages = installedDebianPackages()
	}
	return scan(tools, runtime.GOOS, runtime.GOARCH, os.Getenv("TOOLBOOK_IN_DOCKER") == "1", exec.LookPath, packages)
}

func scan(tools []model.Tool, goos, arch string, container bool, lookup func(string) (string, error), packages map[string]string) Inventory {
	out := Inventory{OS: goos, Arch: arch, Container: container, ScannedAt: time.Now().UTC(), Tools: make(map[string]Detection, len(tools))}
	for _, tool := range tools {
		out.Tools[tool.Slug] = detect(tool, goos, lookup, packages)
	}
	return out
}

func detect(tool model.Tool, goos string, lookup func(string) (string, error), packages map[string]string) Detection {
	for _, supported := range tool.OS {
		if string(supported) == goos || (supported == model.OSMacOS && goos == "darwin") {
			return detectOnPlatform(tool, lookup, packages)
		}
	}
	if len(tool.OS) != 0 {
		return Detection{Status: "unsupported"}
	}
	return detectOnPlatform(tool, lookup, packages)
}

func detectOnPlatform(tool model.Tool, lookup func(string) (string, error), packages map[string]string) Detection {
	candidates := binaries[tool.Slug]
	if len(candidates) == 0 {
		hasInstallMethod := false
		for _, row := range tool.Install {
			if row.Method != model.InstallURL {
				hasInstallMethod = true
				break
			}
		}
		if len(tool.Install) > 0 && !hasInstallMethod {
			return Detection{Status: "unavailable"}
		}
		candidates = []string{tool.Slug, tool.Name}
	}
	for _, name := range candidates {
		if !executableName.MatchString(name) {
			continue
		}
		if _, err := lookup(name); err == nil {
			return Detection{Status: "found", Binary: name, Version: packages[tool.Slug]}
		}
	}
	if version := packages[tool.Slug]; version != "" {
		return Detection{Status: "package", Version: version}
	}
	return Detection{Status: "missing"}
}

func installedDebianPackages() map[string]string {
	file, err := os.Open("/var/lib/dpkg/status")
	if err != nil {
		return nil
	}
	defer func() { _ = file.Close() }()
	result := make(map[string]string)
	var name, version string
	var installed bool
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		key, value, _ := strings.Cut(scanner.Text(), ": ")
		switch key {
		case "Package":
			name = value
		case "Version":
			version = value
		case "Status":
			installed = value == "install ok installed"
		case "":
			if installed && name != "" && version != "" {
				result[name] = version
			}
			name, version, installed = "", "", false
		}
	}
	if scanner.Err() == nil && installed && name != "" && version != "" {
		result[name] = version
	}
	return result
}
