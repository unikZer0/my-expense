package handlers

import (
	"myexpense/backend/internal/services"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPlanRoutesRequireAccountAndFrontendOrigin(t *testing.T) {
	e := New("MyExpense", "https://app.example")
	h := &AuthHandler{Service: &services.AuthService{}, Plans: &services.PlanService{}, Income: &services.IncomeService{}, FrontendURL: "https://app.example"}
	h.Register(e)
	for _, path := range []string{"/api/v1/budgets", "/api/v1/incomes", "/api/v1/recurring-expenses", "/api/v1/budgets/00000000-0000-0000-0000-000000000001/progress"} {
		r := httptest.NewRequest("GET", path, nil)
		w := httptest.NewRecorder()
		e.ServeHTTP(w, r)
		if w.Code != 401 {
			t.Fatalf("%s unauthenticated status %d", path, w.Code)
		}
	}
	for _, method := range []string{"POST", "PATCH", "DELETE"} {
		for _, base := range []string{"/api/v1/budgets", "/api/v1/incomes", "/api/v1/recurring-expenses"} {
			path := base
			if method != "POST" {
				path += "/00000000-0000-0000-0000-000000000001"
			}
			r := httptest.NewRequest(method, path, strings.NewReader(`{}`))
			r.Header.Set("Origin", "https://untrusted.example")
			r.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			e.ServeHTTP(w, r)
			if w.Code != 403 {
				t.Fatalf("%s %s allowed wrong Origin: %d", method, path, w.Code)
			}
		}
	}
}
func TestPlanPatchRejectsBrowserSuppliedOwner(t *testing.T) {
	e := New("MyExpense", "https://app.example")
	h := &AuthHandler{}
	r := httptest.NewRequest("POST", "/", strings.NewReader(`{"user_id":"foreign-owner","name":"Budget"}`))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	c := e.NewContext(r, w)
	if err := h.plansSave(c, "budget"); err != nil {
		t.Fatal(err)
	}
	if w.Code != 400 {
		t.Fatalf("unexpected field accepted: %d", w.Code)
	}
}
