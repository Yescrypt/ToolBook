// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/Yescrypt/ToolBook/internal/model"
)

func TestTargets(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	ctx := context.Background()

	if l, err := s.ListTargets(ctx); err != nil || l == nil || len(l) != 0 {
		t.Fatalf("empty list: %v %v", l, err)
	}
	a, err := s.AddTarget(ctx, model.TargetIP, "10.0.0.1", "box")
	if err != nil || a.Active || a.Label != "box" || a.Kind != model.TargetIP {
		t.Fatalf("add: %+v %v", a, err)
	}
	b, _ := s.AddTarget(ctx, model.TargetDomain, "example.com", "")
	if _, err := s.ActivateTarget(ctx, a.ID); err != nil {
		t.Fatal(err)
	}
	got, err := s.ActivateTarget(ctx, b.ID)
	if err != nil || !got.Active {
		t.Fatalf("activate: %+v %v", got, err)
	}
	l, _ := s.ListTargets(ctx)
	active := 0
	for _, r := range l {
		if r.Active {
			active++
		}
	}
	if len(l) != 2 || active != 1 {
		t.Fatalf("list: %+v", l)
	}
	if _, err := s.ActivateTarget(ctx, 999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("activate missing: %v", err)
	}
	if err := s.DeleteTarget(ctx, a.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteTarget(ctx, a.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("delete twice: %v", err)
	}
}
