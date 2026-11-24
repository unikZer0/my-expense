CREATE TABLE line_conversations (
 account_id UUID PRIMARY KEY REFERENCES user_platform_accounts(id) ON DELETE CASCADE,
 user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 history JSONB NOT NULL DEFAULT '[]', last_command TEXT NOT NULL DEFAULT '',
 last_timestamp BIGINT NOT NULL, expires_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX line_conversations_expiry_idx ON line_conversations(expires_at);
CREATE TABLE line_intents (
 event_id UUID PRIMARY KEY REFERENCES webhook_events(id) ON DELETE CASCADE,
 account_id UUID NOT NULL REFERENCES user_platform_accounts(id) ON DELETE CASCADE,
 user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 decision JSONB NOT NULL
);