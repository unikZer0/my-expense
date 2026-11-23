package repositories

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"myexpense/backend/internal/models"
)

type SettingsRepository struct{ Pool *pgxpool.Pool }

func scanSettings(row pgx.Row) (models.UserSettings, error) {
	var settings models.UserSettings
	err := row.Scan(&settings.Currency, &settings.Timezone, &settings.Language, &settings.DateFormat)
	return settings, authError(err)
}

const settingsColumns = "s.currency,s.timezone,s.language,s.date_format"

func (r *SettingsRepository) Get(ctx context.Context, userID string) (models.UserSettings, error) {
	query := "SELECT " + settingsColumns + " FROM user_settings s JOIN users u ON u.id=s.user_id WHERE s.user_id=$1 AND u.status='active'"
	settings, err := scanSettings(r.Pool.QueryRow(ctx, query, userID))
	if !errors.Is(err, models.ErrUnauthorized) {
		return settings, err
	}
	// Repair a missing settings row for an existing active account using schema defaults.
	_, err = r.Pool.Exec(ctx, "INSERT INTO user_settings(user_id) SELECT id FROM users WHERE id=$1 AND status='active' ON CONFLICT(user_id) DO NOTHING", userID)
	if err != nil {
		return models.UserSettings{}, err
	}
	return scanSettings(r.Pool.QueryRow(ctx, query, userID))
}
func (r *SettingsRepository) Update(ctx context.Context, userID string, patch models.SettingsPatch) (models.UserSettings, error) {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return models.UserSettings{}, err
	}
	defer tx.Rollback(ctx)
	var owner string
	if err = tx.QueryRow(ctx, "SELECT id::text FROM users WHERE id=$1 AND status='active' FOR UPDATE", userID).Scan(&owner); err != nil {
		return models.UserSettings{}, authError(err)
	}
	if _, err = tx.Exec(ctx, "INSERT INTO user_settings(user_id) VALUES($1) ON CONFLICT(user_id) DO NOTHING", owner); err != nil {
		return models.UserSettings{}, err
	}
	settings, err := scanSettings(tx.QueryRow(ctx, `UPDATE user_settings AS s SET currency=COALESCE($2,s.currency),timezone=COALESCE($3,s.timezone),language=COALESCE($4,s.language),date_format=COALESCE($5,s.date_format) WHERE user_id=$1 RETURNING `+settingsColumns, owner, patch.Currency, patch.Timezone, patch.Language, patch.DateFormat))
	if err != nil {
		return models.UserSettings{}, err
	}
	return settings, tx.Commit(ctx)
}
