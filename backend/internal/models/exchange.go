package models

import (
	"errors"
	"time"
)

var ErrExchangeUnavailable = errors.New("historical exchange rates unavailable")

type ConversionEntry struct {
	ID, Amount, Currency, CategoryID, CategoryName string
	CategoryAvailable                              bool
	Date                                           time.Time
}
type ExchangeRate struct {
	Date   string `json:"date"`
	From   string `json:"from"`
	To     string `json:"to"`
	Rate   string `json:"rate"`
	Source string `json:"source"`
}
type ReportConversion struct {
	Enabled bool              `json:"enabled"`
	Rates   []ExchangeRate    `json:"rates"`
	Amounts map[string]string `json:"amounts"`
}
