// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package store

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
)

func openNotesTestStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "n.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func TestNotesCRUD(t *testing.T) {
	s := openNotesTestStore(t)
	ctx := context.Background()

	if l, total, err := s.ListNotes(ctx, 1, "", ""); err != nil || len(l) != 0 || total != 0 {
		t.Fatalf("empty list: %v %d %v", l, total, err)
	}

	n, err := s.CreateNote(ctx, "Reflected XSS bypass", "<svg/onload=alert(1)>", []string{"xss", "bypass", "xss"})
	if err != nil {
		t.Fatal(err)
	}
	if n.Title != "Reflected XSS bypass" || n.ID == 0 || n.Created == "" || n.Updated == "" {
		t.Fatalf("create: %+v", n)
	}
	sort.Strings(n.Tags)
	if !reflect.DeepEqual(n.Tags, []string{"bypass", "xss"}) {
		t.Fatalf("tags not deduplicated: %v", n.Tags)
	}

	got, err := s.GetNote(ctx, n.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Body != n.Body {
		t.Fatalf("get: %+v", got)
	}

	if _, err := s.GetNote(ctx, 99999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}

	updated, err := s.UpdateNote(ctx, n.ID, "Reflected XSS bypass v2", "<img src=x onerror=alert(1)>", []string{"xss"})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Title != "Reflected XSS bypass v2" || len(updated.Tags) != 1 || updated.Tags[0] != "xss" {
		t.Fatalf("update: %+v", updated)
	}
	if updated.Created != n.Created {
		t.Fatalf("created should be stable across updates: %q vs %q", updated.Created, n.Created)
	}

	if _, err := s.UpdateNote(ctx, 99999, "x", "y", nil); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}

	tags, err := s.ListNoteTags(ctx)
	if err != nil || len(tags) != 1 || tags[0] != "xss" {
		t.Fatalf("list tags: %v %v", tags, err)
	}

	if err := s.DeleteNote(ctx, n.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteNote(ctx, n.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("delete twice: want ErrNotFound, got %v", err)
	}
	if tags, _ := s.ListNoteTags(ctx); len(tags) != 0 {
		t.Fatalf("tags must cascade-delete with their note: %v", tags)
	}
}

func TestNotesListFilters(t *testing.T) {
	s := openNotesTestStore(t)
	ctx := context.Background()

	if _, err := s.CreateNote(ctx, "SSRF via redirect", "use a 302 to localhost", []string{"ssrf"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateNote(ctx, "JWT alg confusion", "RS256 to HS256 trick", []string{"jwt", "crypto"}); err != nil {
		t.Fatal(err)
	}

	byTag, total, err := s.ListNotes(ctx, 1, "jwt", "")
	if err != nil || total != 1 || len(byTag) != 1 || byTag[0].Title != "JWT alg confusion" {
		t.Fatalf("filter by tag: %+v %d %v", byTag, total, err)
	}

	byText, total, err := s.ListNotes(ctx, 1, "", "redirect")
	if err != nil || total != 1 || len(byText) != 1 || byText[0].Title != "SSRF via redirect" {
		t.Fatalf("filter by text: %+v %d %v", byText, total, err)
	}

	// a search string containing LIKE wildcards must be treated literally, not as a pattern
	if _, total, err := s.ListNotes(ctx, 1, "", "100%_free"); err != nil || total != 0 {
		t.Fatalf("wildcard-looking query must not match unrelated rows: %d %v", total, err)
	}

	all, total, err := s.ListNotes(ctx, 1, "", "")
	if err != nil || total != 2 || len(all) != 2 {
		t.Fatalf("list all: %+v %d %v", all, total, err)
	}
}

func TestNotesRawExportImport(t *testing.T) {
	s := openNotesTestStore(t)
	ctx := context.Background()

	if _, err := s.CreateNote(ctx, "a", "body a", []string{"one"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateNote(ctx, "b", "body b", nil); err != nil {
		t.Fatal(err)
	}

	raw, err := s.AllNotesRaw(ctx)
	if err != nil || len(raw) != 2 {
		t.Fatalf("raw export: %+v %v", raw, err)
	}

	if err := s.ReplaceNotes(ctx, raw); err != nil {
		t.Fatal(err)
	}
	after, total, err := s.ListNotes(ctx, 1, "", "")
	if err != nil || total != 2 || len(after) != 2 {
		t.Fatalf("after replace: %+v %d %v", after, total, err)
	}

	if err := s.ReplaceNotes(ctx, nil); err != nil {
		t.Fatal(err)
	}
	if _, total, _ := s.ListNotes(ctx, 1, "", ""); total != 0 {
		t.Fatalf("replace with empty must clear notes, total=%d", total)
	}
}
