package repositories

import (
	"context"
	"errors"
	"myexpense/backend/internal/models"
	"myexpense/backend/internal/services"
	"testing"
	"time"
)

func TestIntegrationOverallBudgetAndIncomeSources(t *testing.T) {
	auth := integrationRepository(t)
	ctx := context.Background()
	owner, err := auth.ResolveIdentity(ctx, models.Identity{Provider: "google", Subject: "cash-owner", Name: "Owner"}, "")
	if err != nil {
		t.Fatal(err)
	}
	other, err := auth.ResolveIdentity(ctx, models.Identity{Provider: "google", Subject: "cash-other", Name: "Other"}, "")
	if err != nil {
		t.Fatal(err)
	}
	settings := &services.SettingsService{Repo: &SettingsRepository{Pool: auth.Pool}}
	expenses := &services.ExpenseService{Repo: &ExpenseRepository{Pool: auth.Pool}, Settings: settings}
	plans := &services.PlanService{Repo: &PlanRepository{Pool: auth.Pool}, Settings: settings, Expenses: expenses}
	income := &services.IncomeService{Repo: &IncomeRepository{Pool: auth.Pool}, Settings: settings, Expenses: expenses}
	var food, transport, child string
	auth.Pool.QueryRow(ctx, "SELECT id::text FROM categories WHERE name='Food' AND user_id IS NULL").Scan(&food)
	auth.Pool.QueryRow(ctx, "SELECT id::text FROM categories WHERE name='Transport' AND user_id IS NULL").Scan(&transport)
	if err := auth.Pool.QueryRow(ctx, "INSERT INTO categories(user_id,parent_id,name) VALUES($1,$2,'Lunch child') RETURNING id::text", owner.ID, food).Scan(&child); err != nil {
		t.Fatal(err)
	}
	zone := time.FixedZone("Bangkok", 7*3600)
	today := time.Now().In(zone).Format("2006-01-02")
	month := today[:7]
	budget, err := plans.Save(ctx, owner.ID, "budget", "", models.PlanPatch{Name: planString("Whole month"), Amount: planString("17000"), Currency: planString("THB"), Date: &today})
	if err != nil || budget.CategoryID != "" {
		t.Fatal("overall budget failed", budget, err)
	}
	addExpense := func(user, category, currency, amount string) {
		t.Helper()
		if _, err := expenses.Save(ctx, user, "", models.ExpensePatch{Description: planString("Real expense"), Amount: &amount, Currency: &currency, CategoryID: &category, ExpenseDate: &today}); err != nil {
			t.Fatal(err)
		}
	}
	addExpense(owner.ID, food, "THB", "80.1234")
	addExpense(owner.ID, transport, "THB", "20.0001")
	addExpense(owner.ID, child, "THB", "9.8765")
	addExpense(owner.ID, food, "USD", "500")
	addExpense(other.ID, food, "THB", "9999")
	addIncome := func(user, source, currency, amount, date string) models.Income {
		t.Helper()
		record, err := income.Save(ctx, user, "", models.IncomePatch{Source: &source, Amount: &amount, Currency: &currency, Date: &date})
		if err != nil {
			t.Fatal(err)
		}
		return record
	}
	salary := addIncome(owner.ID, "Salary", "THB", "30000.1234", today)
	addIncome(owner.ID, "Gift", "THB", "2000", today)
	addIncome(owner.ID, "USD income", "USD", "1000", today)
	addIncome(other.ID, "Foreign income", "THB", "900000", today)
	first, _ := time.Parse("2006-01-02", month+"-01")
	previous := time.Date(first.Year(), first.Month(), 1, 0, 0, 0, 0, zone).Add(-time.Second).Format(time.RFC3339)
	addIncome(owner.ID, "Previous month", "THB", "100000", previous)
	budget, err = plans.Get(ctx, owner.ID, "budget", budget.ID)
	if err != nil || budget.Spent != "110.0000" || budget.Remaining != "16890.0000" {
		t.Fatal("overall budget mixed income, owners or currencies, or double counted children", budget, err)
	}
	if _, err := plans.Save(ctx, owner.ID, "budget", "", models.PlanPatch{Name: planString("Duplicate"), Amount: planString("1"), Date: &today}); !errors.Is(err, models.ErrPlanConflict) {
		t.Fatal("duplicate overall budget accepted", err)
	}
	categoryBudget, err := plans.Save(ctx, owner.ID, "budget", "", models.PlanPatch{Name: planString("Food only"), Amount: planString("1000"), Date: &today, CategoryID: &food})
	if err != nil || categoryBudget.Spent != "80.1234" {
		t.Fatal("category budget changed scope", categoryBudget, err)
	}
	if _, err := plans.Save(ctx, owner.ID, "recurring", "", models.PlanPatch{Name: planString("No category"), Amount: planString("1"), Date: &today}); err == nil {
		t.Fatal("recurring category became optional")
	}
	report, err := income.List(ctx, owner.ID, map[string]string{"month": month, "currency": "THB", "limit": "1"})
	if err != nil || report.Total != 2 || len(report.Items) != 1 || report.Summary.Received != "32000.1234" || report.Summary.Spent != "110.0000" || report.Summary.Net != "31890.1234" || len(report.Summary.Sources) != 2 {
		t.Fatal("income summary mixed months, currency, owners or pagination", report, err)
	}
	if report.Summary.Sources[0].Source != "Salary" || report.Summary.Sources[0].Total != "30000.1234" {
		t.Fatal("income source breakdown wrong", report.Summary.Sources)
	}
	if _, err := income.Get(ctx, other.ID, salary.ID); !errors.Is(err, models.ErrIncomeNotFound) {
		t.Fatal("foreign income exposed", err)
	}
	if err := income.Delete(ctx, other.ID, salary.ID); !errors.Is(err, models.ErrIncomeNotFound) {
		t.Fatal("foreign income deleted", err)
	}
	updated, err := income.Save(ctx, owner.ID, salary.ID, models.IncomePatch{Source: planString("Employer A")})
	if err != nil || updated.Amount != "30000.1234" || updated.Source != "Employer A" {
		t.Fatal("income partial edit lost exact amount", updated, err)
	}
	if err := income.Delete(ctx, owner.ID, salary.ID); err != nil {
		t.Fatal(err)
	}
	budget, err = plans.Get(ctx, owner.ID, "budget", budget.ID)
	if err != nil || budget.Spent != "110.0000" {
		t.Fatal("income deletion altered spending", err)
	}
	// Switching a category budget to overall requires explicitly selecting All.
	if err := plans.Delete(ctx, owner.ID, "budget", budget.ID); err != nil {
		t.Fatal(err)
	}
	switched, err := plans.Save(ctx, owner.ID, "budget", categoryBudget.ID, models.PlanPatch{CategoryID: planString("")})
	if err != nil || switched.CategoryID != "" || switched.Spent != "110.0000" {
		t.Fatal("cannot switch to overall scope", switched, err)
	}
}
