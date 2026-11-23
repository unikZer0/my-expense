ALTER TABLE refresh_token_sessions ADD COLUMN family_id UUID NOT NULL DEFAULT gen_random_uuid();
CREATE INDEX refresh_token_sessions_family_idx ON refresh_token_sessions(family_id);
