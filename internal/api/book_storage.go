// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

package api

import (
	"archive/zip"
	"compress/flate"
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

const bookChunkSize = 1 << 20

type bookArchive struct {
	files []*zip.File
	size  int64
	index int
	chunk []byte
}

func openBookArchive(file *os.File, size int64) (io.ReadSeeker, error) {
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	reader, err := zip.NewReader(file, info.Size())
	if err != nil {
		return nil, err
	}
	if size <= 0 || size > maxBookPDF || int64(len(reader.File)) != (size+bookChunkSize-1)/bookChunkSize {
		return nil, zip.ErrFormat
	}
	for i, part := range reader.File {
		length := min(int64(bookChunkSize), size-int64(i)*bookChunkSize)
		if part.Name != strconv.Itoa(i) || part.UncompressedSize64 != uint64(length) {
			return nil, zip.ErrFormat
		}
	}
	return io.NewSectionReader(&bookArchive{files: reader.File, size: size, index: -1}, 0, size), nil
}

// ReadAt inflates only the chunks addressed by the PDF reader's Range request.
func (a *bookArchive) ReadAt(p []byte, offset int64) (int, error) {
	if offset < 0 {
		return 0, zip.ErrFormat
	}
	written := 0
	for len(p) > 0 && offset < a.size {
		index := int(offset / bookChunkSize)
		if a.index != index {
			part := a.files[index]
			r, err := part.Open()
			if err != nil {
				return written, err
			}
			content, err := io.ReadAll(io.LimitReader(r, int64(part.UncompressedSize64)+1))
			_ = r.Close()
			if err != nil {
				return written, err
			}
			if uint64(len(content)) != part.UncompressedSize64 {
				return written, zip.ErrFormat
			}
			a.index, a.chunk = index, content
		}
		n := copy(p, a.chunk[offset%bookChunkSize:])
		written += n
		offset += int64(n)
		p = p[n:]
	}
	if len(p) > 0 {
		return written, io.EOF
	}
	return written, nil
}

func writeBookArchive(ctx context.Context, out io.Writer, in io.Reader) error {
	archive := zip.NewWriter(out)
	archive.RegisterCompressor(zip.Deflate, func(w io.Writer) (io.WriteCloser, error) {
		return flate.NewWriter(w, flate.BestSpeed)
	})
	buffer := make([]byte, bookChunkSize)
	for index := 0; ; index++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		n, err := io.ReadFull(in, buffer)
		if errors.Is(err, io.EOF) && n == 0 {
			break
		}
		if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
			return err
		}
		entry, err := archive.Create(strconv.Itoa(index))
		if err != nil {
			return err
		}
		if _, err := entry.Write(buffer[:n]); err != nil {
			return err
		}
	}
	return archive.Close()
}

func (d *Deps) openPDFFile(name string) (*os.File, error) {
	if !filepath.IsLocal(name) || filepath.Base(name) != name {
		return nil, os.ErrNotExist
	}
	root, err := os.OpenRoot(d.bookDirectory())
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	return root.Open(name)
}

// compressBookPDF keeps the original whenever the archive saves less than 1%.
func (d *Deps) compressBookPDF(ctx context.Context, original string, size int64) (name string, stored int64, err error) {
	if size < bookChunkSize || size > maxBookPDF {
		return "", 0, nil
	}
	source, err := d.openPDFFile(original)
	if err != nil {
		return "", 0, err
	}
	defer func() { _ = source.Close() }()
	archive, err := os.CreateTemp(d.bookDirectory(), "book-*.pdf.zip")
	if err != nil {
		return "", 0, err
	}
	defer func() {
		_ = archive.Close()
		if name == "" {
			d.removeBookFile(filepath.Base(archive.Name()))
		}
	}()
	if err := writeBookArchive(ctx, archive, io.LimitReader(source, size+1)); err != nil {
		return "", 0, err
	}
	info, err := archive.Stat()
	if err != nil {
		return "", 0, err
	}
	if info.Size() >= size-size/100 {
		return "", 0, nil
	}
	// Verify the archive layout against the PDF's recorded byte count.
	if _, err := openBookArchive(archive, size); err != nil {
		return "", 0, err
	}
	if err := archive.Sync(); err != nil {
		return "", 0, err
	}
	if err := archive.Close(); err != nil {
		return "", 0, err
	}
	return filepath.Base(archive.Name()), info.Size(), nil
}

func (d *Deps) optimizeBooks(w http.ResponseWriter, r *http.Request) {
	if !d.bookOptimizer.TryLock() {
		WriteProblem(w, http.StatusConflict, "Optimization in progress", "Book storage is already being optimized")
		return
	}
	defer d.bookOptimizer.Unlock()
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(bookTransferTimeout))
	ctx := r.Context()
	books, err := d.Store.UncompressedBooks(ctx)
	if err != nil {
		fail(w, r, err, "")
		return
	}
	var saved int64
	for _, book := range books {
		name, stored, err := d.compressBookPDF(ctx, book.File, book.Size)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			bookUploadError(w, r, err)
			return
		}
		if name == "" {
			continue
		}
		replaced, err := d.Store.ReplaceBookStorage(ctx, book.ID, book.File, name, stored)
		if !replaced || err != nil {
			d.removeBookFile(name)
		}
		if err != nil {
			fail(w, r, err, "")
			return
		}
		if replaced {
			d.removeBookFile(book.File)
			saved += book.Size - stored
		}
	}
	WriteJSON(w, http.StatusOK, struct {
		Saved int64 `json:"saved"`
	}{saved})
}
