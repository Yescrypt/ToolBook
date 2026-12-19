// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

package api

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"log/slog"
	"mime"
	"mime/multipart"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/Yescrypt/ToolBook/internal/app"
	"github.com/Yescrypt/ToolBook/internal/store"
)

const maxBookPDF = 500 << 20
const maxBookCover = 5 << 20
const bookTransferTimeout = 10 * time.Minute

func RegisterBookRoutes(mux *http.ServeMux, d *Deps) {
	mux.HandleFunc("GET /api/v1/books", d.listBooks)
	mux.HandleFunc("POST /api/v1/books", d.saveBook)
	mux.HandleFunc("POST /api/v1/books/optimize", d.optimizeBooks)
	mux.HandleFunc("PATCH /api/v1/books/{id}", d.saveBook)
	mux.HandleFunc("PATCH /api/v1/books/{id}/privacy", d.updateBookPrivacy)
	mux.HandleFunc("DELETE /api/v1/books/{id}", d.deleteBook)
	mux.HandleFunc("GET /api/v1/books/{id}/pdf", d.serveBook)
	mux.HandleFunc("GET /api/v1/books/{id}/cover", d.serveBookCover)
	mux.HandleFunc("GET /api/v1/books/{id}/annotations", d.listBookAnnotations)
	mux.HandleFunc("POST /api/v1/books/{id}/annotations", d.addBookAnnotation)
	mux.HandleFunc("PATCH /api/v1/books/{id}/annotations/{annotation}", d.changeBookAnnotation)
	mux.HandleFunc("DELETE /api/v1/books/{id}/annotations/{annotation}", d.changeBookAnnotation)
	mux.HandleFunc("GET /api/v1/books/community", d.listCommunityBooks)
	mux.HandleFunc("GET /api/v1/books/community/cover/{id}", d.communityBookCover)
	mux.HandleFunc("POST /api/v1/books/community/share", d.shareCommunityBooks)
	mux.HandleFunc("POST /api/v1/books/community/remove", d.removeCommunityBook)
}

func bookID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		NotFound(w, "Book not found")
		return 0, false
	}
	return id, true
}

func (d *Deps) listBooks(w http.ResponseWriter, r *http.Request) {
	rows, err := d.Store.Books(r.Context())
	if err != nil {
		fail(w, r, err, "")
		return
	}
	WriteJSON(w, http.StatusOK, rows)
}

func (d *Deps) saveBook(w http.ResponseWriter, r *http.Request) {
	editing := r.Method == http.MethodPatch
	var b store.Book
	if editing {
		id, ok := bookID(w, r)
		if !ok {
			return
		}
		b.ID = id
	}
	transferDeadline := time.Now().Add(bookTransferTimeout)
	controller := http.NewResponseController(w)
	_ = controller.SetReadDeadline(transferDeadline)
	_ = controller.SetWriteDeadline(transferDeadline)
	r.Body = http.MaxBytesReader(w, r.Body, maxBookPDF+maxBookCover+(64<<10))
	form, err := r.MultipartReader()
	if err != nil {
		BadRequest(w, "Invalid book form")
		return
	}
	var pdfFile string
	committed := false
	defer func() {
		if !committed {
			d.removeBookFile(pdfFile)
		}
	}()
	fields := make(map[string]string)
	var cover []byte
	for {
		part, err := form.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			bookUploadError(w, r, err)
			return
		}
		switch key := part.FormName(); key {
		case "pdf":
			if pdfFile != "" || part.FileName() == "" {
				BadRequest(w, "Choose one PDF document")
				return
			}
			pdfFile, b.Size, err = d.writeBookPDF(part)
			b.Filename = path.Base(strings.ReplaceAll(part.FileName(), "\\", "/"))
			if !strings.EqualFold(path.Ext(b.Filename), ".pdf") || len(b.Filename) > 255 {
				b.Filename = "book.pdf"
			}
		case "cover":
			if cover != nil {
				BadRequest(w, "Choose one cover")
				return
			}
			cover, err = io.ReadAll(io.LimitReader(part, maxBookCover+1))
			if err == nil && len(cover) > maxBookCover {
				err = errBookTooLarge
			}
		case "title", "author", "uploader", "category", "description", "removeCover":
			var raw []byte
			raw, err = io.ReadAll(io.LimitReader(part, 8193))
			if err == nil && len(raw) > 8192 {
				err = errBookForm
			}
			fields[key] = strings.TrimSpace(string(raw))
		default:
			BadRequest(w, "Invalid book form")
			return
		}
		if err != nil {
			bookUploadError(w, r, err)
			return
		}
	}
	b.Title, b.Author, b.Uploader = fields["title"], fields["author"], fields["uploader"]
	b.Category, b.Description = fields["category"], fields["description"]
	if b.Title == "" || b.Author == "" || b.Uploader == "" || b.Description == "" ||
		utf8.RuneCountInString(b.Title) > 160 || utf8.RuneCountInString(b.Author) > 120 || utf8.RuneCountInString(b.Uploader) > 120 ||
		utf8.RuneCountInString(b.Category) > 60 || utf8.RuneCountInString(b.Description) > 1500 {
		BadRequest(w, "Invalid book metadata")
		return
	}
	if cover != nil && !validBookCover(cover) {
		BadRequest(w, "Choose a valid JPEG or PNG cover")
		return
	}
	if !editing && pdfFile == "" {
		BadRequest(w, "Choose a PDF document")
		return
	}
	if pdfFile != "" {
		name, stored, err := d.compressBookPDF(r.Context(), pdfFile, b.Size)
		if err != nil && !errors.Is(err, syscall.ENOSPC) {
			bookUploadError(w, r, err)
			return
		}
		if name != "" {
			d.removeBookFile(pdfFile)
			pdfFile, b.StoredSize = name, stored
		}
	}
	status := http.StatusCreated
	var previous string
	if editing {
		status = http.StatusOK
		b, previous, err = d.Store.UpdateBook(r.Context(), b, pdfFile, cover, cover == nil && fields["removeCover"] == "1")
	} else {
		b, err = d.Store.AddBook(r.Context(), b, pdfFile, cover)
	}
	if err != nil {
		bookUploadError(w, r, err)
		return
	}
	committed = true
	d.removeBookFile(previous)
	WriteJSON(w, status, b)
}

