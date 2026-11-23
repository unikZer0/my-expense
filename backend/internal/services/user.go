package services

import (
	"context"
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"

	"myexpense/backend/internal/models"
)

type UserRepository interface {
	UpdateProfile(context.Context, string, models.ProfilePatch) (models.User, error)
	RequestDeletion(context.Context, string) (models.AccountDeletion, error)
}

type UserService struct{ Repo UserRepository }

func (s *UserService) UpdateProfile(ctx context.Context, userID string, patch models.ProfilePatch) (models.User, error) {
	if userID == "" {
		return models.User{}, models.ErrUnauthorized
	}
	fields := []models.FieldError{}
	if patch.DisplayName == nil && patch.AvatarURL == nil {
		fields = append(fields, models.FieldError{Field: "profile", Code: "EMPTY_PATCH", Message: "Provide a display name or avatar URL to update."})
	}
	if patch.DisplayName != nil {
		name := strings.TrimSpace(*patch.DisplayName)
		patch.DisplayName = &name
		if name == "" || utf8.RuneCountInString(name) > 80 || strings.ContainsFunc(name, unicode.IsControl) {
			fields = append(fields, models.FieldError{Field: "display_name", Code: "INVALID_DISPLAY_NAME", Message: "Display name must contain 1–80 characters without control characters."})
		}
	}
	if patch.AvatarURL != nil {
		avatar := strings.TrimSpace(*patch.AvatarURL)
		patch.AvatarURL = &avatar
		if avatar != "" {
			parsed, err := url.Parse(avatar)
			if err != nil || parsed.Scheme != "https" || parsed.Hostname() == "" || parsed.User != nil || parsed.Fragment != "" || len(avatar) > 2048 || strings.ContainsFunc(avatar, unicode.IsSpace) {
				fields = append(fields, models.FieldError{Field: "avatar_url", Code: "INVALID_AVATAR_URL", Message: "Avatar must be an HTTPS image URL of at most 2048 characters, without credentials or a fragment. Leave it blank to clear it."})
			}
		}
	}
	if len(fields) > 0 {
		return models.User{}, &models.ValidationError{Fields: fields}
	}
	return s.Repo.UpdateProfile(ctx, userID, patch)
}

func (s *UserService) RequestDeletion(ctx context.Context, userID, confirmation string) (models.AccountDeletion, error) {
	if userID == "" {
		return models.AccountDeletion{}, models.ErrUnauthorized
	}
	if confirmation != "DELETE" {
		return models.AccountDeletion{}, &models.ValidationError{Fields: []models.FieldError{{Field: "confirmation", Code: "CONFIRMATION_REQUIRED", Message: "Type DELETE to confirm the account deletion request."}}}
	}
	return s.Repo.RequestDeletion(ctx, userID)
}
