package repositories

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"myexpense/backend/internal/models"
)

type UserRepository struct{ Pool *pgxpool.Pool }

func (r *UserRepository) UpdateProfile(ctx context.Context, userID string, patch models.ProfilePatch) (models.User, error) {
	return scanUser(r.Pool.QueryRow(ctx, `UPDATE users SET
 display_name = COALESCE($2, display_name),
 avatar_url = CASE WHEN $3::text IS NULL THEN avatar_url ELSE NULLIF($3, '') END,
 updated_at = now()
 WHERE id = $1 AND status = 'active'
 RETURNING `+userColumns, userID, patch.DisplayName, patch.AvatarURL))
}

// RequestDeletion marks the account pending and revokes every session atomically.
// Financial records and identities remain intact for the later erasure workflow.
func (r *UserRepository) RequestDeletion(ctx context.Context, userID string) (models.AccountDeletion, error) {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return models.AccountDeletion{}, err
	}
	defer tx.Rollback(ctx)
	var status string
	if err = tx.QueryRow(ctx, "SELECT status FROM users WHERE id=$1 FOR UPDATE", userID).Scan(&status); err != nil {
		return models.AccountDeletion{}, authError(err)
	}
	if status != "active" && status != "pending_deletion" {
		return models.AccountDeletion{}, models.ErrUnauthorized
	}
	var request models.AccountDeletion
	err = tx.QueryRow(ctx, `UPDATE users SET status='pending_deletion',
 deletion_requested_at=COALESCE(deletion_requested_at,now()),
 updated_at=CASE WHEN status='active' THEN now() ELSE updated_at END
 WHERE id=$1 RETURNING id::text,status,deletion_requested_at`, userID).Scan(&request.UserID, &request.Status, &request.RequestedAt)
	if err != nil {
		return models.AccountDeletion{}, err
	}
	if _, err = tx.Exec(ctx, "UPDATE refresh_token_sessions SET revoked_at=COALESCE(revoked_at,now()) WHERE user_id=$1", userID); err != nil {
		return models.AccountDeletion{}, err
	}
	return request, tx.Commit(ctx)
}
