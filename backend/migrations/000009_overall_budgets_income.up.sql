ALTER TABLE plans ALTER COLUMN category_id DROP NOT NULL;
ALTER TABLE plans ADD CONSTRAINT recurring_category_required CHECK(kind='budget' OR category_id IS NOT NULL);
CREATE UNIQUE INDEX budgets_overall_month_idx ON plans(user_id,currency,plan_date) WHERE kind='budget' AND category_id IS NULL;
CREATE TABLE incomes (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
 user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 amount NUMERIC(20,4) NOT NULL CHECK(amount>0), currency CHAR(3) NOT NULL,
 source TEXT NOT NULL, description TEXT NOT NULL, income_date TIMESTAMPTZ NOT NULL,
 notes TEXT NOT NULL DEFAULT '', created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(), updated_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX incomes_owner_date_idx ON incomes(user_id,income_date DESC,id);
CREATE TABLE line_income_batches (
 event_id UUID PRIMARY KEY REFERENCES webhook_events(id) ON DELETE CASCADE,
 account_id UUID NOT NULL, incomes JSONB NOT NULL,
 expires_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()+interval '10 minutes',
 undone_at TIMESTAMPTZ
);
CREATE TABLE line_income_actions (
 token_hash TEXT PRIMARY KEY,
 event_id UUID NOT NULL REFERENCES line_income_batches(event_id) ON DELETE CASCADE,
 account_id UUID NOT NULL REFERENCES user_platform_accounts(id) ON DELETE CASCADE,
 expires_at TIMESTAMPTZ NOT NULL
);
