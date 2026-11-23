package handlers

import (
	"context"
	"errors"
	"myexpense/backend/internal/models"
	"myexpense/backend/internal/services"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type userHandlerRepo struct {
	userID string
	called bool
	fail   bool
}

func (r *userHandlerRepo) UpdateProfile(_ context.Context, id string, patch models.ProfilePatch) (models.User, error) {
	r.called = true
	r.userID = id
	if r.fail {
		return models.User{}, errors.New("internal database details")
	}
	return models.User{ID: id, DisplayName: *patch.DisplayName, Status: "active"}, nil
}
func (r *userHandlerRepo) RequestDeletion(_ context.Context, id string) (models.AccountDeletion, error) {
	r.called = true
	r.userID = id
	if r.fail {
		return models.AccountDeletion{}, errors.New("internal database details")
	}
	return models.AccountDeletion{UserID: id, Status: "pending_deletion", RequestedAt: time.Now()}, nil
}

type userHandlerAuthRepo struct{ services.AuthRepository }

func (r *userHandlerAuthRepo) ActiveSession(context.Context, string) (models.Session, error) {
	return models.Session{ID: "session", UserID: "current-user"}, nil
}

type userHandlerStore struct{ services.AuthStore }

func (s *userHandlerStore) Get(_ context.Context, key string, out any) error {
	if key != "auth:access:"+services.TokenHash("valid-token") {
		return models.ErrUnauthorized
	}
	access := out.(*models.AccessSession)
	access.SessionID = "session"
	access.UserID = "current-user"
	return nil
}

func TestUserMutationsValidateBodyOriginAndOwner(t *testing.T) {
	for _, test := range []struct {
		name, method, body, origin, token string
		status                            int
		called                            bool
	}{
		{"valid profile", http.MethodPatch, `{"display_name":"Updated"}`, "http://localhost:8080", "valid-token", 200, true},
		{"anonymous", http.MethodPatch, `{"display_name":"Updated"}`, "http://localhost:8080", "", 401, false},
		{"cross origin", http.MethodPatch, `{"display_name":"Updated"}`, "https://attacker.example", "valid-token", 403, false},
		{"foreign owner", http.MethodPatch, `{"user_id":"another-user","display_name":"Updated"}`, "http://localhost:8080", "valid-token", 400, false},
		{"provider email", http.MethodPatch, `{"email":"attacker@example.com"}`, "http://localhost:8080", "valid-token", 400, false},
		{"status mutation", http.MethodPatch, `{"status":"active"}`, "http://localhost:8080", "valid-token", 400, false},
		{"invalid JSON", http.MethodPatch, `{"display_name":`, "http://localhost:8080", "valid-token", 400, false},
		{"trailing JSON", http.MethodPatch, `{"display_name":"Updated"} {}`, "http://localhost:8080", "valid-token", 400, false},
		{"empty patch", http.MethodPatch, `{}`, "http://localhost:8080", "valid-token", 400, false},
		{"unsafe avatar", http.MethodPatch, `{"avatar_url":"javascript:alert(1)"}`, "http://localhost:8080", "valid-token", 400, false},
		{"unconfirmed delete", http.MethodDelete, `{"confirmation":"delete"}`, "http://localhost:8080", "valid-token", 400, false},
		{"confirmed delete", http.MethodDelete, `{"confirmation":"DELETE"}`, "http://localhost:8080", "valid-token", 202, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			repo := &userHandlerRepo{}
			e := New("test", "http://localhost:8080")
			h := &AuthHandler{Service: &services.AuthService{Repo: &userHandlerAuthRepo{}, Store: &userHandlerStore{}}, Users: &services.UserService{Repo: repo}, FrontendURL: "http://localhost:8080"}
			h.Register(e)
			request := httptest.NewRequest(test.method, "/api/v1/users/me", strings.NewReader(test.body))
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
			if repo.called && repo.userID != "current-user" {
				t.Fatal("request was not scoped to authenticated owner")
			}
			if test.method == http.MethodDelete && test.status == 202 {
				cleared := false
				for _, cookie := range response.Result().Cookies() {
					if cookie.Name == refreshCookie && cookie.MaxAge < 0 {
						cleared = true
					}
				}
				if !cleared {
					t.Fatal("refresh cookie not cleared after deletion request")
				}
			}
		})
	}
}
func TestDeletionFailureDoesNotClaimSuccessOrClearCookie(t *testing.T) {
	e := New("test", "http://localhost:8080")
	h := &AuthHandler{Service: &services.AuthService{Repo: &userHandlerAuthRepo{}, Store: &userHandlerStore{}}, Users: &services.UserService{Repo: &userHandlerRepo{fail: true}}, FrontendURL: "http://localhost:8080"}
	h.Register(e)
	request := httptest.NewRequest(http.MethodDelete, "/api/v1/users/me", strings.NewReader(`{"confirmation":"DELETE"}`))
	request.Header.Set("Origin", "http://localhost:8080")
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer valid-token")
	response := httptest.NewRecorder()
	e.ServeHTTP(response, request)
	if response.Code != http.StatusServiceUnavailable || response.Header().Get("Set-Cookie") != "" || strings.Contains(response.Body.String(), "internal database details") {
		t.Fatal("unsafe deletion failure response")
	}
}
