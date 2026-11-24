package repositories

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
)

// LatestLineSave returns only an eligible batch belonging to the active binding.
func (r *LineRepository) LatestLineSave(ctx context.Context, owner, account string) (string, string, error) {
	var kind, id string
	err := r.Pool.QueryRow(ctx, `SELECT kind,id FROM (
 SELECT 'expense' AS kind,b.draft_id::text AS id,d.confirmed_at AS saved_at
 FROM line_saved_batches b JOIN ai_expense_drafts d ON d.id=b.draft_id
 WHERE d.user_id=$1 AND b.account_id=$2 AND b.undone_at IS NULL AND d.expires_at>clock_timestamp()
 UNION ALL
 SELECT 'income',b.event_id::text,b.expires_at-interval '10 minutes'
 FROM line_income_batches b JOIN webhook_events w ON w.id=b.event_id
 WHERE w.owner_id=$1 AND b.account_id=$2 AND b.undone_at IS NULL AND b.expires_at>clock_timestamp()
 ) eligible WHERE EXISTS(SELECT 1 FROM user_platform_accounts a JOIN users u ON u.id=a.user_id WHERE a.id=$2 AND a.user_id=$1 AND a.platform='line' AND u.status='active')
 ORDER BY saved_at DESC,id LIMIT 1`, owner, account).Scan(&kind, &id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", nil
	}
	return kind, id, err
}
