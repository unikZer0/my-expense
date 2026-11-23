package repositories

import (
	"context"
	"errors"
	"regexp"
	"time"

	"github.com/jackc/pgx/v5"
	"myexpense/backend/internal/models"
)

var messagingSubject = regexp.MustCompile(`^U[0-9a-f]{32}$`)

// Only a signed, fresh private event can connect a previously verified OAuth
// identity. LINE Login and Messaging channels must belong to the same provider.
func autoLinkLine(ctx context.Context, tx pgx.Tx, event models.LineEvent) error {
	if event.Source.Type != "user" || !messagingSubject.MatchString(event.Source.UserID) || (event.Type != "follow" && event.Type != "message") {
		return nil
	}
	occurred := time.UnixMilli(event.Timestamp)
	if event.Timestamp <= 0 || time.Since(occurred) > time.Hour || occurred.After(time.Now().Add(5*time.Minute)) {
		return nil
	}
	var owner string
	err := tx.QueryRow(ctx, `SELECT u.id::text FROM users u JOIN user_oauth_accounts o ON o.user_id=u.id WHERE o.provider='line' AND o.provider_subject=$1 AND u.status='active' FOR UPDATE OF u`, event.Source.UserID).Scan(&owner)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	// A manual disconnect persists across incoming messages. A new friend/unblock
	// event explicitly reconnects; replaying an older follow cannot undo it.
	if event.Type == "follow" {
		if _, err = tx.Exec(ctx, `DELETE FROM line_auto_link_blocks WHERE user_id=$1 AND subject=$2 AND disconnected_at<$3`, owner, event.Source.UserID, occurred); err != nil {
			return err
		}
	}
	_, err = tx.Exec(ctx, `INSERT INTO user_platform_accounts(user_id,platform,platform_user_id)
 SELECT $1,'line',$2 WHERE NOT EXISTS(SELECT 1 FROM line_auto_link_blocks WHERE user_id=$1)
 ON CONFLICT DO NOTHING`, owner, event.Source.UserID)
	return err
}
