package handlers

import (
	"context"
	"myexpense/backend/internal/models"
	"myexpense/backend/internal/services"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type settingsHandlerRepo struct {
	called bool
	owner  string
}

func (r *settingsHandlerRepo) Get(_ context.Context, id string) (models.UserSettings, error) {
	r.called = true
	r.owner = id
	return models.UserSettings{Currency: "THB", Timezone: "Asia/Bangkok", Language: "en", DateFormat: "DD/MM/YYYY"}, nil
}
func (r *settingsHandlerRepo) Update(_ context.Context, id string, patch models.SettingsPatch) (models.UserSettings, error) {
	return r.Get(context.Background(), id)
}
func TestSettingsEndpointsEnforceOwnershipAndValidation(t *testing.T) {
	for _, test := range []struct {
		name, method, body, origin, token string
		status                            int
		called                            bool
	}{
		{"current settings", http.MethodGet, "", "", "valid-token", 200, true},
		{"anonymous read", http.MethodGet, "", "", "", 401, false},
		{"partial update", http.MethodPatch, `{"currency":"USD"}`, "http://localhost:8080", "valid-token", 200, true},
		{"anonymous write", http.MethodPatch, `{"currency":"USD"}`, "http://localhost:8080", "", 401, false},
		{"cross-origin write", http.MethodPatch, `{"currency":"USD"}`, "https://attacker.example", "valid-token", 403, false},
		{"foreign user", http.MethodPatch, `{"user_id":"other","language":"th"}`, "http://localhost:8080", "valid-token", 400, false},
		{"empty patch", http.MethodPatch, `{}`, "http://localhost:8080", "valid-token", 400, false},
		{"invalid timezone", http.MethodPatch, `{"timezone":"Local"}`, "http://localhost:8080", "valid-token", 400, false},
		{"invalid currency", http.MethodPatch, `{"currency":"ABC"}`, "http://localhost:8080", "valid-token", 400, false},
		{"unknown field", http.MethodPatch, `{"convert_history":true}`, "http://localhost:8080", "valid-token", 400, false},
		{"trailing JSON", http.MethodPatch, `{"language":"th"} {}`, "http://localhost:8080", "valid-token", 400, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			repo := &settingsHandlerRepo{}
			e := New("test", "http://localhost:8080")
			(&AuthHandler{Service: &services.AuthService{Repo: &userHandlerAuthRepo{}, Store: &userHandlerStore{}}, Settings: &services.SettingsService{Repo: repo}, FrontendURL: "http://localhost:8080"}).Register(e)
			request := httptest.NewRequest(test.method, "/api/v1/settings", strings.NewReader(test.body))
			request.Header.Set("Origin", test.origin)
			request.Header.Set("Content-Type", "application/json")
			if test.token != "" {
				request.Header.Set("Authorization", "Bearer "+test.token)
			}
			response := httptest.NewRecorder()
			e.ServeHTTP(response, request)
			if response.Code != test.status || repo.called != test.called {
				t.Fatalf("unexpected response: %d %s", response.Code, response.Body.String())
			}
			if repo.called && repo.owner != "current-user" {
				t.Fatal("wrong account settings accessed")
			}
		})
	}
}
