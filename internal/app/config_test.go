// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestListenHost(t *testing.T) {
	t.Run("defaults to loopback only", func(t *testing.T) {
		t.Setenv("TOOLBOOK_IN_DOCKER", "")
		if got := ListenHost(); got != "127.0.0.1" {
			t.Errorf("got %q, want 127.0.0.1", got)
		}
	})

	t.Run("docker escape hatch allows 0.0.0.0", func(t *testing.T) {
		t.Setenv("TOOLBOOK_IN_DOCKER", "1")
		if got := ListenHost(); got != "0.0.0.0" {
			t.Errorf("got %q, want 0.0.0.0", got)
		}
	})
}

func TestAllowedHosts(t *testing.T) {
	hosts := AllowedHosts(7777)
	for _, want := range []string{"127.0.0.1:7777", "localhost:7777", "[::1]:7777"} {
		if _, ok := hosts[want]; !ok {
			t.Errorf("missing allowed host %q", want)
		}
	}
	if len(hosts) != 3 {
		t.Errorf("got %d allowed hosts, want exactly 3", len(hosts))
	}
}

func TestEnsureDataDirPermissions(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "ToolBook")
	if err := EnsureDataDir(dir); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o700 {
		t.Errorf("data dir perm = %o, want 0700", perm)
	}
	for _, sub := range []string{"uploads/icons", "targets"} {
		if _, err := os.Stat(filepath.Join(dir, sub)); err != nil {
			t.Errorf("subdir %q not created: %v", sub, err)
		}
	}
}
