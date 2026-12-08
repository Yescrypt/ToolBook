-- ToolBook — https://github.com/Yescrypt/ToolBook
-- Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

-- Notes: a free-form personal knowledge base (snippets, findings, ideas) —
-- local-only, like favorites/history/targets (never synced, only ever
-- backed up when the user opts into including local-only data).
CREATE TABLE notes (
  id      INTEGER PRIMARY KEY,
  title   TEXT NOT NULL,
  body    TEXT NOT NULL,
  created TEXT NOT NULL,
  updated TEXT NOT NULL
);
CREATE INDEX notes_updated ON notes(updated DESC);

-- Tags are free-form (user types a new one or picks a previously used one),
-- so a join table — not a fixed bitmask like commands.tag_mask — is what
-- supports an unbounded, user-grown tag set and an efficient "all tags in
-- use" lookup for the picker's autocomplete.
CREATE TABLE note_tags (
  note_id INTEGER NOT NULL REFERENCES notes(id) ON DELETE CASCADE,
  tag     TEXT NOT NULL,
  PRIMARY KEY (note_id, tag)
);
CREATE INDEX note_tags_tag ON note_tags(tag);
