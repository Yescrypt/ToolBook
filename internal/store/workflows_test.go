// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package store

import (
	"context"
	"errors"
	"testing"

	"github.com/Yescrypt/ToolBook/internal/model"
)

func wf(slug string) model.Workflow {
	return model.Workflow{
		Slug: slug, Title: model.LangText{EN: "T"}, Risk: model.RiskNoisy,
		Steps: []model.WorkflowStep{{Order: 1, Inline: &model.InlineStep{Command: "echo {{IP}}"}}},
	}
}

func TestWorkflowCRUD(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	if _, err := s.CreateWorkflow(ctx, wf("a")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateWorkflow(ctx, wf("a")); !errors.Is(err, ErrDuplicate) {
		t.Fatalf("want ErrDuplicate, got %v", err)
	}
	got, src, err := s.GetWorkflow(ctx, "a")
	if err != nil || src != "local" || got.Risk != model.RiskNoisy || len(got.Steps) != 1 || got.Steps[0].Inline.Command != "echo {{IP}}" {
		t.Fatalf("got %+v src=%s err=%v", got, src, err)
	}
	got.Risk = model.RiskAttack
	if err := s.UpdateWorkflow(ctx, got); err != nil {
		t.Fatal(err)
	}
	if g, _, _ := s.GetWorkflow(ctx, "a"); g.Risk != model.RiskAttack {
		t.Fatalf("update not applied: %+v", g)
	}
	if err := s.UpdateWorkflow(ctx, wf("missing")); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	if l, err := s.ListWorkflows(ctx); err != nil || len(l) != 1 {
		t.Fatalf("list: %v %v", l, err)
	}
}

func TestWorkflowSourceAndDelete(t *testing.T) {
	cases := []struct {
		name        string
		core        bool
		wantSrc     string
		wantRowGone bool
	}{
		{"local", false, "local", true},
		{"core", true, "override", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := openTest(t)
			ctx := context.Background()
			w := wf("x")
			if tc.core {
				w.Created, w.Updated = "2026-01-01", "2026-01-01"
				if err := s.UpsertWorkflow(ctx, w); err != nil {
					t.Fatal(err)
				}
			} else if _, err := s.CreateWorkflow(ctx, w); err != nil {
				t.Fatal(err)
			}
			if err := s.UpdateWorkflow(ctx, w); err != nil {
				t.Fatal(err)
			}
			if _, src, _ := s.GetWorkflow(ctx, "x"); src != tc.wantSrc {
				t.Fatalf("source = %s, want %s", src, tc.wantSrc)
			}
			if err := s.DeleteWorkflow(ctx, "x"); err != nil {
				t.Fatal(err)
			}
			if _, _, err := s.GetWorkflow(ctx, "x"); !errors.Is(err, ErrNotFound) {
				t.Fatalf("want ErrNotFound after delete, got %v", err)
			}
			var n int
			if err := s.db.QueryRow(`SELECT COUNT(*) FROM workflows WHERE slug='x'`).Scan(&n); err != nil {
				t.Fatal(err)
			}
			if (n == 0) != tc.wantRowGone {
				t.Fatalf("row count %d, wantRowGone=%v", n, tc.wantRowGone)
			}
			if err := s.DeleteWorkflow(ctx, "x"); !errors.Is(err, ErrNotFound) {
				t.Fatalf("second delete: %v", err)
			}
		})
	}
}
