package handlers

import (
	"context"
	"errors"
	"myexpense/backend/internal/models"
	"myexpense/backend/internal/services"
	"net/http/httptest"
	"strings"
	"testing"
)

type reportHandlerRepo struct {
	called        bool
	owner, period string
	filter        models.ReportFilter
	err           error
}

func (r *reportHandlerRepo) Query(_ context.Context, owner string, f models.ReportFilter) (models.Report, error) {
	r.called = true
	r.owner = owner
	r.period = f.Period
	r.filter = f
	return models.Report{Period: f.Period, Currency: f.Currency, Timezone: f.Timezone, Total: "0.0000", Rows: []models.ReportRow{}, Categories: []models.ReportCategory{}}, r.err
}
func TestReportEndpointsValidationAndOwnership(t *testing.T) {
	for _, test := range []struct {
		name, path, token string
		err               error
		status            int
		called            bool
	}{
		{"daily", "daily", "valid-token", nil, 200, true}, {"weekly", "weekly", "valid-token", nil, 200, true}, {"monthly", "monthly", "valid-token", nil, 200, true}, {"summary", "summary", "valid-token", nil, 200, true},
		{"anonymous", "daily", "", nil, 401, false}, {"unknown period", "yearly", "valid-token", nil, 404, false},
		{"range reversed", "daily?start_date=2026-11-02&end_date=2026-11-01", "valid-token", nil, 400, false},
		{"invalid day", "daily?start_date=2026-02-30", "valid-token", nil, 400, false},
		{"daily too long", "daily?start_date=2024-01-01&end_date=2025-01-01", "valid-token", nil, 400, false},
		{"monthly too long", "monthly?start_date=2000-01-01&end_date=2026-01-01", "valid-token", nil, 400, false},
		{"invalid category", "daily?category_id=bad", "valid-token", nil, 400, false},
		{"currency", "daily?currency=XYZ", "valid-token", nil, 400, false},
		{"unsupported owner", "daily?user_id=foreign", "valid-token", nil, 400, false},
		{"unsupported sort", "daily?sort_by=amount", "valid-token", nil, 400, false},
		{"duplicate", "daily?currency=THB&currency=LAK", "valid-token", nil, 400, false},
		{"malformed", "daily?currency=LAK;DROP+TABLE+expenses", "valid-token", nil, 400, false},
		{"leap year", "daily?start_date=2024-01-01&end_date=2024-12-31&currency=lak", "valid-token", nil, 200, true},
		{"private error", "daily", "valid-token", errors.New("private SQL and connection details"), 503, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			repo := &reportHandlerRepo{err: test.err}
			e := New("test", "http://localhost:8080")
			(&AuthHandler{Service: &services.AuthService{Repo: &userHandlerAuthRepo{}, Store: &userHandlerStore{}}, Reports: &services.ReportService{Repo: repo, Settings: &services.SettingsService{Repo: &settingsHandlerRepo{}}}, FrontendURL: "http://localhost:8080"}).Register(e)
			request := httptest.NewRequest("GET", "/api/v1/reports/"+test.path, nil)
			if test.token != "" {
				request.Header.Set("Authorization", "Bearer "+test.token)
			}
			response := httptest.NewRecorder()
			e.ServeHTTP(response, request)
			if response.Code != test.status || repo.called != test.called {
				t.Fatalf("%d %s", response.Code, response.Body.String())
			}
			if repo.called && repo.owner != "current-user" {
				t.Fatal("wrong report owner")
			}
			if strings.Contains(response.Body.String(), "private SQL") {
				t.Fatal("private error leaked")
			}
			if test.name == "leap year" && repo.filter.Currency != "LAK" {
				t.Fatal("currency not normalized")
			}
			if repo.called && repo.period != strings.Split(test.path, "?")[0] {
				t.Fatal("wrong period registered")
			}
		})
	}
}
