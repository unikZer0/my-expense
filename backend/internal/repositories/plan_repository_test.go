package repositories

import (
	"context"
	"errors"
	"myexpense/backend/internal/models"
	"myexpense/backend/internal/services"
	"sync"
	"testing"
	"time"
)

func planString(s string) *string { return &s }
func TestIntegrationPlansProgressOwnershipAndScheduling(t *testing.T) {
	auth := integrationRepository(t)
	ctx := context.Background()
	owner, err := auth.ResolveIdentity(ctx, models.Identity{Provider: "google", Subject: "plan-owner", Name: "Owner"}, "")
	if err != nil {
		t.Fatal(err)
	}
	other, err := auth.ResolveIdentity(ctx, models.Identity{Provider: "google", Subject: "plan-other", Name: "Other"}, "")
	if err != nil {
		t.Fatal(err)
	}
	settings := &services.SettingsService{Repo: &SettingsRepository{Pool: auth.Pool}}
	expenses := &services.ExpenseService{Repo: &ExpenseRepository{Pool: auth.Pool}, Settings: settings}
	repo := &PlanRepository{Pool: auth.Pool}
	svc := &services.PlanService{Repo: repo, Expenses: expenses, Settings: settings}
	var category string
	if err := auth.Pool.QueryRow(ctx, "SELECT id::text FROM categories WHERE name='Food' AND user_id IS NULL LIMIT 1").Scan(&category); err != nil {
		t.Fatal(err)
	}
	today := time.Now().In(time.FixedZone("Bangkok", 7*3600)).Format("2006-01-02")
	patch := models.PlanPatch{Name: planString("Monthly food"), Amount: planString("100.1234"), Currency: planString("LAK"), CategoryID: &category, Date: &today}
	budget, err := svc.Save(ctx, owner.ID, "budget", "", patch)
	if err != nil {
		t.Fatal(err)
	}
	if budget.Date != today[:7]+"-01" || budget.Amount != "100.1234" {
		t.Fatal("month or decimal changed", budget)
	}
	add := func(user, currency, amount string) {
		t.Helper()
		_, err := expenses.Save(ctx, user, "", models.ExpensePatch{Description: planString("Actual expense"), Amount: &amount, Currency: &currency, CategoryID: &category, ExpenseDate: &today})
		if err != nil {
			t.Fatal(err)
		}
	}
	add(owner.ID, "LAK", "80.1234")
	add(owner.ID, "THB", "500")
	add(other.ID, "LAK", "999")
	budget, err = svc.Get(ctx, owner.ID, "budget", budget.ID)
	if err != nil || budget.Spent != "80.1234" || budget.Remaining != "20.0000" {
		t.Fatal("budget progress mixed owners/currencies or rounded money", budget, err)
	}
	if _, err := svc.Save(ctx, owner.ID, "budget", "", patch); !errors.Is(err, models.ErrPlanConflict) {
		t.Fatal("duplicate monthly budget accepted", err)
	}
	if _, err := svc.Get(ctx, other.ID, "budget", budget.ID); !errors.Is(err, models.ErrPlanNotFound) {
		t.Fatal("foreign budget exposed", err)
	}
	if err := svc.Delete(ctx, other.ID, "budget", budget.ID); !errors.Is(err, models.ErrPlanNotFound) {
		t.Fatal("foreign delete accepted", err)
	}
	patch.Amount = planString("0.0000")
	if _, err := svc.Save(ctx, owner.ID, "budget", "", patch); err == nil {
		t.Fatal("zero budget accepted")
	}
	patch.Name = planString("Daily coffee")
	patch.Amount = planString("9.9999")
	patch.Frequency = planString("daily")
	recurring, err := svc.Save(ctx, owner.ID, "recurring", "", patch)
	if err != nil {
		t.Fatal(err)
	}
	if recurring.Enabled {
		t.Fatal("automation enabled without explicit choice")
	}
	if done, err := repo.GenerateDue(ctx); err != nil || done {
		t.Fatal("disabled plan generated expense", err)
	}
	enabled := true
	if _, err := svc.Save(ctx, owner.ID, "recurring", recurring.ID, models.PlanPatch{Enabled: &enabled}); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	failures := make(chan error, 8)
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := repo.GenerateDue(ctx)
			if err != nil {
				failures <- err
			}
		}()
	}
	wg.Wait()
	close(failures)
	for err := range failures {
		t.Fatal("concurrent worker failed", err)
	}
	var n int
	var amount string
	if err := auth.Pool.QueryRow(ctx, `SELECT count(*),min(e.amount)::text FROM recurring_occurrences o JOIN expenses e ON e.id=o.expense_id WHERE o.plan_id=$1`, recurring.ID).Scan(&n, &amount); err != nil || n != 1 || amount != "9.9999" {
		t.Fatal("worker duplicated or changed amount", n, amount, err)
	}
	updated, err := svc.Get(ctx, owner.ID, "recurring", recurring.ID)
	if err != nil || updated.Date <= today {
		t.Fatal("next due date not advanced", updated, err)
	}
	if done, err := repo.GenerateDue(ctx); err != nil || done {
		t.Fatal("repeat worker duplicated occurrence", err)
	}
	if err := svc.Delete(ctx, owner.ID, "recurring", recurring.ID); err != nil {
		t.Fatal(err)
	}
	if err := auth.Pool.QueryRow(ctx, `SELECT count(*) FROM recurring_occurrences o JOIN expenses e ON e.id=o.expense_id WHERE o.plan_id=$1`, recurring.ID).Scan(&n); err != nil || n != 1 {
		t.Fatal("deleting recurring plan removed history", err)
	}
	if err := svc.Delete(ctx, owner.ID, "budget", budget.ID); err != nil {
		t.Fatal(err)
	}
}
