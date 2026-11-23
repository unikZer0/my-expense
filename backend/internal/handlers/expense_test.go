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

type expenseHandlerRepo struct {
	called bool
	owner  string
	err    error
}

func (r *expenseHandlerRepo) List(_ context.Context, owner string, f models.ExpenseFilter) (models.ExpenseList, error) {
	r.called = true
	r.owner = owner
	return models.ExpenseList{Items: []models.Expense{}, Page: f.Page, Limit: f.Limit}, r.err
}
func (r *expenseHandlerRepo) Get(_ context.Context, owner, id string) (models.Expense, error) {
	r.called = true
	r.owner = owner
	return models.Expense{ID: id}, r.err
}
func (r *expenseHandlerRepo) Save(ctx context.Context, owner, id string, p models.ExpensePatch) (models.Expense, error) {
	return r.Get(ctx, owner, id)
}
func (r *expenseHandlerRepo) Delete(ctx context.Context, owner, id string) error {
	r.Get(ctx, owner, id)
	return r.err
}
func TestExpenseEndpoints(t *testing.T) {
	const id = "12345678-1234-1234-1234-123456789abc"
	const body = `{"amount":"120.5001","currency":"LAK","description":"Lunch","category_id":"` + id + `","expense_date":"2026-11-05T12:30:00+07:00"}`
	for _, test := range []struct {
		name, method, path, body, token, origin string
		err                                     error
		status                                  int
		called                                  bool
	}{
		{"list", "GET", "", "", "valid-token", "", nil, 200, true},
		{"anonymous", "GET", "", "", "", "", nil, 401, false},
		{"create", "POST", "", body, "valid-token", "http://localhost:8080", nil, 201, true},
		{"origin", "POST", "", body, "valid-token", "https://evil.example", nil, 403, false},
		{"get", "GET", "/" + id, "", "valid-token", "", nil, 200, true},
		{"patch notes", "PATCH", "/" + id, `{"notes":""}`, "valid-token", "http://localhost:8080", nil, 200, true},
		{"delete", "DELETE", "/" + id, "", "valid-token", "http://localhost:8080", nil, 200, true},
		{"owner injection", "PATCH", "/" + id, `{"user_id":"foreign","amount":"10"}`, "valid-token", "http://localhost:8080", nil, 400, false},
		{"empty patch", "PATCH", "/" + id, `{}`, "valid-token", "http://localhost:8080", nil, 400, false},
		{"null body", "POST", "", `null`, "valid-token", "http://localhost:8080", nil, 400, false},
		{"zero", "PATCH", "/" + id, `{"amount":"0"}`, "valid-token", "http://localhost:8080", nil, 400, false},
		{"negative", "PATCH", "/" + id, `{"amount":"-1"}`, "valid-token", "http://localhost:8080", nil, 400, false},
		{"precision", "PATCH", "/" + id, `{"amount":"1.12345"}`, "valid-token", "http://localhost:8080", nil, 400, false},
		{"overflow", "PATCH", "/" + id, `{"amount":"10000000000000000"}`, "valid-token", "http://localhost:8080", nil, 400, false},
		{"number instead of decimal string", "PATCH", "/" + id, `{"amount":1.2}`, "valid-token", "http://localhost:8080", nil, 400, false},
		{"invalid currency", "PATCH", "/" + id, `{"currency":"ZZZ"}`, "valid-token", "http://localhost:8080", nil, 400, false},
		{"empty description", "PATCH", "/" + id, `{"description":" "}`, "valid-token", "http://localhost:8080", nil, 400, false},
		{"invalid category", "PATCH", "/" + id, `{"category_id":"bad"}`, "valid-token", "http://localhost:8080", nil, 400, false},
		{"invalid date", "PATCH", "/" + id, `{"expense_date":"2026-02-30T12:30:00Z"}`, "valid-token", "http://localhost:8080", nil, 400, false},
		{"timezone missing", "PATCH", "/" + id, `{"expense_date":"2026-11-05T12:30:00"}`, "valid-token", "http://localhost:8080", nil, 400, false},
		{"trailing JSON", "POST", "", body + `{}`, "valid-token", "http://localhost:8080", nil, 400, false},
		{"invalid id", "GET", "/bad", "", "valid-token", "", nil, 404, false},
		{"page", "GET", "?page=0", "", "valid-token", "", nil, 400, false},
		{"limit", "GET", "?limit=101", "", "valid-token", "", nil, 400, false},
		{"injection", "GET", "?sort_by=amount;DROP+TABLE+expenses", "", "valid-token", "", nil, 400, false},
		{"order", "GET", "?sort_order=wat", "", "valid-token", "", nil, 400, false},
		{"unknown filter", "GET", "?user_id=foreign", "", "valid-token", "", nil, 400, false},
		{"duplicate filter", "GET", "?page=1&page=2", "", "valid-token", "", nil, 400, false},
		{"amount range", "GET", "?min_amount=2&max_amount=1", "", "valid-token", "", nil, 400, false},
		{"date range", "GET", "?start_date=2026-11-06&end_date=2026-11-05", "", "valid-token", "", nil, 400, false},
		{"foreign category", "PATCH", "/" + id, `{"category_id":"` + id + `"}`, "valid-token", "http://localhost:8080", models.ErrExpenseCategory, 400, true},
		{"not found", "GET", "/" + id, "", "valid-token", "", models.ErrExpenseNotFound, 404, true},
		{"internal", "GET", "", "", "valid-token", "", errors.New("private SQL details"), 503, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			repo := &expenseHandlerRepo{err: test.err}
			e := New("test", "http://localhost:8080")
			(&AuthHandler{Service: &services.AuthService{Repo: &userHandlerAuthRepo{}, Store: &userHandlerStore{}}, Expenses: &services.ExpenseService{Repo: repo, Settings: &services.SettingsService{Repo: &settingsHandlerRepo{}}}, FrontendURL: "http://localhost:8080"}).Register(e)
			req := httptest.NewRequest(test.method, "/api/v1/expenses"+test.path, strings.NewReader(test.body))
			req.Header.Set("Origin", test.origin)
			req.Header.Set("Content-Type", "application/json")
			if test.token != "" {
				req.Header.Set("Authorization", "Bearer "+test.token)
			}
			res := httptest.NewRecorder()
			e.ServeHTTP(res, req)
			if res.Code != test.status || repo.called != test.called {
				t.Fatalf("%d %s", res.Code, res.Body.String())
			}
			if repo.called && repo.owner != "current-user" {
				t.Fatal("wrong owner")
			}
			if strings.Contains(res.Body.String(), "private SQL details") {
				t.Fatal("leaked error")
			}
		})
	}
}