var (
	errBookTooLarge = errors.New("upload exceeds file size limit")
	errBookForm     = errors.New("invalid book form")
)

func bookUploadError(w http.ResponseWriter, r *http.Request, err error) {
	var limit *http.MaxBytesError
	switch {
	case errors.As(err, &limit), errors.Is(err, errBookTooLarge):
		WriteProblem(w, http.StatusRequestEntityTooLarge, "Upload too large", fmt.Sprintf("The PDF limit is %d MiB and the cover limit is %d MiB", maxBookPDF>>20, maxBookCover>>20))
	case errors.Is(err, syscall.ENOSPC):
		WriteProblem(w, http.StatusInsufficientStorage, "Book storage is full", "Free disk space or choose a different book storage directory")
	case errors.Is(err, errBookForm), errors.Is(err, io.ErrUnexpectedEOF):
		BadRequest(w, "Invalid book form or PDF")
	default:
		fail(w, r, err, "Book not found")
	}
}

func (d *Deps) bookDirectory() string {
	return app.BooksDir(d.DataDir)
}

func (d *Deps) writeBookPDF(part *multipart.Part) (string, int64, error) {
	header := make([]byte, len("%PDF-"))
	if _, err := io.ReadFull(part, header); err != nil {
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			err = errBookForm
		}
		return "", 0, err
	}
	if string(header) != "%PDF-" {
		return "", 0, errBookForm
	}
	dir := d.bookDirectory()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", 0, err
	}
	file, err := os.CreateTemp(dir, "book-*.pdf")
	if err != nil {
		return "", 0, err
	}
	size, err := io.Copy(file, io.LimitReader(io.MultiReader(bytes.NewReader(header), part), maxBookPDF+1))
	if err == nil && size > maxBookPDF {
		err = errBookTooLarge
	}
	if err == nil {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	name := filepath.Base(file.Name())
	if err != nil {
		d.removeBookFile(name)
		return "", 0, err
	}
	return name, size, nil
}

func (d *Deps) removeBookFile(name string) {
	if name == "" || !filepath.IsLocal(name) || filepath.Base(name) != name {
		return
	}
	if err := os.Remove(filepath.Join(d.bookDirectory(), name)); err != nil && !errors.Is(err, os.ErrNotExist) {
		slog.Warn("could not remove unused book file", "file", name, "error", err)
	}
}

func validBookCover(data []byte) bool {
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	return err == nil && (format == "jpeg" || format == "png") &&
		config.Width > 0 && config.Height > 0 && config.Width <= 12000 && config.Height <= 12000 &&
		int64(config.Width)*int64(config.Height) <= 24_000_000
}

func (d *Deps) serveBookCover(w http.ResponseWriter, r *http.Request) {
	id, ok := bookID(w, r)
	if !ok {
		return
	}
	cover, err := d.Store.BookCover(r.Context(), id)
	if err != nil {
		fail(w, r, err, "Cover not found")
		return
	}
	w.Header().Set("Content-Type", http.DetectContentType(cover))
	http.ServeContent(w, r, "cover", time.Time{}, bytes.NewReader(cover))
}

func (d *Deps) listBookAnnotations(w http.ResponseWriter, r *http.Request) {
	id, ok := bookID(w, r)
	if !ok {
		return
	}
	rows, err := d.Store.BookAnnotations(r.Context(), id)
	if err != nil {
		fail(w, r, err, "")
		return
	}
	WriteJSON(w, http.StatusOK, rows)
}

