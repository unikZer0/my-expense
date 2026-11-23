package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"myexpense/backend/internal/models"
)

type AIDraftRepository struct{ Pool *pgxpool.Pool }

func (r *AIDraftRepository) CancelForPlatform(ctx context.Context, owner, id, accountID string) error {
	tx, err := (&CategoryRepository{Pool: r.Pool}).begin(ctx, owner)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var linked bool
	if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM user_platform_accounts WHERE user_id=$1 AND id=$2 AND platform='line')`, owner, accountID).Scan(&linked); err != nil {
		return err
	}
	if !linked {
		return models.ErrLineNotLinked
	}
	draft, err := scanAIDraft(tx.QueryRow(ctx, `SELECT `+aiDraftColumns+` FROM ai_expense_drafts WHERE user_id=$1 AND id=$2 FOR UPDATE`, owner, id))
	if err != nil {
		return err
	}
	if draft.ConfirmedAt != nil {
		batch, err := scanLineSavedBatch(tx.QueryRow(ctx, `SELECT b.draft_id::text,b.expenses,d.timezone,d.expires_at,b.undone_at IS NOT NULL FROM line_saved_batches b JOIN ai_expense_drafts d ON d.id=b.draft_id WHERE d.user_id=$1 AND b.draft_id=$2 AND b.account_id=$3 FOR UPDATE OF b`, owner, id, accountID))
		if errors.Is(err, models.ErrAIDraftNotFound) {
			return models.ErrAIDraftConfirmed
		}
		if err != nil {
			return err
		}
		if batch.Undone {
			return nil
		}
		var eligible bool
		if err = tx.QueryRow(ctx, `SELECT expires_at>clock_timestamp() FROM ai_expense_drafts WHERE id=$1`, id).Scan(&eligible); err != nil {
			return err
		}
		if !eligible {
			return models.ErrAIDraftExpired
		}
		for _, expense := range batch.Expenses {
			if _, err = tx.Exec(ctx, `DELETE FROM expenses WHERE user_id=$1 AND id=$2`, owner, expense.ID); err != nil {
				return err
			}
		}
		if _, err = tx.Exec(ctx, `UPDATE line_saved_batches SET undone_at=clock_timestamp() WHERE draft_id=$1`, id); err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `UPDATE ai_expense_drafts SET cancelled_at=clock_timestamp() WHERE id=$1`, id); err != nil {
			return err
		}
		return tx.Commit(ctx)
	}
	if _, err = tx.Exec(ctx, `UPDATE ai_expense_drafts SET cancelled_at=COALESCE(cancelled_at,clock_timestamp()) WHERE user_id=$1 AND id=$2`, owner, id); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

const aiDraftColumns = `id::text,expenses,timezone,expires_at,confirmed_at,cancelled_at`

func scanAIDraft(row pgx.Row) (models.AIDraft, error) {
	var draft models.AIDraft
	var raw []byte
	err := row.Scan(&draft.ID, &raw, &draft.Timezone, &draft.ExpiresAt, &draft.ConfirmedAt, &draft.CancelledAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return draft, models.ErrAIDraftNotFound
	}
	if err != nil {
		return draft, err
	}
	err = json.Unmarshal(raw, &draft.Expenses)
	draft.RequiresConfirmation = true
	return draft, err
}
func (r *AIDraftRepository) Create(ctx context.Context, owner, timezone string, expenses []models.ParsedExpense) (models.AIDraft, error) {
	tx, err := (&CategoryRepository{Pool: r.Pool}).begin(ctx, owner)
	if err != nil {
		return models.AIDraft{}, err
	}
	defer tx.Rollback(ctx)
	// Bound opportunistic cleanup; source messages are never stored in drafts.
	if _, err = tx.Exec(ctx, `DELETE FROM ai_expense_drafts WHERE id IN (SELECT id FROM ai_expense_drafts WHERE expires_at < now()-interval '1 day' ORDER BY expires_at LIMIT 100)`); err != nil {
		return models.AIDraft{}, err
	}
	raw, err := json.Marshal(expenses)
	if err != nil {
		return models.AIDraft{}, err
	}
	draft, err := scanAIDraft(tx.QueryRow(ctx, `INSERT INTO ai_expense_drafts(user_id,expenses,timezone) VALUES($1,$2::jsonb,$3) RETURNING `+aiDraftColumns, owner, raw, timezone))
	if err != nil {
		return draft, err
	}
	return draft, tx.Commit(ctx)
}
func (r *AIDraftRepository) Get(ctx context.Context, owner, id string) (models.AIDraft, error) {
	return scanAIDraft(r.Pool.QueryRow(ctx, `SELECT `+aiDraftColumns+` FROM ai_expense_drafts WHERE user_id=$1 AND id=$2 AND EXISTS(SELECT 1 FROM users WHERE id=$1 AND status='active')`, owner, id))
}
func (r *AIDraftRepository) Confirm(ctx context.Context, owner, id string, patches []models.ExpensePatch) ([]models.Expense, error) {
	return r.confirm(ctx, owner, id, "", patches)
}
func (r *AIDraftRepository) ConfirmForPlatform(ctx context.Context, owner, id, accountID string, patches []models.ExpensePatch) ([]models.Expense, error) {
	return r.confirm(ctx, owner, id, accountID, patches)
}
func (r *AIDraftRepository) confirm(ctx context.Context, owner, id, accountID string, patches []models.ExpensePatch) ([]models.Expense, error) {
	tx, err := (&CategoryRepository{Pool: r.Pool}).begin(ctx, owner)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	if accountID != "" {
		var linked bool
		if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM user_platform_accounts WHERE user_id=$1 AND id=$2 AND platform='line')`, owner, accountID).Scan(&linked); err != nil {
			return nil, err
		}
		if !linked {
			return nil, models.ErrLineNotLinked
		}
	}
	var eligible bool
	var confirmed bool
	var cancelled bool
	var count int
	err = tx.QueryRow(ctx, `SELECT expires_at>clock_timestamp(),confirmed_at IS NOT NULL,cancelled_at IS NOT NULL,jsonb_array_length(expenses) FROM ai_expense_drafts WHERE user_id=$1 AND id=$2 FOR UPDATE`, owner, id).Scan(&eligible, &confirmed, &cancelled, &count)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, models.ErrAIDraftNotFound
	}
	if err != nil {
		return nil, err
	}
	if cancelled {
		return nil, models.ErrAIDraftCancelled
	}
	if confirmed {
		return nil, models.ErrAIDraftConfirmed
	}
	if !eligible {
		return nil, models.ErrAIDraftExpired
	}
	if len(patches) < 1 || len(patches) > 10 || len(patches) > count {
		return nil, &models.ValidationError{Fields: []models.FieldError{{Field: "expenses", Code: "INVALID_BATCH", Message: "Review only expenses from this draft."}}}
	}
	for _, patch := range patches {
		if patch.CategoryID == nil {
			return nil, models.ErrExpenseCategory
		}
		var category string
		err = tx.QueryRow(ctx, `SELECT id::text FROM categories WHERE id=$2 AND (user_id=$1 OR user_id IS NULL) FOR KEY SHARE`, owner, *patch.CategoryID).Scan(&category)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, models.ErrExpenseCategory
		}
		if err != nil {
			return nil, err
		}
	}
	result := make([]models.Expense, 0, len(patches))
	for _, patch := range patches {
		notes := ""
		if patch.Notes != nil {
			notes = *patch.Notes
		}
		expense, err := scanExpense(tx.QueryRow(ctx, `INSERT INTO expenses AS e(user_id,amount,currency,description,category_id,expense_date,notes) VALUES($1,$2::numeric,$3,$4,$5,$6::timestamptz,$7) RETURNING `+expenseColumns, owner, patch.Amount, patch.Currency, patch.Description, patch.CategoryID, patch.ExpenseDate, notes))
		if err != nil {
			return nil, err
		}
		result = append(result, expense)
	}
	tag, err := tx.Exec(ctx, `UPDATE ai_expense_drafts SET confirmed_at=clock_timestamp() WHERE user_id=$1 AND id=$2 AND confirmed_at IS NULL AND cancelled_at IS NULL AND expires_at>clock_timestamp()`, owner, id)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() != 1 {
		return nil, models.ErrAIDraftExpired
	}
	if accountID != "" {
		raw, err := json.Marshal(result)
		if err != nil {
			return nil, err
		}
		if _, err = tx.Exec(ctx, `INSERT INTO line_saved_batches(draft_id,account_id,expenses) VALUES($1,$2,$3::jsonb)`, id, accountID, raw); err != nil {
			return nil, err
		}
	}
	return result, tx.Commit(ctx)
}

func scanLineSavedBatch(row pgx.Row) (models.LineSavedBatch, error) {
	var batch models.LineSavedBatch
	var raw []byte
	err := row.Scan(&batch.DraftID, &raw, &batch.Timezone, &batch.ExpiresAt, &batch.Undone)
	if errors.Is(err, pgx.ErrNoRows) {
		return batch, models.ErrAIDraftNotFound
	}
	if err != nil {
		return batch, err
	}
	err = json.Unmarshal(raw, &batch.Expenses)
	return batch, err
}
func (r *AIDraftRepository) GetSavedForPlatform(ctx context.Context, owner, id, accountID string) (models.LineSavedBatch, error) {
	return scanLineSavedBatch(r.Pool.QueryRow(ctx, `SELECT b.draft_id::text,b.expenses,d.timezone,d.expires_at,b.undone_at IS NOT NULL FROM line_saved_batches b JOIN ai_expense_drafts d ON d.id=b.draft_id JOIN users u ON u.id=d.user_id JOIN user_platform_accounts a ON a.id=b.account_id AND a.user_id=u.id AND a.platform='line' WHERE d.user_id=$1 AND b.draft_id=$2 AND b.account_id=$3 AND u.status='active'`, owner, id, accountID))
}
