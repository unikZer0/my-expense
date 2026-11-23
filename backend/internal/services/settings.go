package services

import (
	"context"
	"myexpense/backend/internal/models"
	"slices"
	"strings"
	"time"
	_ "time/tzdata"
)

type SettingsRepository interface {
	Get(context.Context, string) (models.UserSettings, error)
	Update(context.Context, string, models.SettingsPatch) (models.UserSettings, error)
}
type SettingsService struct{ Repo SettingsRepository }

func (s *SettingsService) Get(ctx context.Context, userID string) (models.UserSettings, error) {
	if userID == "" {
		return models.UserSettings{}, models.ErrUnauthorized
	}
	return s.Repo.Get(ctx, userID)
}
func (s *SettingsService) Update(ctx context.Context, userID string, patch models.SettingsPatch) (models.UserSettings, error) {
	if userID == "" {
		return models.UserSettings{}, models.ErrUnauthorized
	}
	fields := []models.FieldError{}
	if patch.Currency == nil && patch.Timezone == nil && patch.Language == nil && patch.DateFormat == nil {
		fields = append(fields, models.FieldError{Field: "settings", Code: "EMPTY_PATCH", Message: "Provide at least one setting to update."})
	}
	if patch.Currency != nil {
		value := strings.ToUpper(strings.TrimSpace(*patch.Currency))
		patch.Currency = &value
		if !slices.Contains([]string{"THB", "LAK", "USD", "EUR", "JPY", "SGD"}, value) {
			fields = append(fields, models.FieldError{Field: "currency", Code: "UNSUPPORTED_CURRENCY", Message: "Choose a supported currency: THB, LAK, USD, EUR, JPY, or SGD."})
		}
	}
	if patch.Timezone != nil {
		value := strings.TrimSpace(*patch.Timezone)
		patch.Timezone = &value
		_, err := time.LoadLocation(value)
		if value == "" || value == "Local" || err != nil {
			fields = append(fields, models.FieldError{Field: "timezone", Code: "INVALID_TIMEZONE", Message: "Use a valid IANA timezone, such as Asia/Bangkok, or UTC."})
		}
	}
	if patch.Language != nil {
		value := strings.ToLower(strings.TrimSpace(*patch.Language))
		patch.Language = &value
		if value != "en" && value != "th" && value != "lo" {
			fields = append(fields, models.FieldError{Field: "language", Code: "UNSUPPORTED_LANGUAGE", Message: "Choose English (en), Thai (th), or Lao (lo)."})
		}
	}
	if patch.DateFormat != nil {
		value := strings.TrimSpace(*patch.DateFormat)
		patch.DateFormat = &value
		if !slices.Contains([]string{"DD/MM/YYYY", "MM/DD/YYYY", "YYYY-MM-DD"}, value) {
			fields = append(fields, models.FieldError{Field: "date_format", Code: "INVALID_DATE_FORMAT", Message: "Choose DD/MM/YYYY, MM/DD/YYYY, or YYYY-MM-DD."})
		}
	}
	if len(fields) > 0 {
		return models.UserSettings{}, &models.ValidationError{Fields: fields}
	}
	return s.Repo.Update(ctx, userID, patch)
}
