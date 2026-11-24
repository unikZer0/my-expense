package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"myexpense/backend/internal/models"
	"time"
)

type LineRepository struct{ Pool *pgxpool.Pool }

func (r *LineRepository) Maintain(ctx context.Context) error {
	queries := []string{
		"DELETE FROM line_conversations WHERE account_id IN (SELECT account_id FROM line_conversations WHERE expires_at<clock_timestamp() LIMIT 100)",
		`UPDATE webhook_events SET status='failed',payload='{}',error_code='QUEUE_EXPIRED',locked_until=NULL WHERE id IN (SELECT id FROM webhook_events WHERE platform='line' AND ((status='processing' AND locked_until<clock_timestamp() AND attempts>=3) OR (status IN ('pending','processing') AND created_at<clock_timestamp()-interval '1 hour')) LIMIT 100)`,
		`UPDATE line_outbox SET status='failed',messages='[]',error_code='DELIVERY_EXPIRED',locked_until=NULL WHERE id IN (SELECT id FROM line_outbox WHERE (status='processing' AND locked_until<clock_timestamp() AND attempts>=5) OR (status IN ('pending','processing') AND created_at<clock_timestamp()-interval '23 hours') LIMIT 100)`,
		`DELETE FROM webhook_events WHERE id IN (SELECT id FROM webhook_events WHERE platform='line' AND status IN ('completed','failed') AND created_at<clock_timestamp()-interval '30 days' LIMIT 100)`,
		`DELETE FROM line_link_codes WHERE user_id IN (SELECT user_id FROM line_link_codes WHERE expires_at<clock_timestamp()-interval '1 day' LIMIT 100)`,
		`DELETE FROM line_draft_actions WHERE token_hash IN (SELECT token_hash FROM line_draft_actions WHERE expires_at<clock_timestamp()-interval '1 day' LIMIT 100)`,
		`DELETE FROM line_income_actions WHERE token_hash IN (SELECT token_hash FROM line_income_actions WHERE expires_at<clock_timestamp()-interval '1 day' LIMIT 100)`,
		`DELETE FROM line_sender_limits WHERE bucket_key IN (SELECT bucket_key FROM line_sender_limits WHERE started_at<clock_timestamp()-interval '1 day' LIMIT 100)`,
	}
	for _, query := range queries {
		if _, err := r.Pool.Exec(ctx, query); err != nil {
			return err
		}
	}
	return nil
}

const platformColumns = `a.id::text,a.user_id::text,a.platform,a.platform_user_id,a.created_at`

