-- Image files found with no item, and when they first were, so that Purge can wait.
CREATE TABLE orphan_images (
	name    TEXT    PRIMARY KEY,
	seen_at INTEGER NOT NULL
);
