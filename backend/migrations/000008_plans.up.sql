CREATE TABLE plans (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
 user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 kind TEXT NOT NULL CHECK(kind IN ('budget','recurring')),
 name TEXT NOT NULL,
 amount NUMERIC(20,4) NOT NULL CHECK(amount>0),
 currency CHAR(3) NOT NULL,
 category_id UUID NOT NULL REFERENCES categories(id),
 plan_date DATE NOT NULL,
 frequency TEXT NOT NULL CHECK(frequency IN ('daily','weekly','monthly','yearly')),
 enabled BOOLEAN NOT NULL DEFAULT false,
 timezone TEXT NOT NULL,
 anchor_day INT NOT NULL CHECK(anchor_day BETWEEN 1 AND 31),
 created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX plans_owner_idx ON plans(user_id,kind,plan_date);
CREATE INDEX plans_due_idx ON plans(plan_date) WHERE kind='recurring' AND enabled;
CREATE UNIQUE INDEX budgets_category_month_idx ON plans(user_id,category_id,currency,plan_date) WHERE kind='budget';
CREATE TABLE recurring_occurrences (
 plan_id UUID NOT NULL,
 occurrence_date DATE NOT NULL,
 expense_id UUID REFERENCES expenses(id) ON DELETE SET NULL,
 PRIMARY KEY(plan_id,occurrence_date)
);
