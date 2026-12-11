-- ToolBook — https://github.com/Yescrypt/ToolBook
-- Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

ALTER TABLE books ADD COLUMN uploader TEXT NOT NULL DEFAULT '';
ALTER TABLE books ADD COLUMN cover BLOB;
ALTER TABLE books ADD COLUMN revision INTEGER NOT NULL DEFAULT 1;

CREATE TABLE book_annotations (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  book_id INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
  revision INTEGER NOT NULL,
  page INTEGER NOT NULL,
  quote TEXT NOT NULL,
  color TEXT NOT NULL,
  note TEXT NOT NULL,
  rects TEXT NOT NULL
);

CREATE INDEX book_annotations_book ON book_annotations(book_id, revision, page, id);
