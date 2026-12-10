// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

package sync

import (
	"context"
	"strings"
	"testing"

	"github.com/Yescrypt/ToolBook/internal/store"
)

func TestNoteAndToolSharesUseSeparatePullRequests(t *testing.T) {
	ctx := context.Background()
	st, dataDir := testStore(t)
	if err := st.ClearDirty(ctx); err != nil {
		t.Fatal(err)
	}
	editTool(t, st, "git", "Pending tool edit")
	selected, err := st.CreateNote(ctx, "Project notes", "Selected note text", []string{"private-tag"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateNote(ctx, "Private notes", "Unselected note text", nil); err != nil {
		t.Fatal(err)
	}
	g := newFakeGit("alice")
	g.addRepo("Yescrypt/ToolBook", false, map[string]string{"data/tools/git.json": "{}\n"})
	srv := g.server(t)
	preview, err := NewService(st, dataDir, nil).PreviewNoteShare(ctx, selected.ID)
	if err != nil {
		t.Fatal(err)
	}
	gh := newGithubClient(srv.URL, "tok")
	notePR, err := publishNote(ctx, gh, preview)
	if err != nil || notePR.PRURL == "" {
		t.Fatalf("share note: %+v, %v", notePR, err)
	}
	if repeat, err := publishNote(ctx, gh, preview); err != nil || repeat != notePR {
		t.Fatalf("repeat note share: %+v, %v", repeat, err)
	}
	branch := noteBranchPrefix + preview.Revision
	docsFile := "docs/community-notes/alice/" + preview.Revision + ".md"
	noteFiles := g.files("alice/ToolBook", branch)
	if len(noteFiles) != 2 || noteFiles[docsFile] != "# Project notes\n\nSelected note text\n" || noteFiles["data/tools/git.json"] != "{}\n" {
		t.Fatalf("note branch files: %+v", noteFiles)
	}
	if dirty, err := st.IsDirty(ctx); err != nil || !dirty {
		t.Fatalf("note sharing cleared a pending tool change: %v, %v", dirty, err)
	}
	cfg := Config{Upstream: preview.Upstream, Branch: branch, Token: "tok", DataDir: dataDir, APIBase: srv.URL}
	if blocked, err := Run(ctx, st, cfg); err != nil || blocked.Status != StatusError {
		t.Fatalf("tool share on a note branch: %+v, %v", blocked, err)
	}
	cfg.Branch = "data-sync"
	toolPR, err := Run(ctx, st, cfg)
	if err != nil || toolPR.PRURL == "" || toolPR.PRURL == notePR.PRURL {
		t.Fatalf("share tools: %+v, %v", toolPR, err)
	}
	toolFiles := g.files("alice/ToolBook", "data-sync")
	if len(toolFiles) != 1 || !strings.Contains(toolFiles["data/tools/git.json"], "Pending tool edit") {
		t.Fatalf("tool branch files: %+v", toolFiles)
	}
	upstream := g.files("Yescrypt/ToolBook", "main")
	if len(upstream) != 1 || upstream["data/tools/git.json"] != "{}\n" {
		t.Fatal("an upstream base file was changed")
	}
}

func TestNoteShareResumesOnlyAnUnchangedNoteBranch(t *testing.T) {
	for _, tampered := range []bool{false, true} {
		name := "retry unchanged publication"
		if tampered {
			name = "reject a branch with unrelated changes"
		}
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			preview := notePreview(store.NoteRow{Title: "One note", Body: "Reviewed text"},
				store.SyncSettings{Upstream: "Yescrypt/ToolBook", Base: "main"})
			g := newFakeGit("alice")
			g.failNextPR = true
			g.addRepo("Yescrypt/ToolBook", false, map[string]string{"README.md": "upstream"})
			gh := newGithubClient(g.server(t).URL, "tok")
			if _, err := publishNote(ctx, gh, preview); err == nil {
				t.Fatal("expected the first pull request creation to fail")
			}
			if tampered {
				g.mu.Lock()
				head := g.repos["alice/ToolBook"].refs[noteBranchPrefix+preview.Revision]
				g.trees[g.commits[head][0]]["unrelated.md"] = blobSHA([]byte("other content"))
				g.mu.Unlock()
			}
			res, err := publishNote(ctx, gh, preview)
			if tampered {
				if err == nil || res.PRURL != "" {
					t.Fatalf("published an unrelated change: %+v, %v", res, err)
				}
			} else if err != nil || res.PRURL == "" {
				t.Fatalf("retry: %+v, %v", res, err)
			}
		})
	}
}
