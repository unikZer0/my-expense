package repositories

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"myexpense/backend/internal/models"
)

type AuthRepository struct{ Pool *pgxpool.Pool }

func authError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return models.ErrUnauthorized
	}
	var pgerr *pgconn.PgError
	if errors.As(err, &pgerr) && pgerr.Code == "23505" {
		return models.ErrConflict
	}
	return err
}
func scanUser(row pgx.Row) (models.User, error) {
	var user models.User
	err := row.Scan(&user.ID, &user.DisplayName, &user.Email, &user.AvatarURL, &user.Status, &user.CreatedAt, &user.UpdatedAt)
	return user, authError(err)
}

const userColumns = "id::text, display_name, COALESCE(email,''), COALESCE(avatar_url,''), status, created_at, updated_at"

func (r *AuthRepository) User(ctx context.Context, id string) (models.User, error) {
	return scanUser(r.Pool.QueryRow(ctx, "SELECT "+userColumns+" FROM users WHERE id=$1 AND status='active'", id))
}

func (r *AuthRepository) ResolveIdentity(ctx context.Context, identity models.Identity, linkUserID string) (models.User, error) {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return models.User{}, err
	}
	defer tx.Rollback(ctx)
	// Serialize attempts for one provider subject; email is never an identity key.
	if _, err = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,0))", identity.Provider+":"+identity.Subject); err != nil {
		return models.User{}, err
	}
	if linkUserID != "" {
		var active string
		if err = tx.QueryRow(ctx, "SELECT id::text FROM users WHERE id=$1 AND status='active' FOR UPDATE", linkUserID).Scan(&active); err != nil {
			return models.User{}, authError(err)
		}
	}
	var userID string
	err = tx.QueryRow(ctx, "SELECT user_id::text FROM user_oauth_accounts WHERE provider=$1 AND provider_subject=$2", identity.Provider, identity.Subject).Scan(&userID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return models.User{}, err
	}
	if userID != "" && linkUserID != "" && userID != linkUserID {
		return models.User{}, models.ErrConflict
	}
	if userID == "" {
		userID = linkUserID
		if userID == "" {
			name := identity.Name
			if name == "" {
				name = "MyExpense user"
			}
			if err = tx.QueryRow(ctx, "INSERT INTO users(display_name,email,avatar_url) VALUES($1,NULLIF($2,''),NULLIF($3,'')) RETURNING id::text", name, identity.Email, identity.Picture).Scan(&userID); err != nil {
				return models.User{}, err
			}
			if _, err = tx.Exec(ctx, "INSERT INTO user_settings(user_id) VALUES($1)", userID); err != nil {
				return models.User{}, err
			}
			// Defaults are shared, immutable categories (user_id IS NULL), seeded by migration 1.
		}
		_, err = tx.Exec(ctx, "INSERT INTO user_oauth_accounts(user_id,provider,provider_subject,provider_email,email_verified,display_name,avatar_url) VALUES($1,$2,$3,NULLIF($4,''),$5,$6,NULLIF($7,''))", userID, identity.Provider, identity.Subject, identity.Email, identity.EmailVerified, identity.Name, identity.Picture)
		if err != nil {
			return models.User{}, authError(err)
		}
	} else {
		_, err = tx.Exec(ctx, "UPDATE user_oauth_accounts SET provider_email=NULLIF($3,''),email_verified=$4,display_name=$5,avatar_url=NULLIF($6,''),updated_at=now() WHERE provider=$1 AND provider_subject=$2", identity.Provider, identity.Subject, identity.Email, identity.EmailVerified, identity.Name, identity.Picture)
		if err != nil {
			return models.User{}, err
		}
	}
	user, err := scanUser(tx.QueryRow(ctx, "SELECT "+userColumns+" FROM users WHERE id=$1 AND status='active'", userID))
	if err != nil {
		return models.User{}, err
	}
	return user, tx.Commit(ctx)
}

