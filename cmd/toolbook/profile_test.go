// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Yescrypt/ToolBook/internal/app"
	"github.com/Yescrypt/ToolBook/internal/model"
	"github.com/Yescrypt/ToolBook/internal/store"
)

func TestBackupProfileMovesManagedFilesAndBookAnnotations(t *testing.T) {
	ctx := context.Background()
	source := t.TempDir()
	externalBooks := t.TempDir()
	t.Setenv("TOOLBOOK_BOOKS_DIR", externalBooks)
	targetPath := filepath.Join(source, "targets", "example.txt")
	iconPath := filepath.Join(source, "uploads", "icons", "example.png")
	pdf := "%PDF-1.7\nexample"
	for path, content := range map[string]string{
		filepath.Join(externalBooks, "book-test.pdf"): pdf,
		filepath.Join(source, "github-token"):         "private",
		targetPath:                                    "example.com",
		iconPath:                                      "image",
	} {
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	db, err := store.Open(filepath.Join(source, "toolbook.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	book, err := db.AddBook(ctx, store.Book{Title: "Example", Filename: "sample.pdf", Size: int64(len(pdf))}, "book-test.pdf", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.AddBookAnnotation(ctx, book.ID, store.BookAnnotation{
		Revision: book.Revision, Page: 1, Quote: "example", Color: "yellow",
	}); err != nil {
		t.Fatal(err)
	}
	// An existing profile can store absolute references.
	if _, err := db.AddTarget(ctx, model.TargetFile, targetPath, "example"); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	base := t.TempDir()
	output := filepath.Join(base, "backup")
	unlock, err := lockProfile(source)
	if err != nil {
		t.Fatal(err)
	}
	busyErr := backupProfile(ctx, source, output)
	unlock()
	if busyErr == nil {
		t.Fatal("backup unexpectedly worked while profile was locked")
	}
	if err := backupProfile(ctx, source, output); err != nil {
		t.Fatal(err)
	}
	moved := filepath.Join(base, "moved")
	if err := os.Rename(output, moved); err != nil {
		t.Fatal(err)
	}
	checksums, err := os.ReadFile(filepath.Join(moved, "SHA256SUMS"))
	if err != nil || !strings.Contains(string(checksums), fmt.Sprintf("%x  books/book-test.pdf", sha256.Sum256([]byte(pdf)))) {
		t.Fatalf("backup checksum not found: %s (%v)", checksums, err)
	}

	t.Setenv("TOOLBOOK_BOOKS_DIR", "")
	copyDB, err := store.Open(filepath.Join(moved, "toolbook.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = copyDB.Close() }()
	copyBook, err := copyDB.BookPDF(ctx, book.ID, book.Revision)
	if err != nil || copyBook.File != "book-test.pdf" {
		t.Fatalf("book = %+v, err = %v", copyBook, err)
	}
	annotations, err := copyDB.BookAnnotations(ctx, book.ID)
	if err != nil || len(annotations) != 1 || annotations[0].Quote != "example" {
		t.Fatalf("annotations = %+v, err = %v", annotations, err)
	}
	targets, err := copyDB.ListTargets(ctx)
	if err != nil || len(targets) != 1 {
		t.Fatalf("targets = %+v, err = %v", targets, err)
	}
	for path, want := range map[string]string{
		filepath.Join(app.BooksDir(moved), copyBook.File):       pdf,
		app.TargetFilePath(moved, targets[0].Value):             "example.com",
		filepath.Join(moved, "uploads", "icons", "example.png"): "image",
	} {
		got, err := os.ReadFile(path)
		if err != nil || string(got) != want {
			t.Fatalf("%s = %q, err = %v", path, got, err)
		}
	}
	if _, err := os.Stat(filepath.Join(moved, "github-token")); !os.IsNotExist(err) {
		t.Fatalf("token file should be absent, stat = %v", err)
	}
}

func TestRestoreDatabaseRejectsInvalidSnapshot(t *testing.T) {
	dir := t.TempDir()
	destination := filepath.Join(dir, "current.db")
	s, err := store.Open(destination)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := s.SetSetting(ctx, "example", "original"); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	invalid := filepath.Join(dir, "invalid.db")
	if err := os.WriteFile(invalid, []byte("SQLite format 3\x00truncated"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := restoreDatabase(ctx, invalid, destination); err == nil {
		t.Fatal("restore accepted an invalid database")
	}
	s, err = store.Open(destination)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	if value, ok, err := s.GetSetting(ctx, "example"); err != nil || !ok || value != "original" {
		t.Fatalf("previous setting = %q, found = %t, err = %v", value, ok, err)
	}
}

func TestRestoreDatabaseReplacesAndKeepsPreviousSnapshot(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	current := filepath.Join(dir, "current.db")
	backup := filepath.Join(dir, "backup.db")
	for file, setting := range map[string]string{current: "original", backup: "restored"} {
		db, err := store.Open(file)
		if err != nil {
			t.Fatal(err)
		}
		if err := db.SetSetting(ctx, "example", setting); err != nil {
			t.Fatal(err)
		}
		if err := db.Close(); err != nil {
			t.Fatal(err)
		}
	}
	if err := restoreDatabase(ctx, backup, current); err != nil {
		t.Fatal(err)
	}
	previous, err := filepath.Glob(current + ".before-restore-*")
	if err != nil || len(previous) != 1 {
		t.Fatalf("previous snapshots = %v, err = %v", previous, err)
	}
	for path, expected := range map[string]string{current: "restored", previous[0]: "original"} {
		db, err := store.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		value, ok, err := db.GetSetting(ctx, "example")
		_ = db.Close()
		if err != nil || !ok || value != expected {
			t.Fatalf("setting in %s = %q, found = %t, err = %v", path, value, ok, err)
		}
	}
}
