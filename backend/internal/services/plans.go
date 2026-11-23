package services

import (
	"context"
	"myexpense/backend/internal/models"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type PlanRepository interface {
	List(context.Context, string, string) ([]models.Plan, error)
	Get(context.Context, string, string, string) (models.Plan, error)
	Save(context.Context, string, models.Plan) (models.Plan, error)
	Delete(context.Context, string, string, string) error
	GenerateDue(context.Context) (bool, error)
}
type PlanService struct {
	Repo     PlanRepository
	Expenses *ExpenseService
	Settings *SettingsService
}

func (s *PlanService) List(ctx context.Context, owner, kind string) ([]models.Plan, error) {
	return s.Repo.List(ctx, owner, kind)
}
func (s *PlanService) Get(ctx context.Context, owner, kind, id string) (models.Plan, error) {
	if !categoryUUID.MatchString(id) {
		return models.Plan{}, models.ErrPlanNotFound
	}
	return s.Repo.Get(ctx, owner, kind, id)
}
func (s *PlanService) Delete(ctx context.Context, owner, kind, id string) error {
	if !categoryUUID.MatchString(id) {
		return models.ErrPlanNotFound
	}
	return s.Repo.Delete(ctx, owner, kind, id)
}
func (s *PlanService) Save(ctx context.Context, owner, kind, id string, patch models.PlanPatch) (models.Plan, error) {
	var plan models.Plan
	var err error
	if id != "" {
		plan, err = s.Get(ctx, owner, kind, id)
		if err != nil {
			return plan, err
		}
	} else {
		prefs, e := s.Settings.Get(ctx, owner)
		if e != nil {
			return plan, e
		}
		plan = models.Plan{Kind: kind, Currency: prefs.Currency, Timezone: prefs.Timezone, Frequency: "monthly"}
	}
	if patch.Name == nil && patch.Amount == nil && patch.Currency == nil && patch.CategoryID == nil && patch.Date == nil && patch.Frequency == nil && patch.Enabled == nil {
		return plan, expenseValidation("body", "EMPTY_PATCH", "Provide at least one plan field.")
	}
	if patch.Name != nil {
		plan.Name = strings.TrimSpace(*patch.Name)
	}
	if patch.Amount != nil {
		plan.Amount = *patch.Amount
	}
	if patch.Currency != nil {
		plan.Currency = *patch.Currency
	}
	if patch.CategoryID != nil {
		plan.CategoryID = *patch.CategoryID
	}
	if patch.Date != nil {
		plan.Date = *patch.Date
	}
	if patch.Frequency != nil {
		plan.Frequency = *patch.Frequency
	}
	if patch.Enabled != nil {
		plan.Enabled = *patch.Enabled
	}
	if utf8.RuneCountInString(plan.Name) < 1 || utf8.RuneCountInString(plan.Name) > 100 || strings.ContainsFunc(plan.Name, unicode.IsControl) {
		return plan, expenseValidation("name", "INVALID_NAME", "Enter a plan name of 1–100 characters without control characters.")
	}
	date, e := time.Parse("2006-01-02", plan.Date)
	if e != nil || date.Year() < 1900 || date.Year() > 2100 {
		return plan, expenseValidation("date", "INVALID_DATE", "Enter a valid plan date between 1900 and 2100.")
	}
	loc, e := time.LoadLocation(plan.Timezone)
	if e != nil {
		return plan, e
	}
	if kind == "budget" {
		plan.Date = date.Format("2006-01") + "-01"
		plan.Frequency = "monthly"
		plan.Enabled = false
		plan.AnchorDay = 1
	} else {
		if plan.Frequency != "daily" && plan.Frequency != "weekly" && plan.Frequency != "monthly" && plan.Frequency != "yearly" {
			return plan, expenseValidation("frequency", "INVALID_FREQUENCY", "Choose daily, weekly, monthly, or yearly.")
		}
		if (id == "" || patch.Date != nil || (patch.Enabled != nil && *patch.Enabled)) && plan.Date < time.Now().In(loc).Format("2006-01-02") {
			return plan, expenseValidation("date", "PAST_DATE", "Next due date must be today or later in the plan timezone.")
		}
		if id == "" || patch.Date != nil {
			plan.AnchorDay = date.Day()
		}
	}
	validationID := ""
	var categoryID *string = &plan.CategoryID
	if kind == "budget" && plan.CategoryID == "" {
		validationID = "00000000-0000-0000-0000-000000000000"
		categoryID = nil
	}
	var normalized models.ExpensePatch
	normalized, err = s.Expenses.validate(ctx, owner, validationID, models.ExpensePatch{Amount: &plan.Amount, Currency: &plan.Currency, Description: &plan.Name, CategoryID: categoryID, ExpenseDate: &plan.Date}, loc)
	if err != nil {
		return plan, err
	}
	plan.Amount = *normalized.Amount
	plan.Currency = *normalized.Currency
	return s.Repo.Save(ctx, owner, plan)
}

// Calendar recurrence retains the original day, so Jan 31 -> Feb 28 -> Mar 31.
func NextPlanDate(date time.Time, frequency string, anchor int) time.Time {
	if frequency == "daily" {
		return date.AddDate(0, 0, 1)
	}
	if frequency == "weekly" {
		return date.AddDate(0, 0, 7)
	}
	year, month := date.Year(), date.Month()
	if frequency == "yearly" {
		year++
	} else {
		month++
		if month > 12 {
			month = 1
			year++
		}
	}
	last := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
	if anchor > last {
		anchor = last
	}
	return time.Date(year, month, anchor, 0, 0, 0, 0, time.UTC)
}
func (s *PlanService) Run(ctx context.Context) {
	for ctx.Err() == nil {
		for range 100 {
			done, err := s.Repo.GenerateDue(ctx)
			if err != nil || !done {
				break
			}
		}
		if !linePause(ctx, time.Minute) {
			return
		}
	}
}