func validBookAnnotationStyle(color, note string) bool {
	switch color {
	case "amber", "mint", "sky", "rose":
		return utf8.RuneCountInString(note) <= 2000
	}
	return false
}

func validBookAnnotation(a store.BookAnnotation) bool {
	if a.Revision < 1 || a.Page < 1 || a.Page > 100000 || !validBookAnnotationStyle(a.Color, a.Note) ||
		a.Quote == "" || utf8.RuneCountInString(a.Quote) > 4000 || len(a.Rects) == 0 || len(a.Rects) > 160 {
		return false
	}
	for _, rect := range a.Rects {
		x, y, width, height := rect[0], rect[1], rect[2], rect[3]
		if x < 0 || y < 0 || width <= 0 || height <= 0 || x+width > 1.000001 || y+height > 1.000001 {
			return false
		}
	}
	return true
}

func (d *Deps) addBookAnnotation(w http.ResponseWriter, r *http.Request) {
	id, ok := bookID(w, r)
	if !ok {
		return
	}
	var a store.BookAnnotation
	if !DecodeJSON(w, r, &a) {
		return
	}
	a.Quote, a.Note = strings.TrimSpace(a.Quote), strings.TrimSpace(a.Note)
	if !validBookAnnotation(a) {
		BadRequest(w, "Invalid book annotation")
		return
	}
	saved, err := d.Store.AddBookAnnotation(r.Context(), id, a)
	if err != nil {
		fail(w, r, err, "Book or PDF revision not found")
		return
	}
	WriteJSON(w, http.StatusCreated, saved)
}

func (d *Deps) changeBookAnnotation(w http.ResponseWriter, r *http.Request) {
	id, ok := bookID(w, r)
	if !ok {
		return
	}
	annotation, err := strconv.ParseInt(r.PathValue("annotation"), 10, 64)
	if err != nil || annotation < 1 {
		NotFound(w, "Book annotation not found")
		return
	}
	if r.Method == http.MethodDelete {
		err = d.Store.DeleteBookAnnotation(r.Context(), id, annotation)
	} else {
		var a struct {
			Color string `json:"color"`
			Note  string `json:"note"`
		}
		if !DecodeJSON(w, r, &a) {
			return
		}
		a.Note = strings.TrimSpace(a.Note)
		if !validBookAnnotationStyle(a.Color, a.Note) {
			BadRequest(w, "Invalid book annotation")
			return
		}
		err = d.Store.EditBookAnnotation(r.Context(), id, annotation, a.Color, a.Note)
	}
	if err != nil {
		fail(w, r, err, "Book annotation not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (d *Deps) deleteBook(w http.ResponseWriter, r *http.Request) {
	id, ok := bookID(w, r)
	if !ok {
		return
	}
	file, err := d.Store.DeleteBook(r.Context(), id)
	if err != nil {
		fail(w, r, err, "Book not found")
		return
	}
	d.removeBookFile(file)
	w.WriteHeader(http.StatusNoContent)
}

func (d *Deps) serveBook(w http.ResponseWriter, r *http.Request) {
	id, ok := bookID(w, r)
	if !ok {
		return
	}
	revision := 0
	if param := r.URL.Query().Get("revision"); param != "" {
		var err error
		revision, err = strconv.Atoi(param)
		if err != nil || revision < 1 {
			BadRequest(w, "Invalid PDF revision")
			return
		}
	}
	doc, err := d.Store.BookPDF(r.Context(), id, revision)
	if err != nil {
		fail(w, r, err, "Book not found")
		return
	}
	var content io.ReadSeeker = bytes.NewReader(doc.LegacyData)
	if doc.File != "" {
		file, openErr := d.openPDFFile(doc.File)
		if errors.Is(openErr, os.ErrNotExist) {
			// The storage optimizer may have just switched the filename.
			doc, err = d.Store.BookPDF(r.Context(), id, revision)
			if err != nil {
				fail(w, r, err, "PDF file not found")
				return
			}
			file, openErr = d.openPDFFile(doc.File)
		}
		if openErr != nil {
			if errors.Is(openErr, os.ErrNotExist) {
				NotFound(w, "PDF file not found")
			} else {
				fail(w, r, openErr, "")
			}
			return
		}
		defer func() { _ = file.Close() }()
		content = file
		if strings.HasSuffix(doc.File, ".zip") {
			content, err = openBookArchive(file, doc.Size)
			if err != nil {
				fail(w, r, err, "")
				return
			}
		}
	}

	mode := "inline"
	if r.URL.Query().Get("download") == "1" {
		mode = "attachment"
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", mime.FormatMediaType(mode, map[string]string{"filename": doc.Name}))
	w.Header().Set("X-Frame-Options", "SAMEORIGIN")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'self'; form-action 'none'; base-uri 'none'")
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(bookTransferTimeout))
	http.ServeContent(w, r, doc.Name, time.Time{}, content)
}
