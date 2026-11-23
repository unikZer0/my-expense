DROP INDEX IF EXISTS refresh_token_sessions_family_idx;
ALTER TABLE refresh_token_sessions DROP COLUMN family_id;