func scanPlatform(row pgx.Row) (models.PlatformAccount, error) {
	var a models.PlatformAccount
	err := row.Scan(&a.ID, &a.UserID, &a.Platform, &a.Subject, &a.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		err = models.ErrLineNotLinked
	}
	return a, err
}
func lineDBError(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		return models.ErrLineConflict
	}
	return err
}
func (r *LineRepository) Accounts(ctx context.Context, owner string) ([]models.PlatformAccount, error) {
	var active bool
	if err := r.Pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE id=$1 AND status='active')`, owner).Scan(&active); err != nil {
		return nil, err
	}
	if !active {
		return nil, models.ErrUnauthorized
	}
	rows, err := r.Pool.Query(ctx, `SELECT `+platformColumns+` FROM user_platform_accounts a WHERE user_id=$1 ORDER BY created_at,id`, owner)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []models.PlatformAccount{}
	for rows.Next() {
		a, err := scanPlatform(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, a)
	}
	return result, rows.Err()
}
func (r *LineRepository) IssueCode(ctx context.Context, owner, hash string) (time.Time, error) {
	tx, err := (&CategoryRepository{Pool: r.Pool}).begin(ctx, owner)
	if err != nil {
		return time.Time{}, err
	}
	defer tx.Rollback(ctx)
	var linked bool
	if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM user_platform_accounts WHERE user_id=$1 AND platform='line')`, owner).Scan(&linked); err != nil {
		return time.Time{}, err
	}
	if linked {
		return time.Time{}, models.ErrLineConflict
	}
	var expires time.Time
	err = tx.QueryRow(ctx, `INSERT INTO line_link_codes(user_id,code_hash) VALUES($1,$2) ON CONFLICT(user_id) DO UPDATE SET code_hash=excluded.code_hash,expires_at=clock_timestamp()+interval '5 minutes',used_at=NULL,account_id=NULL RETURNING expires_at`, owner, hash).Scan(&expires)
	if err != nil {
		return expires, err
	}
	return expires, tx.Commit(ctx)
}
func (r *LineRepository) CodeStatus(ctx context.Context, owner, hash string) (*models.PlatformAccount, error) {
	var account *string
	err := r.Pool.QueryRow(ctx, `SELECT account_id::text FROM line_link_codes WHERE user_id=$1 AND code_hash=$2 AND expires_at>clock_timestamp() AND EXISTS(SELECT 1 FROM users WHERE id=$1 AND status='active')`, owner, hash).Scan(&account)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, models.ErrLineCode
	}
	if err != nil {
		return nil, err
	}
	if account == nil {
		return nil, nil
	}
	a, err := scanPlatform(r.Pool.QueryRow(ctx, `SELECT `+platformColumns+` FROM user_platform_accounts a WHERE a.id=$2 AND a.user_id=$1`, owner, *account))
	return &a, err
}
func (r *LineRepository) Link(ctx context.Context, hash, subject string) (models.PlatformAccount, error) {
	var owner string
	if err := r.Pool.QueryRow(ctx, `SELECT user_id::text FROM line_link_codes WHERE code_hash=$1`, hash).Scan(&owner); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			err = models.ErrLineCode
		}
		return models.PlatformAccount{}, err
	}
	tx, err := (&CategoryRepository{Pool: r.Pool}).begin(ctx, owner)
	if err != nil {
		return models.PlatformAccount{}, err
	}
	defer tx.Rollback(ctx)
	var valid bool
	var used *time.Time
	var existing *string
	err = tx.QueryRow(ctx, `SELECT expires_at>clock_timestamp(),used_at,account_id::text FROM line_link_codes WHERE user_id=$1 AND code_hash=$2 FOR UPDATE`, owner, hash).Scan(&valid, &used, &existing)
	if errors.Is(err, pgx.ErrNoRows) {
		err = models.ErrLineCode
	}
	if err != nil {
		return models.PlatformAccount{}, err
	}
	if !valid {
		return models.PlatformAccount{}, models.ErrLineCode
	}
	if used != nil {
		if existing != nil {
			a, err := scanPlatform(tx.QueryRow(ctx, `SELECT `+platformColumns+` FROM user_platform_accounts a WHERE a.id=$1 AND a.platform_user_id=$2 AND a.user_id=$3`, *existing, subject, owner))
			if err == nil {
				return a, tx.Commit(ctx)
			}
		}
		return models.PlatformAccount{}, models.ErrLineCode
	}
	a, err := scanPlatform(tx.QueryRow(ctx, `INSERT INTO user_platform_accounts AS a(user_id,platform,platform_user_id) VALUES($1,'line',$2) RETURNING `+platformColumns, owner, subject))
	if err != nil {
		return a, lineDBError(err)
	}
	if _, err = tx.Exec(ctx, `UPDATE line_link_codes SET used_at=clock_timestamp(),account_id=$2 WHERE user_id=$1`, owner, a.ID); err != nil {
		return a, err
	}
	return a, tx.Commit(ctx)
}
func (r *LineRepository) Unlink(ctx context.Context, owner, id string) error {
	tx, err := (&CategoryRepository{Pool: r.Pool}).begin(ctx, owner)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var account string
	if _, err = tx.Exec(ctx, `INSERT INTO line_auto_link_blocks(user_id,subject) SELECT user_id,platform_user_id FROM user_platform_accounts WHERE user_id=$1 AND id=$2 AND platform='line' ON CONFLICT(user_id) DO UPDATE SET subject=excluded.subject,disconnected_at=clock_timestamp()`, owner, id); err != nil {
		return err
	}
	err = tx.QueryRow(ctx, `DELETE FROM user_platform_accounts WHERE user_id=$1 AND id=$2 AND platform='line' RETURNING id::text`, owner, id).Scan(&account)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.ErrLineNotLinked
	}
	if err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `DELETE FROM line_link_codes WHERE user_id=$1`, owner); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `UPDATE line_outbox SET status='failed',messages='[]',error_code='ACCOUNT_UNLINKED' WHERE account_id=$1 AND status IN ('pending','processing')`, account); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
