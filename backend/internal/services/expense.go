package services

import (
	"context"
	"math/big"
	"myexpense/backend/internal/models"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type ExpenseRepository interface {
	List(context.Context, string, models.ExpenseFilter) (models.ExpenseList, error)
	Get(context.Context, string, string) (models.Expense, error)
	Save(context.Context, string, string, models.ExpensePatch) (models.Expense, error)
	Delete(context.Context, string, string) error
	DeleteMany(context.Context, string, []string) (int64, error)
}
type ExpenseService struct {
	Repo     ExpenseRepository
	Settings *SettingsService
}

var expenseDecimal = regexp.MustCompile(`^\d{1,16}(\.\d{1,4})?$`)

func validExpenseAmount(value string, zero bool) bool {
	if !expenseDecimal.MatchString(value) {
		return false
	}
	n, ok := new(big.Rat).SetString(value)
	return ok && (n.Sign() > 0 || (zero && n.Sign() == 0))
}
func expenseValidation(field, code, message string) error {
	return &models.ValidationError{Fields: []models.FieldError{{Field: field, Code: code, Message: message}}}
}
func (s *ExpenseService) location(ctx context.Context, owner string) (*time.Location, error) {
	settings, err := s.Settings.Get(ctx, owner)
	if err != nil {
		return nil, err
	}
	return time.LoadLocation(settings.Timezone)
}
func (s *ExpenseService) Save(ctx context.Context, owner, id string, p models.ExpensePatch) (models.Expense, error) {
	normalized, err := s.validate(ctx, owner, id, p, nil)
	if err != nil {
		return models.Expense{}, err
	}
	return s.Repo.Save(ctx, owner, strings.ToLower(id), normalized)
}
func (s *ExpenseService) validate(ctx context.Context, owner, id string, p models.ExpensePatch, location *time.Location) (models.ExpensePatch, error) {
	if owner == "" {
		return models.ExpensePatch{}, models.ErrUnauthorized
	}
	id = strings.ToLower(id)
	if id != "" && !categoryUUID.MatchString(id) {
		return models.ExpensePatch{}, models.ErrExpenseNotFound
	}
	fields := []models.FieldError{}
	add := func(field, code, message string) {
		fields = append(fields, models.FieldError{Field: field, Code: code, Message: message})
	}
	if id == "" && (p.Amount == nil || p.Currency == nil || p.Description == nil || p.CategoryID == nil || p.ExpenseDate == nil) {
		add("expense", "REQUIRED_FIELDS", "Amount, currency, description, category, and expense date are required.")
	}
	if id != "" && p.Amount == nil && p.Currency == nil && p.Description == nil && p.CategoryID == nil && p.ExpenseDate == nil && p.Notes == nil {
		add("expense", "EMPTY_PATCH", "Provide at least one expense field to update.")
	}
	if p.Amount != nil {
		v := strings.TrimSpace(*p.Amount)
		p.Amount = &v
		if !validExpenseAmount(v, false) {
			add("amount", "INVALID_AMOUNT", "Use a positive amount with up to 16 integer digits and 4 decimal places.")
		}
	}
	if p.Currency != nil {
		v := strings.ToUpper(strings.TrimSpace(*p.Currency))
		p.Currency = &v
		if !slices.Contains([]string{"THB", "LAK", "USD", "EUR", "JPY", "SGD"}, v) {
			add("currency", "UNSUPPORTED_CURRENCY", "Choose a supported currency: THB, LAK, USD, EUR, JPY, or SGD.")
		}
	}
	if p.Description != nil {
		v := strings.TrimSpace(*p.Description)
		p.Description = &v
		if v == "" || utf8.RuneCountInString(v) > 200 || strings.ContainsFunc(v, unicode.IsControl) {
			add("description", "INVALID_DESCRIPTION", "Enter a description of 1–200 characters without control characters.")
		}
	}
	if p.Notes != nil {
		if utf8.RuneCountInString(*p.Notes) > 2000 || strings.ContainsRune(*p.Notes, 0) {
			add("notes", "INVALID_NOTES", "Notes must be at most 2000 characters without null characters.")
		}
	}
	if p.CategoryID != nil {
		v := strings.ToLower(strings.TrimSpace(*p.CategoryID))
		p.CategoryID = &v
		if !categoryUUID.MatchString(v) {
			add("category_id", "INVALID_CATEGORY", "Choose an available category.")
		}
	}
	if p.ExpenseDate != nil {
		value := strings.TrimSpace(*p.ExpenseDate)
		var date time.Time
		var err error
		if len(value) == 10 {
			var loc *time.Location
			loc = location
			if loc == nil {
				loc, err = s.location(ctx, owner)
			}
			if err != nil {
				return models.ExpensePatch{}, err
			}
			date, err = time.ParseInLocation("2006-01-02", value, loc)
		} else {
			date, err = time.Parse(time.RFC3339Nano, value)
		}
		if err != nil || date.Year() < 1 || date.Year() > 9999 {
			add("expense_date", "INVALID_DATE", "Use a valid YYYY-MM-DD date or RFC3339 timestamp with a timezone.")
		} else {
			value = date.Format(time.RFC3339Nano)
			p.ExpenseDate = &value
		}
	}
	if len(fields) > 0 {
		return models.ExpensePatch{}, &models.ValidationError{Fields: fields}
	}
	return p, nil
}
func (s *ExpenseService) Get(ctx context.Context, owner, id string) (models.Expense, error) {
	if owner == "" {
		return models.Expense{}, models.ErrUnauthorized
	}
	if !categoryUUID.MatchString(id) {
		return models.Expense{}, models.ErrExpenseNotFound
	}
	return s.Repo.Get(ctx, owner, strings.ToLower(id))
}
func (s *ExpenseService) Delete(ctx context.Context, owner, id string) error {
	if owner == "" {
		return models.ErrUnauthorized
	}
	if !categoryUUID.MatchString(id) {
		return models.ErrExpenseNotFound
	}
	return s.Repo.Delete(ctx, owner, strings.ToLower(id))
}

func (s *ExpenseService) DeleteMany(ctx context.Context, owner string, ids []string) (int64, error) {
	if owner == "" {
		return 0, models.ErrUnauthorized
	}
	if len(ids) < 1 || len(ids) > 100 {
		return 0, expenseValidation("ids", "INVALID_SELECTION", "Select between 1 and 100 expenses.")
	}
	seen := make(map[string]struct{}, len(ids))
	normalized := make([]string, 0, len(ids))
	for _, id := range ids {
		id = strings.ToLower(strings.TrimSpace(id))
		if !categoryUUID.MatchString(id) {
			return 0, expenseValidation("ids", "INVALID_EXPENSE", "Select only valid expenses.")
		}
		if _, exists := seen[id]; exists {
			return 0, expenseValidation("ids", "DUPLICATE_EXPENSE", "Select each expense only once.")
		}
		seen[id] = struct{}{}
		normalized = append(normalized, id)
	}
	return s.Repo.DeleteMany(ctx, owner, normalized)
}
func (s *ExpenseService) List(ctx context.Context, owner string, q map[string]string) (models.ExpenseList, error) {
	if owner == "" {
		return models.ExpenseList{}, models.ErrUnauthorized
	}
	f := models.ExpenseFilter{Page: 1, Limit: 20, SortBy: "date", SortOrder: "DESC"}
	allowed := []string{"page", "limit", "start_date", "end_date", "category_id", "currency", "min_amount", "max_amount", "search", "sort_by", "sort_order"}
	for key := range q {
		if !slices.Contains(allowed, key) {
			return models.ExpenseList{}, expenseValidation(key, "UNKNOWN_FILTER", "Use only supported expense filters.")
		}
	}
	for _, entry := range []struct {
		key    string
		target *int
		max    int
	}{{"page", &f.Page, 1000000}, {"limit", &f.Limit, 100}} {
		if value := q[entry.key]; value != "" {
			n, err := strconv.Atoi(value)
			if err != nil || n < 1 || n > entry.max {
				return models.ExpenseList{}, expenseValidation(entry.key, "INVALID_PAGINATION", "Page must be positive and limit must be between 1 and 100.")
			}
			*entry.target = n
		}
	}
	if value := q["sort_by"]; value != "" {
		if value != "date" && value != "amount" {
			return models.ExpenseList{}, expenseValidation("sort_by", "INVALID_SORT", "Sort by date or amount.")
		}
		f.SortBy = value
	}
	if value := q["sort_order"]; value != "" {
		value = strings.ToUpper(value)
		if value != "ASC" && value != "DESC" {
			return models.ExpenseList{}, expenseValidation("sort_order", "INVALID_SORT", "Sort order must be ASC or DESC.")
		}
		f.SortOrder = value
	}
	f.Search = strings.TrimSpace(q["search"])
	if utf8.RuneCountInString(f.Search) > 200 || strings.ContainsRune(f.Search, 0) {
		return models.ExpenseList{}, expenseValidation("search", "INVALID_SEARCH", "Search must be at most 200 characters without null characters.")
	}
	f.CategoryID = strings.ToLower(q["category_id"])
	if f.CategoryID != "" && !categoryUUID.MatchString(f.CategoryID) {
		return models.ExpenseList{}, expenseValidation("category_id", "INVALID_CATEGORY", "Choose an available category.")
	}
	f.Currency = strings.ToUpper(q["currency"])
	if f.Currency != "" && !slices.Contains([]string{"THB", "LAK", "USD", "EUR", "JPY", "SGD"}, f.Currency) {
		return models.ExpenseList{}, expenseValidation("currency", "UNSUPPORTED_CURRENCY", "Choose a supported currency: THB, LAK, USD, EUR, JPY, or SGD.")
	}
	for _, entry := range []struct {
		key    string
		target **string
	}{{"min_amount", &f.MinAmount}, {"max_amount", &f.MaxAmount}} {
		if value := q[entry.key]; value != "" {
			if !validExpenseAmount(value, true) {
				return models.ExpenseList{}, expenseValidation(entry.key, "INVALID_AMOUNT", "Amount filters must be nonnegative decimals with up to 4 decimal places.")
			}
			v := value
			*entry.target = &v
		}
	}
	if f.MinAmount != nil && f.MaxAmount != nil {
		a, _ := new(big.Rat).SetString(*f.MinAmount)
		b, _ := new(big.Rat).SetString(*f.MaxAmount)
		if a.Cmp(b) > 0 {
			return models.ExpenseList{}, expenseValidation("max_amount", "INVALID_RANGE", "Maximum amount must be at least the minimum.")
		}
	}
	if q["start_date"] != "" || q["end_date"] != "" {
		loc, err := s.location(ctx, owner)
		if err != nil {
			return models.ExpenseList{}, err
		}
		for _, entry := range []struct {
			key    string
			target **time.Time
		}{{"start_date", &f.Start}, {"end_date", &f.End}} {
			if value := q[entry.key]; value != "" {
				date, err := time.ParseInLocation("2006-01-02", value, loc)
				if err != nil || date.Year() < 1 {
					return models.ExpenseList{}, expenseValidation(entry.key, "INVALID_DATE", "Use a valid YYYY-MM-DD filter date.")
				}
				if entry.key == "end_date" {
					date = date.AddDate(0, 0, 1)
				}
				*entry.target = &date
			}
		}
		if f.Start != nil && f.End != nil && !f.Start.Before(*f.End) {
			return models.ExpenseList{}, expenseValidation("end_date", "INVALID_RANGE", "End date must follow start date.")
		}
	}
	return s.Repo.List(ctx, owner, f)
}
