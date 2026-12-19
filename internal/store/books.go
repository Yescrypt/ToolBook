// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
)

type Book struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	Author      string `json:"author"`
	Uploader    string `json:"uploader"`
	Category    string `json:"category"`
	Description string `json:"description"`
	Filename    string `json:"filename"`
	Size        int64  `json:"size"`
	StoredSize  int64  `json:"stored_size"`
	Updated     string `json:"updated"`
	HasCover    bool   `json:"has_cover"`
	Revision    int    `json:"revision"`
	CommunityID string `json:"community_id,omitempty"`
	CommunityPR string `json:"community_pr,omitempty"`
	PrivateOnly bool   `json:"private_only"`
}

const bookCols = `id,title,author,uploader,category,description,filename,
	CASE WHEN pdf_file = '' THEN length(pdf) ELSE pdf_size END,
	CASE WHEN pdf_file = '' THEN length(pdf) ELSE coalesce(nullif(pdf_stored_size, 0), pdf_size) END,
	updated,cover IS NOT NULL,revision,community_id,community_pr,private_only`

func scanBook(row scanner) (Book, error) {
	var b Book
	err := row.Scan(&b.ID, &b.Title, &b.Author, &b.Uploader, &b.Category, &b.Description, &b.Filename, &b.Size, &b.StoredSize, &b.Updated, &b.HasCover, &b.Revision, &b.CommunityID, &b.CommunityPR, &b.PrivateOnly)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNotFound
	}
	return b, err
}

func (s *Store) Books(ctx context.Context) ([]Book, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT "+bookCols+" FROM books ORDER BY updated DESC,id DESC")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	result := []Book{}
	for rows.Next() {
		book, err := scanBook(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, book)
	}
	return result, rows.Err()
}

func (s *Store) GetBook(ctx context.Context, id int64) (Book, error) {
	return scanBook(s.db.QueryRowContext(ctx, "SELECT "+bookCols+" FROM books WHERE id=?", id))
}

func (s *Store) SetBookShare(ctx context.Context, id int64, communityID, pr string) error {
	_, err := s.db.ExecContext(ctx, "UPDATE books SET community_id=?, community_pr=? WHERE id=?", communityID, pr, id)
	return err
}

func (s *Store) SetBookPrivacy(ctx context.Context, id int64, privateOnly bool) (Book, error) {
	return scanBook(s.db.QueryRowContext(ctx, "UPDATE books SET private_only=? WHERE id=? RETURNING "+bookCols, privateOnly, id))
}

func (s *Store) AddBook(ctx context.Context, b Book, pdfFile string, cover []byte) (Book, error) {
	return scanBook(s.db.QueryRowContext(ctx, `INSERT INTO books
		(title,author,uploader,category,description,filename,pdf,pdf_file,pdf_size,pdf_stored_size,cover,updated)
		VALUES (?,?,?,?,?,?,x'',?,?,?,?,?) RETURNING `+bookCols,
		b.Title, b.Author, b.Uploader, b.Category, b.Description, b.Filename, pdfFile, b.Size, b.StoredSize, cover, now()))
}

func (s *Store) UpdateBook(ctx context.Context, b Book, pdfFile string, cover []byte, removeCover bool) (Book, string, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Book{}, "", err
	}
	defer func() { _ = tx.Rollback() }()
	var previous string
	if pdfFile != "" {
		err = tx.QueryRowContext(ctx, "SELECT pdf_file FROM books WHERE id=?", b.ID).Scan(&previous)
		if errors.Is(err, sql.ErrNoRows) {
			err = ErrNotFound
		}
		if err != nil {
			return Book{}, "", err
		}
	}
	saved, err := scanBook(tx.QueryRowContext(ctx, `UPDATE books
		SET title=?,author=?,uploader=?,category=?,description=?,filename=coalesce(nullif(?,''),filename),
		    pdf=CASE WHEN ? THEN x'' ELSE pdf END, revision=revision+CASE WHEN ? THEN 1 ELSE 0 END,
		    pdf_file=coalesce(nullif(?,''),pdf_file), pdf_size=CASE WHEN ? THEN ? ELSE pdf_size END,
		    pdf_stored_size=CASE WHEN ? THEN ? ELSE pdf_stored_size END,
		    cover=CASE WHEN ? THEN NULL ELSE coalesce(?,cover) END,updated=?
		WHERE id=? RETURNING `+bookCols,
		b.Title, b.Author, b.Uploader, b.Category, b.Description, b.Filename,
		pdfFile != "", pdfFile != "", pdfFile, pdfFile != "", b.Size, pdfFile != "", b.StoredSize, removeCover, cover, now(), b.ID))
	if err != nil {
		return Book{}, "", err
	}
	return saved, previous, tx.Commit()
}

