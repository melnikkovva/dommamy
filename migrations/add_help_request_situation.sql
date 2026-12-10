ALTER TABLE help_request
    ADD COLUMN situation TEXT NOT NULL DEFAULT ('') AFTER description;