func scanSession(row pgx.Row) (models.Session, error) {
	var session models.Session
	err := row.Scan(&session.ID, &session.UserID, &session.FamilyID, &session.ExpiresAt)
	return session, authError(err)
}
func (r *AuthRepository) CreateSession(ctx context.Context, userID, hash string, expiry time.Time) (models.Session, error) {
	return scanSession(r.Pool.QueryRow(ctx, "INSERT INTO refresh_token_sessions(user_id,token_hash,expires_at) SELECT id,$2,$3 FROM users WHERE id=$1 AND status='active' RETURNING id::text,user_id::text,family_id::text,expires_at", userID, hash, expiry))
}
func (r *AuthRepository) ActiveSession(ctx context.Context, id string) (models.Session, error) {
	return scanSession(r.Pool.QueryRow(ctx, "SELECT s.id::text,s.user_id::text,s.family_id::text,s.expires_at FROM refresh_token_sessions s JOIN users u ON u.id=s.user_id WHERE s.id=$1 AND s.revoked_at IS NULL AND s.expires_at>now() AND u.status='active'", id))
}
func (r *AuthRepository) RotateSession(ctx context.Context, oldHash, nextHash string, expiry time.Time) (models.Session, error) {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return models.Session{}, err
	}
	defer tx.Rollback(ctx)
	var familyID string
	if err = tx.QueryRow(ctx, "SELECT family_id::text FROM refresh_token_sessions WHERE token_hash=$1", oldHash).Scan(&familyID); err != nil {
		return models.Session{}, authError(err)
	}
	if _, err = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,1))", familyID); err != nil {
		return models.Session{}, err
	}
	var previous models.Session
	var revoked *time.Time
	err = tx.QueryRow(ctx, "SELECT id::text,user_id::text,family_id::text,expires_at,revoked_at FROM refresh_token_sessions WHERE token_hash=$1 FOR UPDATE", oldHash).Scan(&previous.ID, &previous.UserID, &previous.FamilyID, &previous.ExpiresAt, &revoked)
	if err != nil {
		return models.Session{}, authError(err)
	}
	if revoked != nil || !previous.ExpiresAt.After(time.Now()) {
		if _, err = tx.Exec(ctx, "UPDATE refresh_token_sessions SET revoked_at=COALESCE(revoked_at,now()) WHERE family_id=$1", previous.FamilyID); err != nil {
			return models.Session{}, err
		}
		if err = tx.Commit(ctx); err != nil {
			return models.Session{}, err
		}
		return models.Session{}, models.ErrUnauthorized
	}
	if _, err = tx.Exec(ctx, "UPDATE refresh_token_sessions SET revoked_at=now() WHERE id=$1", previous.ID); err != nil {
		return models.Session{}, err
	}
	session, err := scanSession(tx.QueryRow(ctx, "INSERT INTO refresh_token_sessions(user_id,token_hash,expires_at,family_id) SELECT id,$2,$3,$4 FROM users WHERE id=$1 AND status='active' RETURNING id::text,user_id::text,family_id::text,expires_at", previous.UserID, nextHash, expiry, previous.FamilyID))
	if err != nil {
		return models.Session{}, err
	}
	return session, tx.Commit(ctx)
}
func (r *AuthRepository) RevokeSession(ctx context.Context, hash string) error {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var familyID string
	err = tx.QueryRow(ctx, "SELECT family_id::text FROM refresh_token_sessions WHERE token_hash=$1", hash).Scan(&familyID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,1))", familyID); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, "UPDATE refresh_token_sessions SET revoked_at=COALESCE(revoked_at,now()) WHERE family_id=$1", familyID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
func (r *AuthRepository) Accounts(ctx context.Context, userID string) ([]models.OAuthAccount, error) {
	rows, err := r.Pool.Query(ctx, "SELECT provider,COALESCE(provider_email,''),created_at FROM user_oauth_accounts WHERE user_id=$1 ORDER BY created_at,provider", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	accounts := []models.OAuthAccount{}
	for rows.Next() {
		var account models.OAuthAccount
		if err := rows.Scan(&account.Provider, &account.Email, &account.CreatedAt); err != nil {
			return nil, err
		}
		accounts = append(accounts, account)
	}
	return accounts, rows.Err()
}
func (r *AuthRepository) Unlink(ctx context.Context, userID, provider string) error {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var active string
	if err = tx.QueryRow(ctx, "SELECT id::text FROM users WHERE id=$1 AND status='active' FOR UPDATE", userID).Scan(&active); err != nil {
		return authError(err)
	}
	var count int
	if err = tx.QueryRow(ctx, "SELECT count(*) FROM user_oauth_accounts WHERE user_id=$1", userID).Scan(&count); err != nil {
		return err
	}
	if count <= 1 {
		return models.ErrLastProvider
	}
	if _, err = tx.Exec(ctx, "DELETE FROM user_oauth_accounts WHERE user_id=$1 AND provider=$2", userID, provider); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
