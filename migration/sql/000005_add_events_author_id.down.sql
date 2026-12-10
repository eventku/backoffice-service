DROP INDEX IF EXISTS idx_events_author_id;
ALTER TABLE events DROP COLUMN IF EXISTS author_id;