func (s *Store) BookCover(ctx context.Context, id int64) ([]byte, error) {
	var cover []byte
	err := s.db.QueryRowContext(ctx, "SELECT cover FROM books WHERE id=? AND cover IS NOT NULL", id).Scan(&cover)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNotFound
	}
	return cover, err
}

type BookDocument struct {
	Name       string
	File       string
	Size       int64
	LegacyData []byte
}

func (s *Store) BookPDF(ctx context.Context, id int64, revision int) (BookDocument, error) {
	var doc BookDocument
	err := s.db.QueryRowContext(ctx, "SELECT filename,pdf_file,pdf_size,pdf FROM books WHERE id=? AND (?=0 OR revision=?)", id, revision, revision).
		Scan(&doc.Name, &doc.File, &doc.Size, &doc.LegacyData)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNotFound
	}
	return doc, err
}

func (s *Store) DeleteBook(ctx context.Context, id int64) (string, error) {
	var file string
	err := s.db.QueryRowContext(ctx, "DELETE FROM books WHERE id=? RETURNING pdf_file", id).Scan(&file)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNotFound
	}
	return file, err
}

type BookAnnotation struct {
	ID       int64        `json:"id"`
	Revision int          `json:"revision"`
	Page     int          `json:"page"`
	Quote    string       `json:"quote"`
	Color    string       `json:"color"`
	Note     string       `json:"note"`
	Rects    [][4]float64 `json:"rects"`
}

func (s *Store) BookAnnotations(ctx context.Context, bookID int64) ([]BookAnnotation, error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT id,revision,page,quote,color,note,rects FROM book_annotations WHERE book_id=? ORDER BY revision DESC,page,id", bookID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	result := []BookAnnotation{}
	for rows.Next() {
		var a BookAnnotation
		var rects string
		if err := rows.Scan(&a.ID, &a.Revision, &a.Page, &a.Quote, &a.Color, &a.Note, &rects); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(rects), &a.Rects); err != nil {
			return nil, err
		}
		result = append(result, a)
	}
	return result, rows.Err()
}

func (s *Store) AddBookAnnotation(ctx context.Context, bookID int64, a BookAnnotation) (BookAnnotation, error) {
	rects, err := json.Marshal(a.Rects)
	if err != nil {
		return a, err
	}
	err = s.db.QueryRowContext(ctx, `INSERT INTO book_annotations(book_id,revision,page,quote,color,note,rects)
		SELECT id,revision,?,?,?,?,? FROM books WHERE id=? AND revision=? RETURNING id`,
		a.Page, a.Quote, a.Color, a.Note, string(rects), bookID, a.Revision).Scan(&a.ID)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNotFound
	}
	return a, err
}

func (s *Store) EditBookAnnotation(ctx context.Context, bookID, id int64, color, note string) error {
	var updated int64
	err := s.db.QueryRowContext(ctx,
		"UPDATE book_annotations SET color=?,note=? WHERE id=? AND book_id=? RETURNING id", color, note, id, bookID).Scan(&updated)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

func (s *Store) DeleteBookAnnotation(ctx context.Context, bookID, id int64) error {
	var deleted int64
	err := s.db.QueryRowContext(ctx,
		"DELETE FROM book_annotations WHERE id=? AND book_id=? RETURNING id", id, bookID).Scan(&deleted)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

// ExternalBookFiles lists the PDFs stored outside SQLite. Older inline PDFs
// are already included in the database snapshot.
func (s *Store) ExternalBookFiles(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT DISTINCT pdf_file FROM books WHERE pdf_file <> ''")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var files []string
	for rows.Next() {
		var file string
		if err := rows.Scan(&file); err != nil {
			return nil, err
		}
		files = append(files, file)
	}
	return files, rows.Err()
}

type BookStorage struct {
	ID   int64
	File string
	Size int64
}

// UncompressedBooks returns file-backed PDFs eligible for storage optimization.
func (s *Store) UncompressedBooks(ctx context.Context) ([]BookStorage, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id,pdf_file,pdf_size FROM books WHERE pdf_file LIKE '%.pdf' ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var files []BookStorage
	for rows.Next() {
		var file BookStorage
		if err := rows.Scan(&file.ID, &file.File, &file.Size); err != nil {
			return nil, err
		}
		files = append(files, file)
	}
	return files, rows.Err()
}

// ReplaceBookStorage only updates the representation of the same revision.
func (s *Store) ReplaceBookStorage(ctx context.Context, id int64, original, archive string, size int64) (bool, error) {
	result, err := s.db.ExecContext(ctx, "UPDATE books SET pdf_file=?, pdf_stored_size=? WHERE id=? AND pdf_file=?", archive, size, id, original)
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n == 1, err
}
