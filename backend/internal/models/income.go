package models

import (
	"errors"
	"time"
)

var ErrIncomeNotFound = errors.New("income not found")

type Income struct {
	ID          string    `json:"id"`
	Amount      string    `json:"amount"`
	Currency    string    `json:"currency"`
	Source      string    `json:"source"`
	Description string    `json:"description"`
	Date        time.Time `json:"income_date"`
	Notes       string    `json:"notes"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
type IncomePatch struct {
	Amount      *string `json:"amount"`
	Currency    *string `json:"currency"`
	Source      *string `json:"source"`
	Description *string `json:"description"`
	Date        *string `json:"income_date"`
	Notes       *string `json:"notes"`
}
type IncomeFilter struct {
	Start    string
	End      string
	Timezone string
	Currency string
	Page     int
	Limit    int
}
type IncomeSourceTotal struct {
	Source string `json:"source"`
	Total  string `json:"total"`
	Count  int64  `json:"count"`
}
type IncomeSummary struct {
	Received string              `json:"received"`
	Spent    string              `json:"spent"`
	Net      string              `json:"net"`
	Sources  []IncomeSourceTotal `json:"sources"`
}
type IncomeList struct {
	Items    []Income      `json:"items"`
	Total    int64         `json:"total"`
	Page     int           `json:"page"`
	Limit    int           `json:"limit"`
	Start    string        `json:"start_date"`
	End      string        `json:"end_date"`
	Currency string        `json:"currency"`
	Timezone string        `json:"timezone"`
	Summary  IncomeSummary `json:"summary"`
}
type LineIncomeBatch struct {
	EventID   string
	Incomes   []Income
	ExpiresAt time.Time
	Undone    bool
}
