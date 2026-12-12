// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

package api_test

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Yescrypt/ToolBook/internal/store"
)

func TestBookStorageCompression(t *testing.T) {
	booksDir := t.TempDir()
	t.Setenv("TOOLBOOK_BOOKS_DIR", booksDir)
	e := newEnv(t)

	pdf := append([]byte("%PDF-1.7\n"), bytes.Repeat([]byte("PDF test bytes\n"), 155000)...)
	upload := func(name string, document []byte) store.Book {
		t.Helper()
		var body bytes.Buffer
		form := multipart.NewWriter(&body)
		for field, value := range map[string]string{"title": name, "author": "Author", "uploader": "Reader", "description": "Fixture"} {
			if err := form.WriteField(field, value); err != nil {
				t.Fatal(err)
			}
		}
		part, err := form.CreateFormFile("pdf", "fixture.pdf")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write(document); err != nil {
			t.Fatal(err)
		}
		if err := form.Close(); err != nil {
			t.Fatal(err)
		}
		req, err := http.NewRequest(http.MethodPost, e.ts.URL+"/api/v1/books", &body)
		if err != nil {
			t.Fatal(err)
		}
		req.Host = testHost
		req.Header.Set("Content-Type", form.FormDataContentType())
		req.Header.Set("X-ToolBook-CSRF", e.csrf)
		res, err := e.ts.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = res.Body.Close() }()
		var book store.Book
		if res.StatusCode != 201 {
			errorBody, _ := io.ReadAll(res.Body)
			t.Fatalf("upload status %d: %s", res.StatusCode, errorBody)
		}
		if err := json.NewDecoder(res.Body).Decode(&book); err != nil {
			t.Fatal(err)
		}
		return book
	}
	compressed := upload("Compressible", pdf)
	if compressed.Size != int64(len(pdf)) || compressed.StoredSize <= 0 || compressed.StoredSize >= compressed.Size {
		t.Fatalf("wrong PDF and storage sizes: %+v", compressed)
	}
	checkRange := func(book store.Book) {
		t.Helper()
		const start, end = (1 << 20) - 16, (1 << 20) + 23
		endpoint := fmt.Sprintf("/api/v1/books/%d/pdf?download=1&revision=%d", book.ID, book.Revision)
		req, err := http.NewRequest(http.MethodGet, e.ts.URL+endpoint, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Host = testHost
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", start, end))
		res, err := e.ts.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = res.Body.Close() }()
		data, err := io.ReadAll(res.Body)
		if err != nil || res.StatusCode != http.StatusPartialContent || res.Header.Get("Content-Type") != "application/pdf" ||
			!strings.HasPrefix(res.Header.Get("Content-Disposition"), "attachment") || !bytes.Equal(data, pdf[start:end+1]) {
			t.Fatalf("range status %d, bytes %q, error %v", res.StatusCode, data, err)
		}
		code, full, _ := e.raw(endpoint)
		if code != 200 || !bytes.Equal(full, pdf) {
			t.Fatalf("PDF download status %d or content differs", code)
		}
	}
	checkRange(compressed)

	randomPDF := make([]byte, 1200000)
	if _, err := rand.Read(randomPDF); err != nil {
		t.Fatal(err)
	}
	copy(randomPDF, "%PDF-1.7\n")
	raw := upload("Already compact", randomPDF)
	if raw.StoredSize != raw.Size {
		t.Fatalf("incompressible file grew: %+v", raw)
	}

	legacy := upload("Existing PDF", []byte("%PDF-1.7\nsmall"))
	oldName := "old.pdf"
	if err := os.WriteFile(filepath.Join(booksDir, oldName), pdf, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := e.db.Exec("UPDATE books SET pdf_file=?,pdf_size=?,pdf_stored_size=0 WHERE id=?", oldName, len(pdf), legacy.ID); err != nil {
		t.Fatal(err)
	}
	notes := fmt.Sprintf("/api/v1/books/%d/annotations", legacy.ID)
	var savedNote store.BookAnnotation
	if status, _ := e.do(http.MethodPost, notes, store.BookAnnotation{
		Revision: legacy.Revision, Page: 1, Color: "amber", Quote: "preserved", Rects: [][4]float64{{0.1, 0.1, 0.2, 0.1}},
	}, &savedNote); status != http.StatusCreated {
		t.Fatalf("annotation status %d", status)
	}

	var result struct {
		Saved int64
	}
	if status, _ := e.do(http.MethodPost, "/api/v1/books/optimize", map[string]any{}, &result); status != 200 || result.Saved <= 0 {
		t.Fatalf("optimize status %d, saved %d", status, result.Saved)
	}
	if _, err := os.Stat(filepath.Join(booksDir, oldName)); !os.IsNotExist(err) {
		t.Fatalf("old file still stored: %v", err)
	}
	checkRange(legacy)
	var annotations []store.BookAnnotation
	if status, _ := e.do(http.MethodGet, notes, nil, &annotations); status != 200 || len(annotations) != 1 || annotations[0].ID != savedNote.ID {
		t.Fatalf("annotations after optimization: %d %+v", status, annotations)
	}
}
