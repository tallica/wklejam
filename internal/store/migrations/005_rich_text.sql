-- RTF and HTML copied with a text item, pasted back with it; NULL when none.
ALTER TABLE items ADD COLUMN rtf BLOB;
ALTER TABLE items ADD COLUMN html BLOB;
