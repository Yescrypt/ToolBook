-- ToolBook — https://github.com/Yescrypt/ToolBook
-- Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

ALTER TABLE books ADD COLUMN pdf_file TEXT NOT NULL DEFAULT '';
ALTER TABLE books ADD COLUMN pdf_size INTEGER NOT NULL DEFAULT 0;
