package models

import (
	"errors"
	"time"
)

var ErrExpenseNotFound = errors.New("expense not found")
var ErrExpenseCategory = errors.New("expense category not available")

// Expense preserves decimal amounts and the original transaction currency.
type Expense struct {
	ID          string    `json:"id"`
	UserID      string    `json:"-"`
	Amount      string    `json:"amount"`
	Currency    string    `json:"currency"`
	Description string    `json:"description"`
	CategoryID  string    `json:"category_id"`
	ExpenseDate time.Time `json:"expense_date"`
	Notes       string    `json:"notes"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type ExpensePatch struct {
	Amount      *string `json:"amount"`
	Currency    *string `json:"currency"`
	Description *string `json:"description"`
	CategoryID  *string `json:"category_id"`
	ExpenseDate *string `json:"expense_date"`
	Notes       *string `json:"notes"`
}

type ExpenseBulkDeleteRequest struct {
	IDs []string `json:"ids"`
}

type ExpenseBulkDeleteResult struct {
	Deleted int64 `json:"deleted"`
}
type ExpenseFilter struct {
	Page       int
	Limit      int
	Start      *time.Time
	End        *time.Time
	CategoryID string
	Currency   string
	MinAmount  *string
	MaxAmount  *string
	Search     string
	SortBy     string
	SortOrder  string
}
type ExpenseList struct {
	Items []Expense `json:"items"`
	Total int64     `json:"total"`
	Page  int       `json:"page"`
	Limit int       `json:"limit"`
}
