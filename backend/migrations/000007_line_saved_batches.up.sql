CREATE TABLE line_saved_batches (
 draft_id UUID PRIMARY KEY REFERENCES ai_expense_drafts(id) ON DELETE CASCADE,
 account_id UUID NOT NULL,
 expenses JSONB NOT NULL,
 undone_at TIMESTAMPTZ
);
