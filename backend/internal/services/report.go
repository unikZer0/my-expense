package services

import (
	"context"
	"myexpense/backend/internal/models"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type ReportRepository interface {
	Query(context.Context, string, models.ReportFilter) (models.Report, error)
}
type ReportService struct {
	Repo     ReportRepository
	Settings *SettingsService
	Rates    ExchangeRateProvider
}

func (s *ReportService) Get(ctx context.Context, owner, period string, q map[string]string) (models.Report, error) {
	if owner == "" {
		return models.Report{}, models.ErrUnauthorized
	}
	if !slices.Contains([]string{"daily", "weekly", "monthly", "summary"}, period) {
		return models.Report{}, expenseValidation("period", "INVALID_REPORT", "Choose a daily, weekly, monthly, or summary report.")
	}
	for key := range q {
		if !slices.Contains([]string{"start_date", "end_date", "currency", "category_id", "search", "convert"}, key) {
			return models.Report{}, expenseValidation(key, "UNKNOWN_FILTER", "Use only supported report filters.")
		}
	}
	settings, err := s.Settings.Get(ctx, owner)
	if err != nil {
		return models.Report{}, err
	}
	loc, err := time.LoadLocation(settings.Timezone)
	if err != nil {
		return models.Report{}, err
	}
	now := time.Now().In(loc)
	first := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc)
	f := models.ReportFilter{Period: period, Timezone: settings.Timezone, Currency: settings.Currency, StartDate: first.Format("2006-01-02"), EndDate: now.Format("2006-01-02")}
	if q["start_date"] != "" {
		f.StartDate = q["start_date"]
	}
	if q["end_date"] != "" {
		f.EndDate = q["end_date"]
	}
	start, err := time.Parse("2006-01-02", f.StartDate)
	if err != nil || start.Year() < 1 {
		return models.Report{}, expenseValidation("start_date", "INVALID_DATE", "Use a valid YYYY-MM-DD filter date.")
	}
	end, err := time.Parse("2006-01-02", f.EndDate)
	if err != nil || end.Year() < 1 {
		return models.Report{}, expenseValidation("end_date", "INVALID_DATE", "Use a valid YYYY-MM-DD filter date.")
	}
	exclusiveEnd := end.AddDate(0, 0, 1)
	if !start.Before(exclusiveEnd) {
		return models.Report{}, expenseValidation("end_date", "INVALID_RANGE", "End date must follow start date.")
	}
	limit := 3660
	if period == "daily" {
		limit = 366
	}
	if exclusiveEnd.After(start.AddDate(0, 0, limit)) {
		message := "Reports support at most 3660 days."
		if period == "daily" {
			message = "Daily reports support at most 366 days."
		}
		return models.Report{}, expenseValidation("end_date", "RANGE_TOO_LARGE", message)
	}
	if q["currency"] != "" {
		f.Currency = strings.ToUpper(strings.TrimSpace(q["currency"]))
	}
	if !slices.Contains([]string{"THB", "LAK", "USD", "EUR", "JPY", "SGD"}, f.Currency) {
		return models.Report{}, expenseValidation("currency", "UNSUPPORTED_CURRENCY", "Choose a supported currency: THB, LAK, USD, EUR, JPY, or SGD.")
	}
	if value := q["category_id"]; value != "" {
		value = strings.ToLower(value)
		if !categoryUUID.MatchString(value) {
			return models.Report{}, expenseValidation("category_id", "INVALID_CATEGORY", "Choose an available category.")
		}
		f.CategoryID = &value
	}
	f.Search = strings.TrimSpace(q["search"])
	if utf8.RuneCountInString(f.Search) > 200 || strings.ContainsFunc(f.Search, unicode.IsControl) {
		return models.Report{}, expenseValidation("search", "INVALID_SEARCH", "Use a search of at most 200 characters without control characters.")
	}
	if q["convert"] != "" && q["convert"] != "true" && q["convert"] != "false" {
		return models.Report{}, expenseValidation("convert", "INVALID_CONVERSION", "Choose true or false for currency conversion.")
	}
	if q["convert"] == "true" {
		return s.convertedReport(ctx, owner, f)
	}
	return s.Repo.Query(ctx, owner, f)
}
