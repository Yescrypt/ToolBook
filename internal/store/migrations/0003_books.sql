-- ToolBook — https://github.com/Yescrypt/ToolBook
-- Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

CREATE TABLE books (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  title TEXT NOT NULL,
  author TEXT NOT NULL DEFAULT '',
  category TEXT NOT NULL DEFAULT '',
  description TEXT NOT NULL DEFAULT '',
  filename TEXT NOT NULL,
  pdf BLOB NOT NULL,
  updated TEXT NOT NULL
);
