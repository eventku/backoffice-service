-- Pemilik event = id akun di identity-service (database lain), jadi tanpa FK.
-- NULL = event lama tanpa pemilik; hanya admin yang bisa mengelolanya sampai
-- diisi: UPDATE events SET author_id = <id akun> WHERE id IN (...);
ALTER TABLE events ADD COLUMN author_id BIGINT;
CREATE INDEX idx_events_author_id ON events (author_id);
