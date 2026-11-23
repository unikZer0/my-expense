ALTER TABLE users ADD COLUMN deletion_requested_at TIMESTAMPTZ;
CREATE INDEX users_pending_deletion_idx ON users(deletion_requested_at) WHERE status = 'pending_deletion';
