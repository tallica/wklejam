-- Times are Unix milliseconds; ids and deletes are in docs/ARCHITECTURE.md.

CREATE TABLE items (
	seq        INTEGER PRIMARY KEY, -- items_fts rowid; VACUUM may renumber an implicit one
	id         TEXT    NOT NULL UNIQUE,
	kind       TEXT    NOT NULL CHECK (kind IN ('text', 'image')),
	text       TEXT    NOT NULL DEFAULT '',
	blob_path  TEXT    NOT NULL DEFAULT '',
	width      INTEGER NOT NULL DEFAULT 0,
	height     INTEGER NOT NULL DEFAULT 0,
	-- Cleared on delete, so a tombstone keeps no trace of the content.
	hash       TEXT    UNIQUE,
	source_app TEXT    NOT NULL DEFAULT '',
	title      TEXT    NOT NULL DEFAULT '',
	language   TEXT    NOT NULL DEFAULT '',
	pinned     INTEGER NOT NULL DEFAULT 0,
	created_at INTEGER NOT NULL,
	used_at    INTEGER NOT NULL,
	updated_at INTEGER NOT NULL,
	deleted_at INTEGER
);

CREATE INDEX items_used_at ON items (used_at DESC) WHERE deleted_at IS NULL;

CREATE TABLE labels (
	id         TEXT    PRIMARY KEY,
	name       TEXT    NOT NULL,
	color      TEXT    NOT NULL DEFAULT '',
	updated_at INTEGER NOT NULL,
	deleted_at INTEGER
);

-- Unique among live labels, so a deleted name can be used again.
CREATE UNIQUE INDEX labels_name ON labels (name) WHERE deleted_at IS NULL;

CREATE TABLE item_labels (
	item_id  TEXT NOT NULL REFERENCES items (id) ON DELETE CASCADE,
	label_id TEXT NOT NULL REFERENCES labels (id) ON DELETE CASCADE,
	PRIMARY KEY (item_id, label_id)
);

CREATE INDEX item_labels_label ON item_labels (label_id);

CREATE TABLE settings (
	key   TEXT PRIMARY KEY,
	value TEXT NOT NULL
);

INSERT INTO settings (key, value) VALUES
	('history.limit', '1000'),
	('history.paused', 'false');

CREATE VIRTUAL TABLE items_fts USING fts5 (
	text, title,
	content = 'items', content_rowid = 'seq',
	tokenize = 'unicode61 remove_diacritics 2'
);

CREATE TRIGGER items_fts_insert AFTER INSERT ON items BEGIN
	INSERT INTO items_fts (rowid, text, title) VALUES (new.seq, new.text, new.title);
END;

CREATE TRIGGER items_fts_delete AFTER DELETE ON items BEGIN
	INSERT INTO items_fts (items_fts, rowid, text, title) VALUES ('delete', old.seq, old.text, old.title);
END;

CREATE TRIGGER items_fts_update AFTER UPDATE OF text, title ON items BEGIN
	INSERT INTO items_fts (items_fts, rowid, text, title) VALUES ('delete', old.seq, old.text, old.title);
	INSERT INTO items_fts (rowid, text, title) VALUES (new.seq, new.text, new.title);
END;
