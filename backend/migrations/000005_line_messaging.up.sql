CREATE UNIQUE INDEX platform_accounts_one_line_per_user ON user_platform_accounts(user_id,platform) WHERE platform='line';
CREATE TABLE line_link_codes (
 user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
 code_hash TEXT NOT NULL UNIQUE,
 expires_at TIMESTAMPTZ NOT NULL DEFAULT now()+interval '5 minutes',
 used_at TIMESTAMPTZ,
 account_id UUID REFERENCES user_platform_accounts(id) ON DELETE SET NULL
);
ALTER TABLE ai_expense_drafts ADD COLUMN cancelled_at TIMESTAMPTZ;
ALTER TABLE webhook_events ADD COLUMN payload JSONB NOT NULL DEFAULT '{}',
 ADD COLUMN attempts INT NOT NULL DEFAULT 0,
 ADD COLUMN available_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 ADD COLUMN locked_until TIMESTAMPTZ,
 ADD COLUMN lease_token UUID,
 ADD COLUMN error_code TEXT,
 ADD COLUMN account_id UUID,
 ADD COLUMN owner_id UUID,
 ADD COLUMN draft_id UUID;
CREATE INDEX webhook_events_queue_idx ON webhook_events(platform,status,available_at);
CREATE TABLE line_outbox (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
 event_id UUID NOT NULL UNIQUE REFERENCES webhook_events(id) ON DELETE CASCADE,
 subject TEXT NOT NULL,
 account_id UUID,
 messages JSONB NOT NULL,
 status TEXT NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','processing','completed','failed')),
 attempts INT NOT NULL DEFAULT 0,
 available_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 locked_until TIMESTAMPTZ,
 lease_token UUID,
 error_code TEXT,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX line_outbox_queue_idx ON line_outbox(status,available_at);
CREATE TABLE line_draft_actions (
 token_hash TEXT PRIMARY KEY,
 kind TEXT NOT NULL CHECK(kind IN ('confirm','cancel')),
 draft_id UUID NOT NULL REFERENCES ai_expense_drafts(id) ON DELETE CASCADE,
 account_id UUID NOT NULL REFERENCES user_platform_accounts(id) ON DELETE CASCADE,
 expires_at TIMESTAMPTZ NOT NULL
);
CREATE TABLE line_sender_limits (
 bucket_key TEXT PRIMARY KEY,
 started_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 attempts INT NOT NULL DEFAULT 1
);
