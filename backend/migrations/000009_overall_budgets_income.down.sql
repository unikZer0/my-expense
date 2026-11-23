DROP TABLE line_income_actions;
DROP TABLE line_income_batches;
DROP TABLE incomes;
DROP INDEX budgets_overall_month_idx;
ALTER TABLE plans DROP CONSTRAINT recurring_category_required;
-- Overall budgets must be removed explicitly before downgrading; never discard them here.
ALTER TABLE plans ALTER COLUMN category_id SET NOT NULL;
