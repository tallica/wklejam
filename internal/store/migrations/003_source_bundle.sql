-- The bundle id of the app that copied, so the panel can find its icon.
ALTER TABLE items ADD COLUMN source_bundle TEXT NOT NULL DEFAULT '';
