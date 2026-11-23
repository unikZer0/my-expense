CREATE TABLE ai_expense_drafts (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
 user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 expenses JSONB NOT NULL CHECK (jsonb_typeof(expenses) = 'array'),
 timezone TEXT NOT NULL,
 expires_at TIMESTAMPTZ NOT NULL DEFAULT (now() + interval '10 minutes'),
 confirmed_at TIMESTAMPTZ,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX ai_expense_drafts_owner_idx ON ai_expense_drafts(user_id, id);
CREATE INDEX ai_expense_drafts_expiry_idx ON ai_expense_drafts(expires_at);
