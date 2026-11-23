package models

import "time"

type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ValidationError struct{ Fields []FieldError }

func (e *ValidationError) Error() string { return "Validation failed" }

// ProfilePatch permits only fields owned by the user. Provider email is read-only.
type ProfilePatch struct {
	DisplayName *string `json:"display_name"`
	AvatarURL   *string `json:"avatar_url"`
}

// AccountDeletion is a persisted request, not a completed data erasure.
type AccountDeletion struct {
	UserID      string    `json:"user_id"`
	Status      string    `json:"status"`
	RequestedAt time.Time `json:"requested_at"`
}
