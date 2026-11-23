package models

import (
	"errors"
	"time"
)

var (
	ErrAIDraftNotFound  = errors.New("AI draft not found")
	ErrAIDraftExpired   = errors.New("AI draft expired")
	ErrAIDraftConfirmed = errors.New("AI draft already confirmed")
)

type ParsedExpense struct {
	Description       *string  `json:"description"`
	Amount            *string  `json:"amount"`
	Currency          *string  `json:"currency"`
	SuggestedCategory *string  `json:"suggested_category"`
	CategoryID        *string  `json:"category_id"`
	ExpenseDate       *string  `json:"expense_date"`
	Notes             string   `json:"notes"`
	UnresolvedFields  []string `json:"unresolved_fields"`
}
type AIDraft struct {
	ID                   string          `json:"draft_id"`
	Expenses             []ParsedExpense `json:"expenses"`
	Timezone             string          `json:"timezone"`
	ExpiresAt            time.Time       `json:"expires_at"`
	RequiresConfirmation bool            `json:"requires_confirmation"`
	CancelledAt          *time.Time      `json:"-"`
	ConfirmedAt          *time.Time      `json:"-"`
}
type AIConfirmRequest struct {
	DraftID  string         `json:"draft_id"`
	Expenses []ExpensePatch `json:"expenses"`
}
