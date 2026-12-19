-- ToolBook — https://github.com/Yescrypt/ToolBook
-- Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

ALTER TABLE books ADD COLUMN community_id TEXT NOT NULL DEFAULT '';
ALTER TABLE books ADD COLUMN community_pr TEXT NOT NULL DEFAULT '';
ALTER TABLE books ADD COLUMN private_only INTEGER NOT NULL DEFAULT 0;
