package repositories

import (
	"context"
	"errors"
	"myexpense/backend/internal/models"
	"myexpense/backend/internal/services"
	"testing"
)

func TestIntegrationSavedReportsGroupingCurrencyPrecisionAndTimezone(t *testing.T) {
	auth := integrationRepository(t)
	ctx := context.Background()
	owner, err := auth.ResolveIdentity(ctx, models.Identity{Provider: "google", Subject: "report-owner", Name: "Owner"}, "")
	if err != nil {
		t.Fatal(err)
	}
	other, err := auth.ResolveIdentity(ctx, models.Identity{Provider: "line", Subject: "report-other", Name: "Other"}, "")
	if err != nil {
		t.Fatal(err)
	}
	settings := &services.SettingsService{Repo: &SettingsRepository{Pool: auth.Pool}}
	currency := "LAK"
	if _, err := settings.Update(ctx, owner.ID, models.SettingsPatch{Currency: &currency}); err != nil {
		t.Fatal(err)
	}
	cats := &CategoryRepository{Pool: auth.Pool}
	list, err := cats.List(ctx, owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	food, transport := "", ""
	for _, c := range list {
		if c.Name == "Food" {
			food = c.ID
		}
		if c.Name == "Transport" {
			transport = c.ID
		}
	}
	reports := &services.ReportService{Repo: &ReportRepository{Pool: auth.Pool}, Settings: settings}
	expenses := &services.ExpenseService{Repo: &ExpenseRepository{Pool: auth.Pool}, Settings: settings}
	add := func(user, amount, currency, date, category string) {
		t.Helper()
		description := "Report test"
		if _, err := expenses.Save(ctx, user, "", models.ExpensePatch{Amount: &amount, Currency: &currency, Description: &description, CategoryID: &category, ExpenseDate: &date}); err != nil {
			t.Fatal(err)
		}
	}
	add(owner.ID, "20.0001", "LAK", "2026-12-31T23:59:59+07:00", food)
	add(owner.ID, "30.0002", "LAK", "2027-01-01T00:00:00+07:00", transport)
	add(other.ID, "999", "LAK", "2027-01-01T00:00:00+07:00", food)
	add(owner.ID, "100", "USD", "2027-01-01T00:00:00+07:00", food)
	q := map[string]string{"start_date": "2026-12-30", "end_date": "2027-01-02"}
	daily, err := reports.Get(ctx, owner.ID, "daily", q)
	if err != nil {
		t.Fatal(err)
	}
	if daily.Total != "50.0003" || daily.Average != "25.0002" || daily.Count != 2 || daily.Currency != "LAK" || daily.Timezone != "Asia/Bangkok" || len(daily.Rows) != 4 {
		t.Fatalf("wrong report: %+v", daily)
	}
	if daily.Rows[0].Total != "0.0000" || daily.Rows[0].Count != 0 || daily.Rows[1].Total != "20.0001" || daily.Rows[2].Total != "30.0002" || daily.Rows[3].Count != 0 {
		t.Fatal("daily timezone grouping or zero buckets wrong", daily.Rows)
	}
	if len(daily.Categories) != 2 || daily.Categories[0].CategoryID != transport || daily.Categories[0].Percentage != "60.00" {
		t.Fatal("incorrect category breakdown", daily.Categories)
	}
	weekly, err := reports.Get(ctx, owner.ID, "weekly", map[string]string{"start_date": "2026-12-30", "end_date": "2027-01-05"})
	if err != nil || len(weekly.Rows) != 2 || weekly.Rows[0].StartDate != "2026-12-28" || weekly.Rows[0].EndDate != "2027-01-03" || weekly.Rows[0].Count != 2 || !weekly.Rows[0].Partial || weekly.Rows[1].Count != 0 {
		t.Fatal("Monday/week-year grouping wrong", err, weekly.Rows)
	}
	monthly, err := reports.Get(ctx, owner.ID, "monthly", map[string]string{"start_date": "2026-12-01", "end_date": "2027-01-31"})
	if err != nil || len(monthly.Rows) != 2 || monthly.Rows[0].Total != "20.0001" || monthly.Rows[1].Total != "30.0002" || monthly.Rows[0].Partial || monthly.Rows[1].EndDate != "2027-01-31" {
		t.Fatal("monthly grouping wrong", err, monthly.Rows)
	}
	summary, err := reports.Get(ctx, owner.ID, "summary", q)
	if err != nil || len(summary.Rows) != 1 || summary.Rows[0].Total != summary.Total || summary.Rows[0].Count != summary.Count {
		t.Fatal("summary mismatch", err)
	}
	q["currency"] = "usd"
	usd, err := reports.Get(ctx, owner.ID, "summary", q)
	if err != nil || usd.Total != "100.0000" || usd.Count != 1 || usd.Currency != "USD" {
		t.Fatal("currency mixed or converted", err, usd)
	}
	delete(q, "currency")
	q["category_id"] = food
	filtered, err := reports.Get(ctx, owner.ID, "daily", q)
	if err != nil || filtered.Total != "20.0001" || filtered.Count != 1 {
		t.Fatal("category filter wrong", err)
	}
	delete(q, "category_id")
	add(owner.ID, "9999999999999999.9999", "LAK", "2025-05-01", food)
	add(owner.ID, "9999999999999999.9999", "LAK", "2025-05-01", food)
	large, err := reports.Get(ctx, owner.ID, "summary", map[string]string{"start_date": "2025-05-01", "end_date": "2025-05-01"})
	if err != nil || large.Total != "19999999999999999.9998" || large.Average != "9999999999999999.9999" {
		t.Fatal("report decimal precision lost", err, large)
	}
	leap, err := reports.Get(ctx, owner.ID, "daily", map[string]string{"start_date": "2024-01-01", "end_date": "2024-12-31"})
	if err != nil || len(leap.Rows) != 366 || leap.Count != 0 || leap.Total != "0.0000" || len(leap.Categories) != 0 {
		t.Fatal("leap-year zero report wrong", err, len(leap.Rows))
	}
	zone := "America/New_York"
	if _, err := settings.Update(ctx, owner.ID, models.SettingsPatch{Timezone: &zone}); err != nil {
		t.Fatal(err)
	}
	add(owner.ID, "1", "LAK", "2026-03-07T23:59:59-05:00", food)
	add(owner.ID, "10", "LAK", "2026-03-08T00:00:00-05:00", food)
	add(owner.ID, "20", "LAK", "2026-03-08T23:59:59-04:00", food)
	add(owner.ID, "30", "LAK", "2026-03-09T00:00:00-04:00", food)
	dst, err := reports.Get(ctx, owner.ID, "daily", map[string]string{"start_date": "2026-03-08", "end_date": "2026-03-08"})
	if err != nil || dst.Count != 2 || dst.Total != "30.0000" || len(dst.Rows) != 1 || dst.Rows[0].StartDate != "2026-03-08" {
		t.Fatal("DST date boundaries wrong", err, dst)
	}
	zone = "Asia/Bangkok"
	settings.Update(ctx, owner.ID, models.SettingsPatch{Timezone: &zone})
	bangkok, err := reports.Get(ctx, owner.ID, "daily", map[string]string{"start_date": "2026-03-08", "end_date": "2026-03-08"})
	if err != nil || bangkok.Total != "11.0000" || bangkok.Timezone != zone {
		t.Fatal("timezone preference not applied", err, bangkok)
	}
	zone = "America/Sao_Paulo"
	if _, err := settings.Update(ctx, owner.ID, models.SettingsPatch{Timezone: &zone}); err != nil {
		t.Fatal(err)
	}
	add(owner.ID, "1", "LAK", "2018-11-03T23:30:00-03:00", food)
	add(owner.ID, "10", "LAK", "2018-11-04T01:00:00-02:00", food)
	add(owner.ID, "20", "LAK", "2018-11-04T23:59:59-02:00", food)
	add(owner.ID, "30", "LAK", "2018-11-05T00:00:00-02:00", food)
	midnight, err := reports.Get(ctx, owner.ID, "daily", map[string]string{"start_date": "2018-11-04", "end_date": "2018-11-04"})
	if err != nil || midnight.Total != "30.0000" || midnight.Count != 2 || midnight.Rows[0].Total != midnight.Total {
		t.Fatal("midnight transition made totals inconsistent with buckets", err, midnight)
	}
	zone = "Pacific/Apia"
	if _, err := settings.Update(ctx, owner.ID, models.SettingsPatch{Timezone: &zone}); err != nil {
		t.Fatal(err)
	}
	skipped, err := reports.Get(ctx, owner.ID, "daily", map[string]string{"start_date": "2011-12-30", "end_date": "2011-12-30"})
	if err != nil || skipped.Count != 0 || len(skipped.Rows) != 1 {
		t.Fatal("skipped civil date not handled", err, skipped)
	}
	zone = "Asia/Bangkok"
	if _, err := settings.Update(ctx, owner.ID, models.SettingsPatch{Timezone: &zone}); err != nil {
		t.Fatal(err)
	}
	privateName := "Private foreign name"
	foreign, err := cats.Save(ctx, other.ID, "", models.CategoryPatch{Name: &privateName})
	if err != nil {
		t.Fatal(err)
	}
	q["category_id"] = foreign.ID
	empty, err := reports.Get(ctx, owner.ID, "summary", q)
	if err != nil || empty.Count != 0 || len(empty.Categories) != 0 {
		t.Fatal("foreign category data exposed", err)
	}
	// Historical corrupt links must not expose another owner's category name.
	if _, err := auth.Pool.Exec(ctx, `INSERT INTO expenses(user_id,category_id,amount,currency,description,expense_date) VALUES($1,$2,5,'LAK','Legacy record','2026-09-01T00:00:00Z')`, owner.ID, foreign.ID); err != nil {
		t.Fatal(err)
	}
	legacy, err := reports.Get(ctx, owner.ID, "summary", map[string]string{"start_date": "2026-09-01", "end_date": "2026-09-01"})
	if err != nil || legacy.Count != 1 || legacy.Categories[0].Available || legacy.Categories[0].Name != "" {
		t.Fatal("private category name leaked", err, legacy.Categories)
	}
	if _, err := (&UserRepository{Pool: auth.Pool}).RequestDeletion(ctx, owner.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := reports.Get(ctx, owner.ID, "daily", q); !errors.Is(err, models.ErrUnauthorized) {
		t.Fatal("inactive account accessed reports", err)
	}
}
