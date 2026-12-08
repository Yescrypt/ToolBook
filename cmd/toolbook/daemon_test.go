// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAcquireLockSerializesAndReclaimsStale(t *testing.T) {
	dir := t.TempDir()

	release, err := acquireLock(dir)
	if err != nil {
		t.Fatalf("first acquire: %v", err)
	}

	done := make(chan struct{})
	go func() {
		release2, err := acquireLock(dir)
		if err != nil {
			t.Errorf("second acquire: %v", err)
			return
		}
		release2()
		close(done)
	}()

	select {
	case <-done:
		t.Fatal("second acquire succeeded while the first lock was still held")
	case <-time.After(300 * time.Millisecond):
	}

	release()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("second acquire did not succeed after the first was released")
	}

	// a lock file left behind by a process that crashed before releasing it
	// must not block new starts/stops forever
	stale := lockPath(dir)
	if err := os.WriteFile(stale, []byte("999999999"), 0o600); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-time.Minute)
	if err := os.Chtimes(stale, old, old); err != nil {
		t.Fatal(err)
	}
	release3, err := acquireLock(dir)
	if err != nil {
		t.Fatalf("acquire over stale lock: %v", err)
	}
	release3()
	if _, err := os.Stat(filepath.Join(dir, "toolbook.lock")); !os.IsNotExist(err) {
		t.Fatalf("lock file should be gone after release, got err=%v", err)
	}
}
