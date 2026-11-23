DROP TABLE line_sender_limits;
DROP TABLE line_draft_actions;
DROP TABLE line_outbox;
DROP INDEX webhook_events_queue_idx;
ALTER TABLE webhook_events DROP COLUMN payload,DROP COLUMN attempts,DROP COLUMN available_at,DROP COLUMN locked_until,DROP COLUMN lease_token,DROP COLUMN error_code,DROP COLUMN account_id,DROP COLUMN owner_id,DROP COLUMN draft_id;
ALTER TABLE ai_expense_drafts DROP COLUMN cancelled_at;
DROP TABLE line_link_codes;
DROP INDEX platform_accounts_one_line_per_user;
