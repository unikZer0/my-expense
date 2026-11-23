package repositories

import (
	"context"
	"errors"
	"myexpense/backend/internal/models"
	"myexpense/backend/internal/services"
	"sync"
	"testing"
)

func TestIntegrationSettingsPersistenceAndHistoricalCurrency(t *testing.T) {
	auth := integrationRepository(t)
	repo := &SettingsRepository{Pool: auth.Pool}
	ctx := context.Background()
	user, err := auth.ResolveIdentity(ctx, models.Identity{Provider: "google", Subject: "settings-owner", Name: "Owner"}, "")
	if err != nil {
		t.Fatal(err)
	}
	other, err := auth.ResolveIdentity(ctx, models.Identity{Provider: "line", Subject: "settings-other", Name: "Other"}, "")
	if err != nil {
		t.Fatal(err)
	}
	defaults, err := repo.Get(ctx, user.ID)
	if err != nil || defaults.Currency != "THB" || defaults.Timezone != "Asia/Bangkok" || defaults.Language != "en" || defaults.DateFormat != "DD/MM/YYYY" {
		t.Fatal("wrong initial defaults")
	}
	var expenseID, originalAmount string
	err = auth.Pool.QueryRow(ctx, "INSERT INTO expenses(user_id,category_id,amount,currency,description,expense_date) SELECT $1,id,120.50,'THB','Historical amount',now() FROM categories WHERE name='Food' AND user_id IS NULL RETURNING id::text,amount::text", user.ID).Scan(&expenseID, &originalAmount)
	if err != nil {
		t.Fatal(err)
	}
	currency, timezone, language, format := "USD", "America/New_York", "th", "YYYY-MM-DD"
	updated, err := repo.Update(ctx, user.ID, models.SettingsPatch{Currency: &currency, Timezone: &timezone, Language: &language, DateFormat: &format})
	if err != nil {
		t.Fatal(err)
	}
	saved, err := repo.Get(ctx, user.ID)
	if err != nil || saved != updated || saved.Currency != currency || saved.Timezone != timezone || saved.Language != language || saved.DateFormat != format {
		t.Fatal("settings did not persist")
	}
	laoLanguage := " LO "
	if _, err := (&services.SettingsService{Repo: repo}).Update(ctx, user.ID, models.SettingsPatch{Language: &laoLanguage}); err != nil {
		t.Fatal(err)
	}
	saved, err = repo.Get(ctx, user.ID)
	if err != nil || saved.Language != "lo" || saved.Currency != currency || saved.Timezone != timezone || saved.DateFormat != format {
		t.Fatal("Lao preference did not persist independently", err)
	}
	otherSettings, err := repo.Get(ctx, other.ID)
	if err != nil || otherSettings != defaults {
		t.Fatal("another user's preferences changed")
	}
	var amount, expenseCurrency string
	if err := auth.Pool.QueryRow(ctx, "SELECT amount::text,currency FROM expenses WHERE id=$1", expenseID).Scan(&amount, &expenseCurrency); err != nil || amount != originalAmount || expenseCurrency != "THB" {
		t.Fatal("historical transaction rewritten")
	}
	if _, err := auth.Pool.Exec(ctx, "DELETE FROM user_settings WHERE user_id=$1", other.ID); err != nil {
		t.Fatal(err)
	}
	repaired, err := repo.Get(ctx, other.ID)
	if err != nil || repaired != defaults {
		t.Fatal("missing settings were not initialized")
	}
	if _, err := (&UserRepository{Pool: auth.Pool}).RequestDeletion(ctx, user.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Get(ctx, user.ID); !errors.Is(err, models.ErrUnauthorized) {
		t.Fatal("pending account can read settings")
	}
	if _, err := repo.Update(ctx, user.ID, models.SettingsPatch{Language: &language}); !errors.Is(err, models.ErrUnauthorized) {
		t.Fatal("pending account can update settings")
	}
}

func TestIntegrationConcurrentPartialSettingsUpdates(t *testing.T) {
	auth := integrationRepository(t)
	repo := &SettingsRepository{Pool: auth.Pool}
	ctx := context.Background()
	user, err := auth.ResolveIdentity(ctx, models.Identity{Provider: "google", Subject: "concurrent-settings", Name: "Concurrent"}, "")
	if err != nil {
		t.Fatal(err)
	}
	currency, language := "EUR", "th"
	patches := []models.SettingsPatch{{Currency: &currency}, {Language: &language}}
	var wg sync.WaitGroup
	for _, patch := range patches {
		wg.Add(1)
		go func(patch models.SettingsPatch) {
			defer wg.Done()
			if _, err := repo.Update(ctx, user.ID, patch); err != nil {
				t.Error(err)
			}
		}(patch)
	}
	wg.Wait()
	saved, err := repo.Get(ctx, user.ID)
	if err != nil || saved.Currency != "EUR" || saved.Language != "th" || saved.Timezone != "Asia/Bangkok" || saved.DateFormat != "DD/MM/YYYY" {
		t.Fatal("disjoint updates lost a value or rewrote unspecified settings")
	}
}
