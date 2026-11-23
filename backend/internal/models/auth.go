package models

import (
	"errors"
	"time"
)

var (
	ErrUnauthorized        = errors.New("authentication required or expired")
	ErrConflict            = errors.New("identity already linked to an account")
	ErrLastProvider        = errors.New("at least one sign-in method must remain linked")
	ErrProviderUnavailable = errors.New("sign-in provider is not configured")
)

type User struct {
	ID          string    `json:"id"`
	DisplayName string    `json:"display_name"`
	Email       string    `json:"email"`
	AvatarURL   string    `json:"avatar_url"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Identity contains claims obtained only after provider token verification.
type Identity struct {
	Provider      string
	Subject       string
	Email         string
	EmailVerified *bool
	Name          string
	Picture       string
}

type OAuthAccount struct {
	Provider  string    `json:"provider"`
	Email     string    `json:"provider_email"`
	CreatedAt time.Time `json:"created_at"`
}

type Session struct {
	ID        string
	UserID    string
	FamilyID  string
	ExpiresAt time.Time
}

type AccessSession struct {
	SessionID string `json:"session_id"`
	UserID    string `json:"user_id"`
}
