package repositories

import (
	"context"
	"errors"
	"myexpense/backend/internal/models"
	"myexpense/backend/internal/services"
	"testing"
)

func TestIntegrationExpenseCRUDIsolationFiltersAndPrecision(t *testing.T) {
	auth := integrationRepository(t)
	ctx := context.Background()
	owner, err := auth.ResolveIdentity(ctx, models.Identity{Provider: "google", Subject: "expense-owner", Name: "Owner"}, "")
	if err != nil {
		t.Fatal(err)
	}
	other, err := auth.ResolveIdentity(ctx, models.Identity{Provider: "line", Subject: "expense-other", Name: "Other"}, "")
	if err != nil {
		t.Fatal(err)
	}
	service := &services.ExpenseService{Repo: &ExpenseRepository{Pool: auth.Pool}, Settings: &services.SettingsService{Repo: &SettingsRepository{Pool: auth.Pool}}}
	cats := &CategoryRepository{Pool: auth.Pool}
	defaults, err := cats.List(ctx, owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	category := defaults[0].ID
	create := func(user, amount, currency, description, date, notes, cat string) models.Expense {
		t.Helper()
		e, err := service.Save(ctx, user, "", models.ExpensePatch{Amount: &amount, Currency: &currency, Description: &description, CategoryID: &cat, ExpenseDate: &date, Notes: &notes})
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	first := create(owner.ID, "9999999999999999.9999", " lak ", "  Large exact value  ", "2026-11-05", "Precision %_ note", category)
	if first.Amount != "9999999999999999.9999" || first.Currency != "LAK" || first.Description != "Large exact value" || first.ExpenseDate.UTC().Format("2006-01-02T15:04:05Z") != "2026-11-04T17:00:00Z" {
		t.Fatalf("wrong normalization: %+v", first)
	}
	second := create(owner.ID, "120.5001", "THB", "Lunch", "2026-11-05T23:59:59+07:00", "Work lunch", category)
	third := create(owner.ID, "2.0001", "THB", "Coffee", "2026-11-06T00:00:00+07:00", "", category)
	create(other.ID, "12", "THB", "Private", "2026-11-05", "", category)
	for _, test := range []struct {
		q     map[string]string
		count int64
		first string
	}{
		{map[string]string{}, 3, third.ID},
		{map[string]string{"start_date": "2026-11-05", "end_date": "2026-11-05"}, 2, second.ID},
		{map[string]string{"currency": "LAK"}, 1, first.ID},
		{map[string]string{"search": "%_"}, 1, first.ID},
		{map[string]string{"search": "WORK"}, 1, second.ID},
		{map[string]string{"min_amount": "120.5001", "max_amount": "120.5001"}, 1, second.ID},
		{map[string]string{"sort_by": "amount", "sort_order": "ASC", "limit": "1", "page": "2"}, 3, second.ID},
		{map[string]string{"category_id": category}, 3, third.ID},
	} {
		list, err := service.List(ctx, owner.ID, test.q)
		if err != nil || list.Total != test.count || len(list.Items) == 0 || list.Items[0].ID != test.first {
			t.Fatalf("filters %+v: %+v %v", test.q, list, err)
		}
	}
	list, err := service.List(ctx, other.ID, map[string]string{})
	if err != nil || list.Total != 1 {
		t.Fatal("foreign expenses leaked", err)
	}
	if _, err := service.Get(ctx, other.ID, first.ID); !errors.Is(err, models.ErrExpenseNotFound) {
		t.Fatal("foreign get accepted", err)
	}
	description := "Updated lunch"
	if _, err := service.Save(ctx, other.ID, first.ID, models.ExpensePatch{Description: &description}); !errors.Is(err, models.ErrExpenseNotFound) {
		t.Fatal("foreign patch accepted", err)
	}
	if err := service.Delete(ctx, other.ID, first.ID); !errors.Is(err, models.ErrExpenseNotFound) {
		t.Fatal("foreign delete accepted", err)
	}
	notes := ""
	updated, err := service.Save(ctx, owner.ID, second.ID, models.ExpensePatch{Description: &description, Notes: &notes})
	if err != nil || updated.Amount != "120.5001" || updated.Currency != "THB" || !updated.ExpenseDate.Equal(second.ExpenseDate) || updated.Notes != "" {
		t.Fatal("patch cleared omitted values", err)
	}
	foreignName := "Private category"
	foreignCat, err := cats.Save(ctx, other.ID, "", models.CategoryPatch{Name: &foreignName})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.Save(ctx, owner.ID, second.ID, models.ExpensePatch{CategoryID: &foreignCat.ID}); !errors.Is(err, models.ErrExpenseCategory) {
		t.Fatal("foreign category accepted", err)
	}
	name := "Linked category"
	ownCat, err := cats.Save(ctx, owner.ID, "", models.CategoryPatch{Name: &name})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.Save(ctx, owner.ID, second.ID, models.ExpensePatch{CategoryID: &ownCat.ID}); err != nil {
		t.Fatal(err)
	}
	if err := cats.Delete(ctx, owner.ID, ownCat.ID); !errors.Is(err, models.ErrCategoryInUse) {
		t.Fatal("expense reference not protected", err)
	}
	if err := service.Delete(ctx, owner.ID, second.ID); err != nil {
		t.Fatal(err)
	}
	if err := cats.Delete(ctx, owner.ID, ownCat.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Get(ctx, owner.ID, second.ID); !errors.Is(err, models.ErrExpenseNotFound) {
		t.Fatal("deleted expense found", err)
	}
	zone := "America/New_York"
	if _, err := service.Settings.Update(ctx, owner.ID, models.SettingsPatch{Timezone: &zone}); err != nil {
		t.Fatal(err)
	}
	create(owner.ID, "10", "USD", "DST start", "2026-03-08T00:00:00-05:00", "", category)
	create(owner.ID, "11", "USD", "DST end", "2026-03-08T23:59:59-04:00", "", category)
	create(owner.ID, "12", "USD", "Next day", "2026-03-09T00:00:00-04:00", "", category)
	list, err = service.List(ctx, owner.ID, map[string]string{"start_date": "2026-03-08", "end_date": "2026-03-08"})
	if err != nil || list.Total != 2 {
		t.Fatal("DST day boundaries incorrect", err, list.Total)
	}
	if _, err := (&UserRepository{Pool: auth.Pool}).RequestDeletion(ctx, owner.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := service.List(ctx, owner.ID, map[string]string{}); !errors.Is(err, models.ErrUnauthorized) {
		t.Fatal("inactive account list accepted", err)
	}
}
