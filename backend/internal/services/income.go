package services

import (
	"context"
	"myexpense/backend/internal/models"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type IncomeRepository interface {
	Get(context.Context, string, string) (models.Income, error)
	Save(context.Context, string, string, models.IncomePatch) (models.Income, error)
	Delete(context.Context, string, string) error
	List(context.Context, string, models.IncomeFilter) (models.IncomeList, error)
	SavedForLine(context.Context, string, string, string) (models.LineIncomeBatch, error)
	SaveForLine(context.Context, string, string, models.LineJob, []models.IncomePatch) (models.LineIncomeBatch, error)
	UndoForLine(context.Context, string, string, string) error
	AddLineAction(context.Context, string, string, string, string) error
}
type IncomeService struct {
	Repo       IncomeRepository
	Expenses   *ExpenseService
	Settings   *SettingsService
	Provider   Provider
	JSONOutput bool
}

func (s *IncomeService) validate(ctx context.Context, owner string, p models.IncomePatch) (models.IncomePatch, error) {
	if p.Source == nil {
		return p, expenseValidation("source", "REQUIRED_SOURCE", "Provide an income source.")
	}
	source := strings.TrimSpace(*p.Source)
	p.Source = &source
	if utf8.RuneCountInString(source) < 1 || utf8.RuneCountInString(source) > 100 || strings.ContainsFunc(source, unicode.IsControl) {
		return p, expenseValidation("source", "INVALID_SOURCE", "Enter an income source of 1–100 characters without control characters.")
	}
	if p.Amount == nil || p.Currency == nil || p.Date == nil {
		return p, expenseValidation("income", "MISSING_INCOME", "Amount, currency, source and date are required for income.")
	}
	if p.Description == nil || strings.TrimSpace(*p.Description) == "" {
		p.Description = &source
	}
	normalized, err := s.Expenses.validate(ctx, owner, "00000000-0000-0000-0000-000000000000", models.ExpensePatch{Amount: p.Amount, Currency: p.Currency, Description: p.Description, ExpenseDate: p.Date, Notes: p.Notes}, nil)
	if err != nil {
		return p, err
	}
	p.Amount = normalized.Amount
	p.Currency = normalized.Currency
	p.Description = normalized.Description
	p.Date = normalized.ExpenseDate
	p.Notes = normalized.Notes
	return p, nil
}
func (s *IncomeService) Get(ctx context.Context, owner, id string) (models.Income, error) {
	if owner == "" {
		return models.Income{}, models.ErrUnauthorized
	}
	if !categoryUUID.MatchString(id) {
		return models.Income{}, models.ErrIncomeNotFound
	}
	return s.Repo.Get(ctx, owner, id)
}
func (s *IncomeService) Save(ctx context.Context, owner, id string, p models.IncomePatch) (models.Income, error) {
	if owner == "" {
		return models.Income{}, models.ErrUnauthorized
	}
	if id != "" {
		if p.Amount == nil && p.Currency == nil && p.Source == nil && p.Description == nil && p.Date == nil && p.Notes == nil {
			return models.Income{}, expenseValidation("body", "EMPTY_PATCH", "Provide at least one income field to update.")
		}
		old, err := s.Get(ctx, owner, id)
		if err != nil {
			return old, err
		}
		date := old.Date.Format(time.RFC3339Nano)
		if p.Amount == nil {
			p.Amount = &old.Amount
		}
		if p.Currency == nil {
			p.Currency = &old.Currency
		}
		if p.Source == nil {
			p.Source = &old.Source
		}
		if p.Description == nil {
			p.Description = &old.Description
		}
		if p.Date == nil {
			p.Date = &date
		}
		if p.Notes == nil {
			p.Notes = &old.Notes
		}
	} else if p.Currency == nil {
		prefs, err := s.Settings.Get(ctx, owner)
		if err != nil {
			return models.Income{}, err
		}
		p.Currency = &prefs.Currency
	}
	normalized, err := s.validate(ctx, owner, p)
	if err != nil {
		return models.Income{}, err
	}
	return s.Repo.Save(ctx, owner, id, normalized)
}
func (s *IncomeService) Delete(ctx context.Context, owner, id string) error {
	if owner == "" {
		return models.ErrUnauthorized
	}
	if !categoryUUID.MatchString(id) {
		return models.ErrIncomeNotFound
	}
	return s.Repo.Delete(ctx, owner, id)
}
func (s *IncomeService) List(ctx context.Context, owner string, q map[string]string) (models.IncomeList, error) {
	prefs, err := s.Settings.Get(ctx, owner)
	if err != nil {
		return models.IncomeList{}, err
	}
	loc, _ := time.LoadLocation(prefs.Timezone)
	today := time.Now().In(loc).Format("2006-01-02")
	f := models.IncomeFilter{Start: today[:7] + "-01", End: today, Currency: prefs.Currency, Timezone: prefs.Timezone, Page: 1, Limit: 20}
	for key, value := range q {
		switch key {
		case "currency":
			f.Currency = strings.ToUpper(strings.TrimSpace(value))
		case "start_date":
			f.Start = value
		case "end_date":
			f.End = value
		case "month":
			if len(value) != 7 {
				return models.IncomeList{}, expenseValidation("month", "INVALID_MONTH", "Use a valid YYYY-MM month.")
			}
			date, e := time.Parse("2006-01-02", value+"-01")
			if e != nil {
				return models.IncomeList{}, expenseValidation("month", "INVALID_MONTH", "Use a valid YYYY-MM month.")
			}
			f.Start = date.Format("2006-01-02")
			f.End = date.AddDate(0, 1, -1).Format("2006-01-02")
		case "page", "limit":
			n, e := strconv.Atoi(value)
			if e != nil || n < 1 || n > 1000000 || (key == "limit" && n > 100) {
				return models.IncomeList{}, expenseValidation(key, "INVALID_PAGINATION", "Page must be positive and limit must be between 1 and 100.")
			}
			if key == "page" {
				f.Page = n
			} else {
				f.Limit = n
			}
		default:
			return models.IncomeList{}, expenseValidation(key, "INVALID_FILTER", "Use only supported income filters.")
		}
	}
	if q["month"] != "" && (q["start_date"] != "" || q["end_date"] != "") {
		return models.IncomeList{}, expenseValidation("month", "INVALID_FILTER", "Use either a month or a date range.")
	}
	a, ea := time.Parse("2006-01-02", f.Start)
	b, eb := time.Parse("2006-01-02", f.End)
	if ea != nil || eb != nil || a.Year() < 1 || b.Year() > 9999 || a.After(b) || b.Sub(a) > 3660*24*time.Hour {
		return models.IncomeList{}, expenseValidation("date", "INVALID_RANGE", "Use a valid date range of at most 3660 days.")
	}
	one := "1"
	name := "Income"
	if _, err = s.Expenses.validate(ctx, owner, "00000000-0000-0000-0000-000000000000", models.ExpensePatch{Currency: &f.Currency, Amount: &one, Description: &name}, nil); err != nil {
		return models.IncomeList{}, err
	}
	return s.Repo.List(ctx, owner, f)
}
