// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

package sync

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Yescrypt/ToolBook/internal/community"
	"github.com/Yescrypt/ToolBook/internal/store"
)

func TestCommunityBookPRAffectsOnlyPublicManifest(t *testing.T) {
	ctx := context.Background()
	g := newFakeGit("alice")
	g.addRepo("Yescrypt/ToolBook", false, map[string]string{
		communityManifest: "{\"books\":[]}\n",
		"README.md":       "upstream",
	})
	gh := newGithubClient(g.server(t).URL, "tok")
	book := community.Book{
		ID: "alice-ba8a428aab5b2e43", Owner: "alice", Title: "Shared book", Author: "Author",
		PDFURL: "https://publisher.org/book.pdf", SourceURL: "https://publisher.org/book", License: "CC BY 4.0",
	}
	result, err := publishCommunityChange(ctx, gh, "alice", map[string]community.Book{book.ID: book}, "")
	if err != nil || result.PRURL == "" {
		t.Fatalf("publish: %+v, %v", result, err)
	}
	repeated, err := publishCommunityChange(ctx, gh, "alice", map[string]community.Book{book.ID: book}, "")
	if err != nil || repeated.PRURL != result.PRURL || len(g.pulls) != 1 {
		t.Fatalf("retry: %+v, %v, %d pull requests", repeated, err, len(g.pulls))
	}
	head := g.pulls[0]["head"].(string)
	branch := strings.TrimPrefix(head, "alice:")
	files := g.files("alice/ToolBook", branch)
	catalogue, err := community.Parse([]byte(files[communityManifest]))
	if err != nil || len(catalogue.Books) != 1 || catalogue.Books[0] != book ||
		len(files) != 2 || files["README.md"] != "upstream" {
		t.Fatalf("unexpected PR tree: %+v, %v", files, err)
	}
	if _, _, err := updateCommunity(catalogue, "bob", nil, book.ID); !errors.Is(err, ErrBookShareOwner) {
		t.Fatalf("other account removal: %v", err)
	}
	next, changed, err := updateCommunity(catalogue, "Alice", nil, book.ID)
	if err != nil || !changed || len(next.Books) != 0 {
		t.Fatalf("owner removal: %+v, %v, %v", next, changed, err)
	}
}

func TestCommunityShareRejectsLockedBookAndChangedPreview(t *testing.T) {
	ctx := context.Background()
	st, dir := testStore(t)
	book, err := st.AddBook(ctx, store.Book{Title: "A private book", Author: "Author"}, "book.pdf", nil)
	if err != nil {
		t.Fatal(err)
	}
	item := BookShareItem{ID: book.ID, Updated: book.Updated, Metadata: BookShareMetadata{Title: book.Title, Author: book.Author}}
	svc := NewService(st, dir, nil)
	if _, err := st.SetBookPrivacy(ctx, book.ID, true); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ShareBooks(ctx, []BookShareItem{item}); !errors.Is(err, ErrBookShareChanged) {
		t.Fatalf("locked book share reached GitHub: %v", err)
	}
	if _, err := st.SetBookPrivacy(ctx, book.ID, false); err != nil {
		t.Fatal(err)
	}
	item.Metadata.Title = "Stale preview"
	if _, err := svc.ShareBooks(ctx, []BookShareItem{item}); !errors.Is(err, ErrBookShareChanged) {
		t.Fatalf("changed preview reached GitHub: %v", err)
	}
}
