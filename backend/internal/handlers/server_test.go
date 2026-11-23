package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealth(t *testing.T) {
	e := New("MyExpense", "http://localhost:5173")
	r := httptest.NewRecorder()
	e.ServeHTTP(r, httptest.NewRequest(http.MethodGet, "/api/v1/health", nil))
	var body Response
	if err := json.Unmarshal(r.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if r.Code != http.StatusOK || !body.Success || body.Errors != nil {
		t.Fatalf("unexpected response: %s", r.Body.String())
	}
}

func TestNotFoundEnvelope(t *testing.T) {
	r := httptest.NewRecorder()
	New("MyExpense", "http://localhost:5173").ServeHTTP(r, httptest.NewRequest(http.MethodGet, "/api/v1/expenses", nil))
	var body Response
	if err := json.Unmarshal(r.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if r.Code != http.StatusNotFound || body.Success || body.Errors == nil {
		t.Fatalf("unexpected response: %s", r.Body.String())
	}
}
