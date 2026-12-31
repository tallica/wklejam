-- Deleted words leave the index at once; the rebuild clears those already left behind.
INSERT INTO items_fts (items_fts, rank) VALUES ('secure-delete', 1);
INSERT INTO items_fts (items_fts) VALUES ('rebuild');
