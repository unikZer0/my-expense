package services

import (
	"context"
	"errors"
	"myexpense/backend/internal/models"
	"testing"
)

type fakeSettingsRepository struct {
	called bool
	owner  string
	patch  models.SettingsPatch
}

func (r *fakeSettingsRepository) Get(_ context.Context, id string) (models.UserSettings, error) {
	r.called = true
	r.owner = id
	return models.UserSettings{Currency: "THB", Timezone: "Asia/Bangkok", Language: "en", DateFormat: "DD/MM/YYYY"}, nil
}
func (r *fakeSettingsRepository) Update(_ context.Context, id string, patch models.SettingsPatch) (models.UserSettings, error) {
	r.called = true
	r.owner = id
	r.patch = patch
	return models.UserSettings{}, nil
}
func TestSettingsValidationAndNormalization(t *testing.T) {
	for _, test := range []struct {
		name  string
		patch models.SettingsPatch
		valid bool
	}{
		{"currency normalization", models.SettingsPatch{Currency: stringPointer(" usd ")}, true},
		{"Lao kip normalization", models.SettingsPatch{Currency: stringPointer(" lak ")}, true},
		{"unsupported currency", models.SettingsPatch{Currency: stringPointer("ABC")}, false},
		{"empty currency", models.SettingsPatch{Currency: stringPointer("")}, false},
		{"IANA timezone", models.SettingsPatch{Timezone: stringPointer(" America/New_York ")}, true},
		{"UTC timezone", models.SettingsPatch{Timezone: stringPointer("UTC")}, true},
		{"invalid timezone", models.SettingsPatch{Timezone: stringPointer("Mars/Olympus")}, false},
		{"machine timezone", models.SettingsPatch{Timezone: stringPointer("Local")}, false},
		{"empty timezone", models.SettingsPatch{Timezone: stringPointer("")}, false},
		{"language normalization", models.SettingsPatch{Language: stringPointer(" TH ")}, true},
		{"Lao language", models.SettingsPatch{Language: stringPointer(" LO ")}, true},
		{"unsupported language", models.SettingsPatch{Language: stringPointer("fr")}, false},
		{"date format", models.SettingsPatch{DateFormat: stringPointer("YYYY-MM-DD")}, true},
		{"invalid format", models.SettingsPatch{DateFormat: stringPointer("DD-MM-YY")}, false},
		{"empty patch", models.SettingsPatch{}, false},
		{"one invalid field rejects all", models.SettingsPatch{Currency: stringPointer("USD"), Language: stringPointer("invalid")}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			repo := &fakeSettingsRepository{}
			_, err := (&SettingsService{Repo: repo}).Update(context.Background(), "current-user", test.patch)
			if (err == nil) != test.valid || repo.called != test.valid {
				t.Fatalf("unexpected validation result: %v", err)
			}
			if !test.valid {
				var validation *models.ValidationError
				if !errors.As(err, &validation) || len(validation.Fields) == 0 {
					t.Fatal("missing field errors")
				}
			} else if repo.owner != "current-user" {
				t.Fatal("wrong owner")
			}
			if test.name == "currency normalization" && *repo.patch.Currency != "USD" {
				t.Fatal("currency not normalized")
			}
			if test.name == "Lao kip normalization" && *repo.patch.Currency != "LAK" {
				t.Fatal("Lao kip not normalized")
			}
			if test.name == "language normalization" && *repo.patch.Language != "th" {
				t.Fatal("language not normalized")
			}
			if test.name == "Lao language" && *repo.patch.Language != "lo" {
				t.Fatal("Lao language not normalized")
			}
		})
	}
}
func TestSettingsRequireInternalUser(t *testing.T) {
	repo := &fakeSettingsRepository{}
	service := &SettingsService{Repo: repo}
	if _, err := service.Get(context.Background(), ""); !errors.Is(err, models.ErrUnauthorized) || repo.called {
		t.Fatal("anonymous settings read accepted")
	}
	if _, err := service.Update(context.Background(), "", models.SettingsPatch{Language: stringPointer("en")}); !errors.Is(err, models.ErrUnauthorized) || repo.called {
		t.Fatal("anonymous settings write accepted")
	}
}
