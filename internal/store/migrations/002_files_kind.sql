-- Adds the 'files' kind. SQLite cannot change a CHECK, so items is rebuilt.
-- DROP TABLE cascades into item_labels, so those rows are kept aside; it fires
-- no triggers, and seq is copied, so items_fts stays in step.

CREATE TEMP TABLE item_labels_kept AS SELECT item_id, label_id FROM item_labels;

CREATE TABLE items_new (
	seq        INTEGER PRIMARY KEY,
	id         TEXT    NOT NULL UNIQUE,
	kind       TEXT    NOT NULL CHECK (kind IN ('text', 'image', 'files')),
	text       TEXT    NOT NULL DEFAULT '',
	blob_path  TEXT    NOT NULL DEFAULT '',
	width      INTEGER NOT NULL DEFAULT 0,
	height     INTEGER NOT NULL DEFAULT 0,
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

INSERT INTO items_new
	SELECT seq, id, kind, text, blob_path, width, height, hash, source_app, title,
		language, pinned, created_at, used_at, updated_at, deleted_at
	FROM items;

DROP TABLE items;
ALTER TABLE items_new RENAME TO items;

CREATE INDEX items_used_at ON items (used_at DESC) WHERE deleted_at IS NULL;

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

INSERT INTO item_labels SELECT item_id, label_id FROM temp.item_labels_kept;
DROP TABLE temp.item_labels_kept;
