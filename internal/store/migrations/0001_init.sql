-- ToolBook — https://github.com/Yescrypt/ToolBook
-- Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

CREATE TABLE tools (
  slug            TEXT PRIMARY KEY,
  name            TEXT NOT NULL,
  section         TEXT NOT NULL,
  extra_sections  TEXT NOT NULL DEFAULT '[]',      -- JSON array
  desc_uz         TEXT, desc_en TEXT,
  homepage        TEXT, repo TEXT,
  icon_type       TEXT NOT NULL DEFAULT 'letter',  -- simpleicons|upload|letter
  icon_value      TEXT,
  os              TEXT NOT NULL DEFAULT '[]',
  install         TEXT NOT NULL DEFAULT '[]',
  tags            TEXT NOT NULL DEFAULT '[]',
  source          TEXT NOT NULL,                   -- core|local|override
  deleted         INTEGER NOT NULL DEFAULT 0,      -- tombstone (core uchun)
  dirty           INTEGER NOT NULL DEFAULT 0,      -- sync kutmoqda
  created TEXT NOT NULL, updated TEXT NOT NULL
);
CREATE INDEX tools_section ON tools(section) WHERE deleted = 0;

CREATE TABLE categories (
  tool_slug TEXT NOT NULL REFERENCES tools(slug) ON DELETE CASCADE,
  slug      TEXT NOT NULL,
  name_uz   TEXT, name_en TEXT,
  ord       INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (tool_slug, slug)
);

CREATE TABLE commands (
  pk           INTEGER PRIMARY KEY,               -- FTS rowid uchun
  id           TEXT NOT NULL UNIQUE,              -- ULID
  tool_slug    TEXT NOT NULL REFERENCES tools(slug) ON DELETE CASCADE,
  category     TEXT NOT NULL,
  title_uz     TEXT, title_en TEXT,
  command      TEXT NOT NULL,
  norm_hash    TEXT NOT NULL,                     -- SPEC §6.7
  expl_uz      TEXT, expl_en TEXT,                -- explanation JSON
  targets      TEXT NOT NULL DEFAULT '[]',
  target_mask  INTEGER NOT NULL DEFAULT 0,        -- bitmask, tez filtr uchun
  tag_mask     INTEGER NOT NULL DEFAULT 0,        -- real=1 beginner=2 noisy=4 stealth=8
  risk         INTEGER NOT NULL,                  -- 0 passive, 1 noisy, 2 attack
  os           TEXT,
  author       TEXT,
  source       TEXT NOT NULL,                     -- core|local|override
  deleted      INTEGER NOT NULL DEFAULT 0,
  dirty        INTEGER NOT NULL DEFAULT 0,
  created TEXT NOT NULL, updated TEXT NOT NULL,
  FOREIGN KEY (tool_slug, category) REFERENCES categories(tool_slug, slug)
);
CREATE UNIQUE INDEX commands_dup  ON commands(tool_slug, norm_hash) WHERE deleted = 0;
CREATE INDEX commands_list ON commands(tool_slug, category, id) WHERE deleted = 0;
CREATE INDEX commands_risk ON commands(tool_slug, risk) WHERE deleted = 0;

CREATE VIRTUAL TABLE commands_fts USING fts5(
  title_uz, title_en, command, summary_uz, summary_en, tool_slug UNINDEXED,
  content='', contentless_delete=1,
  tokenize = "unicode61 remove_diacritics 2 tokenchars '-_./:'"
);

CREATE TRIGGER commands_fts_ai AFTER INSERT ON commands BEGIN
  INSERT INTO commands_fts(rowid, title_uz, title_en, command, summary_uz, summary_en, tool_slug)
  VALUES (new.pk, new.title_uz, new.title_en, new.command, NULL, NULL, new.tool_slug);
END;

-- contentless_delete=1 tables are deleted from directly (the classic
-- INSERT ... VALUES ('delete', rowid) special command is rejected here).
CREATE TRIGGER commands_fts_ad AFTER DELETE ON commands BEGIN
  DELETE FROM commands_fts WHERE rowid = old.pk;
END;

CREATE TRIGGER commands_fts_au AFTER UPDATE ON commands BEGIN
  DELETE FROM commands_fts WHERE rowid = old.pk;
  INSERT INTO commands_fts(rowid, title_uz, title_en, command, summary_uz, summary_en, tool_slug)
  VALUES (new.pk, new.title_uz, new.title_en, new.command, NULL, NULL, new.tool_slug);
END;

CREATE TABLE workflows (
  slug TEXT PRIMARY KEY, title_uz TEXT, title_en TEXT, desc_uz TEXT, desc_en TEXT,
  targets TEXT NOT NULL DEFAULT '[]', risk INTEGER NOT NULL, tags TEXT NOT NULL DEFAULT '[]',
  steps TEXT NOT NULL,                              -- JSON
  author TEXT, source TEXT NOT NULL, deleted INTEGER NOT NULL DEFAULT 0,
  dirty INTEGER NOT NULL DEFAULT 0, created TEXT NOT NULL, updated TEXT NOT NULL
);

-- faqat lokal jadvallar (HECH QACHON eksport/sync qilinmaydi)
CREATE TABLE favorites (command_id TEXT PRIMARY KEY, added TEXT NOT NULL);
CREATE TABLE history   (id INTEGER PRIMARY KEY, command_id TEXT NOT NULL, copied_at TEXT NOT NULL);
CREATE INDEX history_time ON history(copied_at DESC);
CREATE TABLE targets   (id INTEGER PRIMARY KEY, kind TEXT NOT NULL, value TEXT NOT NULL,
                        label TEXT, active INTEGER NOT NULL DEFAULT 0, created TEXT NOT NULL);
CREATE TABLE settings  (key TEXT PRIMARY KEY, value TEXT NOT NULL);
CREATE TABLE sync_log  (id INTEGER PRIMARY KEY, started TEXT, finished TEXT, status TEXT,
                        commit_sha TEXT, pr_url TEXT, message TEXT);
