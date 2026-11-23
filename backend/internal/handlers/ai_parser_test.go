package handlers

import (
	"context"
	"errors"
	"myexpense/backend/internal/models"
	"myexpense/backend/internal/services"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type parserHandlerProvider struct{ calls int }

func (p *parserHandlerProvider) ChatCompletion(context.Context, services.ChatRequest) (*services.ChatResponse, error) {
	p.calls++
	return &services.ChatResponse{Content: `{"expenses":[{"description":"Lunch","amount":"10","currency":"LAK","suggested_category":null,"expense_date":"2026-11-05","notes":null}]}`}, nil
}

type parserHandlerDrafts struct {
	created, confirmed int
	owner              string
	err                error
	expired, consumed  bool
}

func (r *parserHandlerDrafts) Create(_ context.Context, owner, timezone string, rows []models.ParsedExpense) (models.AIDraft, error) {
	r.created++
	r.owner = owner
	return models.AIDraft{ID: "12345678-1234-1234-1234-123456789abc", Expenses: rows, Timezone: timezone, ExpiresAt: time.Now().Add(10 * time.Minute), RequiresConfirmation: true}, r.err
}
func (r *parserHandlerDrafts) Get(_ context.Context, owner, id string) (models.AIDraft, error) {
	r.owner = owner
	draft := models.AIDraft{ID: id, Timezone: "Asia/Bangkok", ExpiresAt: time.Now().Add(10 * time.Minute), Expenses: []models.ParsedExpense{{}}}
	if r.expired {
		draft.ExpiresAt = time.Now().Add(-time.Minute)
	}
	if r.consumed {
		now := time.Now()
		draft.ConfirmedAt = &now
	}
	return draft, r.err
}
func (r *parserHandlerDrafts) Confirm(_ context.Context, owner, id string, rows []models.ExpensePatch) ([]models.Expense, error) {
	r.confirmed++
	r.owner = owner
	return []models.Expense{{ID: id, Amount: *rows[0].Amount}}, r.err
}
func TestAIParserEndpoints(t *testing.T) {
	const valid = `{"draft_id":"12345678-1234-1234-1234-123456789abc","expenses":[{"description":"Reviewed","amount":"120.0001","currency":"LAK","category_id":"12345678-1234-1234-1234-123456789abc","expense_date":"2026-11-05"}]}`
	for _, test := range []struct {
		name, path, body, token, origin string
		err                             error
		expired, consumed               bool
		status, created, confirmed      int
	}{
		{name: "parse", path: "parse", body: `{"message":"Lunch 10 LAK","source":"web"}`, token: "valid-token", origin: "http://localhost:8080", status: 200, created: 1},
		{name: "anonymous", path: "parse", body: `{"message":"Lunch 10"}`, origin: "http://localhost:8080", status: 401},
		{name: "foreign origin", path: "parse", body: `{"message":"Lunch 10"}`, token: "valid-token", origin: "https://evil.example", status: 403},
		{name: "empty message", path: "parse", body: `{"message":" "}`, token: "valid-token", origin: "http://localhost:8080", status: 400},
		{name: "extra owner", path: "parse", body: `{"message":"Lunch 10","user_id":"foreign"}`, token: "valid-token", origin: "http://localhost:8080", status: 400},
		{name: "confirm", path: "confirm", body: valid, token: "valid-token", origin: "http://localhost:8080", status: 201, confirmed: 1},
		{name: "anonymous confirm", path: "confirm", body: valid, origin: "http://localhost:8080", status: 401},
		{name: "bad draft ID", path: "confirm", body: strings.Replace(valid, "12345678-1234-1234-1234-123456789abc", "bad", 1), token: "valid-token", origin: "http://localhost:8080", status: 404},
		{name: "invalid amount", path: "confirm", body: strings.Replace(valid, "120.0001", "0", 1), token: "valid-token", origin: "http://localhost:8080", status: 400},
		{name: "foreign fields", path: "confirm", body: strings.Replace(valid, `"description":"Reviewed"`, `"user_id":"foreign","description":"Reviewed"`, 1), token: "valid-token", origin: "http://localhost:8080", status: 400},
		{name: "expired", path: "confirm", body: valid, token: "valid-token", origin: "http://localhost:8080", expired: true, status: 410},
		{name: "consumed", path: "confirm", body: valid, token: "valid-token", origin: "http://localhost:8080", consumed: true, status: 409},
		{name: "not found", path: "confirm", body: valid, token: "valid-token", origin: "http://localhost:8080", err: models.ErrAIDraftNotFound, status: 404},
		{name: "private error", path: "confirm", body: valid, token: "valid-token", origin: "http://localhost:8080", err: errors.New("private SQL and API key"), status: 503},
	} {
		t.Run(test.name, func(t *testing.T) {
			repo := &parserHandlerDrafts{err: test.err, expired: test.expired, consumed: test.consumed}
			provider := &parserHandlerProvider{}
			settings := &services.SettingsService{Repo: &settingsHandlerRepo{}}
			parser := &services.AIParserService{Provider: provider, Drafts: repo, Settings: settings, Categories: &services.CategoryService{Repo: &categoryHandlerRepo{}}, Expenses: &services.ExpenseService{Settings: settings}}
			e := New("test", "http://localhost:8080")
			(&AuthHandler{Service: &services.AuthService{Repo: &userHandlerAuthRepo{}, Store: &userHandlerStore{}}, AIParser: parser, FrontendURL: "http://localhost:8080"}).Register(e)
			req := httptest.NewRequest("POST", "/api/v1/ai/"+test.path, strings.NewReader(test.body))
			req.Header.Set("Origin", test.origin)
			req.Header.Set("Content-Type", "application/json")
			if test.token != "" {
				req.Header.Set("Authorization", "Bearer "+test.token)
			}
			result := httptest.NewRecorder()
			e.ServeHTTP(result, req)
			if result.Code != test.status || repo.created != test.created || repo.confirmed != test.confirmed {
				t.Fatalf("%d %s create=%d confirm=%d", result.Code, result.Body.String(), repo.created, repo.confirmed)
			}
			if repo.owner != "" && repo.owner != "current-user" {
				t.Fatal("wrong draft owner")
			}
			if strings.Contains(result.Body.String(), "private SQL") {
				t.Fatal("private details leaked")
			}
			if test.path == "parse" && repo.confirmed != 0 {
				t.Fatal("parse wrote expense records")
			}
		})
	}
}
