package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"myexpense/backend/internal/models"
	"time"
)

func (r *LineRepository) Conversation(ctx context.Context, owner, account string) (models.LineConversation, error) {
	var state models.LineConversation
	var raw []byte
	err := r.Pool.QueryRow(ctx, `SELECT c.history,c.last_command FROM line_conversations c JOIN user_platform_accounts a ON a.id=c.account_id AND a.user_id=c.user_id JOIN users u ON u.id=c.user_id WHERE c.user_id=$1 AND c.account_id=$2 AND c.expires_at>clock_timestamp() AND u.status='active'`, owner, account).Scan(&raw, &state.LastCommand)
	if errors.Is(err, pgx.ErrNoRows) {
		return state, nil
	}
	if err != nil {
		return state, err
	}
	err = json.Unmarshal(raw, &state.History)
	return state, err
}
func (r *LineRepository) LineIntent(ctx context.Context, owner, account, event string) (*models.LineIntent, error) {
	var raw []byte
	err := r.Pool.QueryRow(ctx, `SELECT i.decision FROM line_intents i JOIN user_platform_accounts a ON a.id=i.account_id AND a.user_id=i.user_id JOIN users u ON u.id=i.user_id WHERE i.user_id=$1 AND i.account_id=$2 AND i.event_id=$3 AND u.status='active'`, owner, account, event).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var result models.LineIntent
	err = json.Unmarshal(raw, &result)
	return &result, err
}
func (r *LineRepository) SaveLineIntent(ctx context.Context, job models.LineJob, account models.PlatformAccount, intent models.LineIntent) (models.LineIntent, error) {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return intent, err
	}
	defer tx.Rollback(ctx)
	var valid bool
	if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM user_platform_accounts a JOIN users u ON u.id=a.user_id WHERE a.id=$1 AND a.user_id=$2 AND a.platform='line' AND u.status='active')`, account.ID, account.UserID).Scan(&valid); err != nil {
		return intent, err
	}
	if !valid {
		return intent, models.ErrLineNotLinked
	}
	var id string
	err = tx.QueryRow(ctx, `SELECT id::text FROM webhook_events WHERE id=$1 AND lease_token=$2 AND status='processing' AND account_id=$3 AND owner_id=$4 FOR UPDATE`, job.ID, job.Lease, account.ID, account.UserID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return intent, models.ErrLineLease
	}
	if err != nil {
		return intent, err
	}
	raw, err := json.Marshal(intent)
	if err != nil {
		return intent, err
	}
	_, err = tx.Exec(ctx, `INSERT INTO line_intents(event_id,account_id,user_id,decision) VALUES($1,$2,$3,$4) ON CONFLICT(event_id) DO NOTHING`, job.ID, account.ID, account.UserID, raw)
	if err != nil {
		return intent, err
	}
	err = tx.QueryRow(ctx, `SELECT decision FROM line_intents WHERE event_id=$1 AND user_id=$2 AND account_id=$3`, job.ID, account.UserID, account.ID).Scan(&raw)
	if err != nil {
		return intent, err
	}
	if err = json.Unmarshal(raw, &intent); err != nil {
		return intent, err
	}
	return intent, tx.Commit(ctx)
}
func (r *LineRepository) RememberLine(ctx context.Context, owner, account string, timestamp int64, input, reply, command string) error {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var id string
	err = tx.QueryRow(ctx, `SELECT a.id::text FROM user_platform_accounts a JOIN users u ON u.id=a.user_id WHERE a.id=$1 AND a.user_id=$2 AND a.platform='line' AND u.status='active' FOR UPDATE OF a`, account, owner).Scan(&id)
	if err != nil {
		return err
	}
	var raw []byte
	var previous string
	var last int64
	var expires time.Time
	err = tx.QueryRow(ctx, `SELECT history,last_command,last_timestamp,expires_at FROM line_conversations WHERE user_id=$1 AND account_id=$2 FOR UPDATE`, owner, account).Scan(&raw, &previous, &last, &expires)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if last >= timestamp {
		return tx.Commit(ctx)
	}
	history := []models.LineConversationMessage{}
	if time.Now().Before(expires) {
		if err = json.Unmarshal(raw, &history); err != nil {
			return err
		}
	} else {
		previous = ""
	}
	if command == "" {
		command = previous
	}
	history = append(history, models.LineConversationMessage{Role: "user", Content: input}, models.LineConversationMessage{Role: "assistant", Content: reply})
	if len(history) > 6 {
		history = history[len(history)-6:]
	}
	raw, err = json.Marshal(history)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO line_conversations(account_id,user_id,history,last_command,last_timestamp,expires_at) VALUES($1,$2,$3,$4,$5,clock_timestamp()+interval '30 minutes') ON CONFLICT(account_id) DO UPDATE SET history=excluded.history,last_command=excluded.last_command,last_timestamp=excluded.last_timestamp,expires_at=excluded.expires_at`, account, owner, raw, command, timestamp)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}
