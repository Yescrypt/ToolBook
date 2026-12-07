// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package store

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/Yescrypt/ToolBook/internal/placeholder"
)

func TestSettings(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	ctx := context.Background()

	if _, ok, err := s.GetSetting(ctx, "x"); ok || err != nil {
		t.Fatalf("unset: %v %v", ok, err)
	}
	for _, v := range []string{"1", "2"} {
		if err := s.SetSetting(ctx, "x", v); err != nil {
			t.Fatal(err)
		}
	}
	if v, ok, _ := s.GetSetting(ctx, "x"); !ok || v != "2" {
		t.Fatalf("upsert: %q %v", v, ok)
	}

	def := placeholder.DefaultSettings()
	if d, err := s.GetPlaceholderDefaults(ctx); err != nil || d != def {
		t.Fatalf("defaults: %+v %v", d, err)
	}
	if err := s.SetPlaceholderDefaults(ctx, map[string]string{"port": "8443", "user": "bob"}); err != nil {
		t.Fatal(err)
	}
	d, _ := s.GetPlaceholderDefaults(ctx)
	if d.Port != "8443" || d.User != "bob" || d.Ports != def.Ports {
		t.Fatalf("merged: %+v", d)
	}
	if err := s.SetPlaceholderDefaults(ctx, map[string]string{"bogus": "1"}); err == nil {
		t.Fatal("unknown key accepted")
	}
}