func (r *LineRepository) Resolve(ctx context.Context, subject string) (models.PlatformAccount, error) {
	return scanPlatform(r.Pool.QueryRow(ctx, `SELECT `+platformColumns+` FROM user_platform_accounts a JOIN users u ON u.id=a.user_id WHERE a.platform='line' AND a.platform_user_id=$1 AND u.status='active'`, subject))
}
func (r *LineRepository) Enqueue(ctx context.Context, events []models.LineEvent) error {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	for _, event := range events {
		if err := autoLinkLine(ctx, tx, event); err != nil {
			return err
		}
		raw, err := json.Marshal(event)
		if err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `INSERT INTO webhook_events(platform,event_id,payload,account_id,owner_id) VALUES('line',$1,$2::jsonb,(SELECT a.id FROM user_platform_accounts a JOIN users u ON u.id=a.user_id WHERE a.platform='line' AND a.platform_user_id=$3 AND $4='user' AND u.status='active'),(SELECT a.user_id FROM user_platform_accounts a JOIN users u ON u.id=a.user_id WHERE a.platform='line' AND a.platform_user_id=$3 AND $4='user' AND u.status='active')) ON CONFLICT(platform,event_id) DO NOTHING`, event.ID, raw, event.Source.UserID, event.Source.Type); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
func (r *LineRepository) Claim(ctx context.Context, outbox bool) (models.LineJob, models.LineOutbox, error) {
	if outbox {
		var out models.LineOutbox
		err := r.Pool.QueryRow(ctx, `WITH candidate AS (SELECT id FROM line_outbox WHERE ((status='pending' AND available_at<=clock_timestamp()) OR (status='processing' AND locked_until<clock_timestamp())) AND attempts<5 AND created_at>clock_timestamp()-interval '23 hours' ORDER BY available_at,id FOR UPDATE SKIP LOCKED LIMIT 1) UPDATE line_outbox o SET status='processing',attempts=o.attempts+1,locked_until=clock_timestamp()+interval '30 seconds',lease_token=gen_random_uuid() FROM candidate c WHERE o.id=c.id RETURNING o.id::text,o.lease_token::text,o.subject,COALESCE(o.account_id::text,''),o.messages,o.attempts`).Scan(&out.ID, &out.Lease, &out.Subject, &out.AccountID, &out.Messages, &out.Attempts)
		return models.LineJob{}, out, err
	}
	var job models.LineJob
	var raw []byte
	err := r.Pool.QueryRow(ctx, `WITH candidate AS (SELECT id FROM webhook_events WHERE platform='line' AND ((status='pending' AND available_at<=clock_timestamp()) OR (status='processing' AND locked_until<clock_timestamp())) AND attempts<3 AND created_at>clock_timestamp()-interval '1 hour' ORDER BY available_at,id FOR UPDATE SKIP LOCKED LIMIT 1) UPDATE webhook_events e SET status='processing',attempts=e.attempts+1,locked_until=clock_timestamp()+interval '180 seconds',lease_token=gen_random_uuid() FROM candidate c WHERE e.id=c.id RETURNING e.id::text,e.lease_token::text,e.payload,e.attempts,COALESCE(e.account_id::text,''),COALESCE(e.owner_id::text,''),COALESCE(e.draft_id::text,'')`).Scan(&job.ID, &job.Lease, &raw, &job.Attempts, &job.AccountID, &job.OwnerID, &job.DraftID)
	if err == nil {
		err = json.Unmarshal(raw, &job.Event)
	}
	return job, models.LineOutbox{}, err
}
func (r *LineRepository) Bind(ctx context.Context, job models.LineJob, a models.PlatformAccount) error {
	tag, err := r.Pool.Exec(ctx, `UPDATE webhook_events SET account_id=$3,owner_id=$4 WHERE id=$1 AND lease_token=$2 AND status='processing' AND (account_id IS NULL OR account_id=$3::uuid)`, job.ID, job.Lease, a.ID, a.UserID)
	if err == nil && tag.RowsAffected() != 1 {
		err = models.ErrLineLease
	}
	return err
}
func (r *LineRepository) AttachDraft(ctx context.Context, job models.LineJob, id string) error {
	tag, err := r.Pool.Exec(ctx, `UPDATE webhook_events SET draft_id=$3 WHERE id=$1 AND lease_token=$2 AND status='processing'`, job.ID, job.Lease, id)
	if err == nil && tag.RowsAffected() != 1 {
		err = models.ErrLineLease
	}
	return err
}
func (r *LineRepository) Complete(ctx context.Context, job models.LineJob, delivery *models.LineDelivery) error {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	tag, err := tx.Exec(ctx, `UPDATE webhook_events SET status='completed',processed_at=clock_timestamp(),payload='{}',locked_until=NULL,error_code=NULL WHERE id=$1 AND lease_token=$2 AND status='processing' AND locked_until>clock_timestamp()`, job.ID, job.Lease)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return models.ErrLineLease
	}
	if delivery != nil {
		if delivery.AccountID != "" {
			var valid bool
			if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM user_platform_accounts a JOIN users u ON u.id=a.user_id WHERE a.id=$1 AND a.platform_user_id=$2 AND u.status='active')`, delivery.AccountID, delivery.Subject).Scan(&valid); err != nil {
				return err
			}
			if !valid {
				return models.ErrLineNotLinked
			}
		}
		for _, a := range delivery.Actions {
			if _, err = tx.Exec(ctx, `INSERT INTO line_draft_actions(token_hash,kind,draft_id,account_id,expires_at) VALUES($1,$2,$3,$4,$5)`, a.Hash, a.Kind, a.DraftID, a.AccountID, a.ExpiresAt); err != nil {
				return err
			}
		}
		if _, err = tx.Exec(ctx, `INSERT INTO line_outbox(event_id,subject,account_id,messages) VALUES($1,$2,NULLIF($3,'')::uuid,$4::jsonb) ON CONFLICT(event_id) DO NOTHING`, job.ID, delivery.Subject, delivery.AccountID, delivery.Messages); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
func (r *LineRepository) Retry(ctx context.Context, id, lease string, outbox bool, code string, retry bool) error {
	table := "webhook_events"
	payload := "payload='{}'"
	if outbox {
		table = "line_outbox"
		payload = "messages='[]'"
	}
	state := "failed"
	if retry {
		state = "pending"
		payload = "payload=payload"
		if outbox {
			payload = "messages=messages"
		}
	}
	_, err := r.Pool.Exec(ctx, fmt.Sprintf(`UPDATE %s SET status=$3,error_code=$4,locked_until=NULL,available_at=clock_timestamp()+make_interval(secs=>LEAST(300,POWER(2,attempts)::int)),%s WHERE id=$1 AND lease_token=$2 AND status='processing'`, table, payload), id, lease, state, code)
	return err
}
func (r *LineRepository) Delivered(ctx context.Context, out models.LineOutbox) error {
	_, err := r.Pool.Exec(ctx, `UPDATE line_outbox SET status='completed',messages='[]',locked_until=NULL WHERE id=$1 AND lease_token=$2 AND status='processing'`, out.ID, out.Lease)
	return err
}
func (r *LineRepository) Action(ctx context.Context, subject, hash string) (models.LineAction, models.PlatformAccount, error) {
	var action models.LineAction
	var account models.PlatformAccount
	err := r.Pool.QueryRow(ctx, `SELECT x.kind,x.draft_id::text,x.account_id::text,x.expires_at,`+platformColumns+` FROM line_draft_actions x JOIN user_platform_accounts a ON a.id=x.account_id JOIN users u ON u.id=a.user_id WHERE x.token_hash=$1 AND a.platform_user_id=$2 AND a.platform='line' AND u.status='active' AND x.expires_at>clock_timestamp()`, hash, subject).Scan(&action.Kind, &action.DraftID, &action.AccountID, &action.ExpiresAt, &account.ID, &account.UserID, &account.Platform, &account.Subject, &account.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		err = models.ErrLineAction
	}
	return action, account, err
}
func (r *LineRepository) Rate(ctx context.Context, subject, scope string, seconds int) (int, error) {
	var n int
	err := r.Pool.QueryRow(ctx, `INSERT INTO line_sender_limits(bucket_key) VALUES($1) ON CONFLICT(bucket_key) DO UPDATE SET attempts=CASE WHEN line_sender_limits.started_at<clock_timestamp()-make_interval(secs=>$2::int) THEN 1 ELSE line_sender_limits.attempts+1 END,started_at=CASE WHEN line_sender_limits.started_at<clock_timestamp()-make_interval(secs=>$2::int) THEN clock_timestamp() ELSE line_sender_limits.started_at END RETURNING attempts`, scope+":"+subject, seconds).Scan(&n)
	return n, err
}
