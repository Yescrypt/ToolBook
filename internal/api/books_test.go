// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

package api_test

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/Yescrypt/ToolBook/internal/store"
)

func TestBookLibraryLifecycle(t *testing.T) {
	t.Setenv("TOOLBOOK_BOOKS_DIR", t.TempDir())
	e := newEnv(t)
	pdf := "%PDF-1.7\n%%EOF"
	var cover bytes.Buffer
	if err := png.Encode(&cover, image.NewRGBA(image.Rect(0, 0, 3, 4))); err != nil {
		t.Fatal(err)
	}
	request := func(method, path, title, document string, headers map[string]string) (int, http.Header, []byte) {
		t.Helper()
		var body bytes.Buffer
		var contentType string
		if method == "POST" || method == "PATCH" {
			form := multipart.NewWriter(&body)
			_ = form.WriteField("title", title)
			_ = form.WriteField("author", "An Author")
			_ = form.WriteField("uploader", "A Reader")
			_ = form.WriteField("description", "A short description")
			if method == "POST" {
				part, err := form.CreateFormFile("cover", "Cover.png")
				if err != nil {
					t.Fatal(err)
				}
				_, _ = part.Write(cover.Bytes())
			}
			if document != "" {
				part, err := form.CreateFormFile("pdf", "Book.pdf")
				if err != nil {
					t.Fatal(err)
				}
				_, _ = io.WriteString(part, document)
			}
			_ = form.Close()
			contentType = form.FormDataContentType()
		}
		if method == "DELETE" {
			contentType = "application/json"
		}
		req, err := http.NewRequest(method, e.ts.URL+path, &body)
		if err != nil {
			t.Fatal(err)
		}
		req.Host = testHost
		req.Header.Set("X-ToolBook-CSRF", e.csrf)
		req.Header.Set("Content-Type", contentType)
		for key, value := range headers {
			req.Header.Set(key, value)
		}
		res, err := e.ts.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = res.Body.Close() }()
		data, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		return res.StatusCode, res.Header, data
	}

	const library = "/api/v1/books"
	if status, _, _ := request("POST", library, "Invalid", "not a PDF", nil); status != 400 {
		t.Fatalf("non-PDF status %d", status)
	}
	status, _, data := request("POST", library, "New book", pdf, nil)
	var b store.Book
	if status != 201 || json.Unmarshal(data, &b) != nil || b.ID == 0 || b.Size != int64(len(pdf)) ||
		b.Uploader != "A Reader" || !b.HasCover || b.Revision != 1 {
		t.Fatalf("upload %d: %s", status, data)
	}
	item := library + "/" + strconv.FormatInt(b.ID, 10)
	var originalFile string
	var blobSize int
	if err := e.db.QueryRow("SELECT pdf_file,length(pdf) FROM books WHERE id=?", b.ID).Scan(&originalFile, &blobSize); err != nil || originalFile == "" || blobSize != 0 {
		t.Fatalf("PDF should be on disk: %q, %d, %v", originalFile, blobSize, err)
	}
	bookDir := os.Getenv("TOOLBOOK_BOOKS_DIR")
	if got, err := os.ReadFile(filepath.Join(bookDir, originalFile)); err != nil || string(got) != pdf {
		t.Fatalf("PDF file mismatch: %q, %v", got, err)
	}
	status, headers, data := request("GET", item+"/cover", "", "", nil)
	if status != 200 || headers.Get("Content-Type") != "image/png" || !bytes.Equal(data, cover.Bytes()) {
		t.Fatalf("cover response %d", status)
	}
	status, _, data = request("PATCH", item, "Updated book", "", nil)
	if status != 200 || json.Unmarshal(data, &b) != nil || b.Title != "Updated book" || b.Size != int64(len(pdf)) {
		t.Fatalf("metadata edit %d: %s", status, data)
	}
	status, headers, data = request("GET", item+"/pdf", "", "", map[string]string{"Range": "bytes=0-3"})
	if status != 206 || headers.Get("Content-Type") != "application/pdf" || string(data) != "%PDF" {
		t.Fatalf("inline range %d: %q", status, data)
	}
	status, headers, data = request("GET", item+"/pdf?download=1", "", "", nil)
	if status != 200 || !strings.HasPrefix(headers.Get("Content-Disposition"), "attachment;") || string(data) != pdf {
		t.Fatalf("download %d: %q", status, data)
	}
	annotations := item + "/annotations"
	draft := store.BookAnnotation{Revision: b.Revision, Page: 1, Quote: "A selected line",
		Color: "mint", Note: "My note", Rects: [][4]float64{{0.1, 0.2, 0.4, 0.03}}}
	var note store.BookAnnotation
	if code, _ := e.do("POST", annotations, draft, &note); code != 201 || note.ID == 0 || note.Quote != draft.Quote {
		t.Fatalf("create note: %d, %+v", code, note)
	}
	notePath := annotations + "/" + strconv.FormatInt(note.ID, 10)
	if code, _ := e.do("PATCH", notePath, map[string]string{"color": "rose", "note": "Edited note"}, nil); code != 204 {
		t.Fatalf("edit note: %d", code)
	}
	status, _, data = request("PATCH", item, "Updated book", "%PDF-1.6\n%%EOF", nil)
	if status != 200 || json.Unmarshal(data, &b) != nil || b.Revision != 2 || !b.HasCover {
		t.Fatalf("replacement: %d, %s", status, data)
	}
	if _, err := os.Stat(filepath.Join(bookDir, originalFile)); !os.IsNotExist(err) {
		t.Fatalf("old PDF still exists: %v", err)
	}
	if code, _ := e.do("POST", annotations, draft, nil); code != 404 {
		t.Fatalf("stale PDF note: %d", code)
	}
	var notes []store.BookAnnotation
	if code, _ := e.do("GET", annotations, nil, &notes); code != 200 || len(notes) != 1 ||
		notes[0].Revision != 1 || notes[0].Note != "Edited note" || notes[0].Color != "rose" {
		t.Fatalf("list notes: %d, %+v", code, notes)
	}
	if status, _, _ := request("DELETE", item, "", "", nil); status != 204 {
		t.Fatalf("delete status %d", status)
	}
	if status, _, _ := request("GET", item+"/pdf", "", "", nil); status != 404 {
		t.Fatalf("deleted PDF status %d", status)
	}
	if code, _ := e.do("DELETE", notePath, nil, nil); code != 404 {
		t.Fatalf("orphaned note after book deletion: %d", code)
	}
	if files, err := os.ReadDir(bookDir); err != nil || len(files) != 0 {
		t.Fatalf("unused files after deletion: %v, %v", files, err)
	}
	legacy, err := e.db.Exec("INSERT INTO books(title,filename,pdf,updated) VALUES(?,?,?,?)", "Legacy", "legacy.pdf", []byte(pdf), "2026-01-01")
	if err != nil {
		t.Fatal(err)
	}
	legacyID, err := legacy.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	if status, _, data := request("GET", library+"/"+strconv.FormatInt(legacyID, 10)+"/pdf", "", "", nil); status != 200 || string(data) != pdf {
		t.Fatalf("read legacy PDF: %d %q", status, data)
	}
}
