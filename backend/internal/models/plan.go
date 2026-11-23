package models

import "errors"

var ErrPlanNotFound = errors.New("plan not found")
var ErrPlanConflict = errors.New("plan conflicts with an existing budget or plan limit")

type Plan struct {
	ID         string `json:"id"`
	Kind       string `json:"kind"`
	Name       string `json:"name"`
	Amount     string `json:"amount"`
	Currency   string `json:"currency"`
	CategoryID string `json:"category_id"`
	Date       string `json:"date"`
	Frequency  string `json:"frequency"`
	Enabled    bool   `json:"enabled"`
	Timezone   string `json:"timezone"`
	AnchorDay  int    `json:"-"`
	Spent      string `json:"spent"`
	Remaining  string `json:"remaining"`
	Percentage string `json:"percentage"`
}
type PlanPatch struct {
	Name       *string `json:"name"`
	Amount     *string `json:"amount"`
	Currency   *string `json:"currency"`
	CategoryID *string `json:"category_id"`
	Date       *string `json:"date"`
	Frequency  *string `json:"frequency"`
	Enabled    *bool   `json:"enabled"`
}
