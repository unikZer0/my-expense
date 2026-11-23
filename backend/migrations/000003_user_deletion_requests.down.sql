DROP INDEX IF EXISTS users_pending_deletion_idx;
ALTER TABLE users DROP COLUMN deletion_requested_at;
