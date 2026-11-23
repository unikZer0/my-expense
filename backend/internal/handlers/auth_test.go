package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"myexpense/backend/internal/services"
)

func TestAuthCookieMutationsRequireFrontendOrigin(t *testing.T) {
	e := New("MyExpense", "https://app.example")
	h := &AuthHandler{Service: &services.AuthService{Providers: map[string]services.IdentityProvider{}}, FrontendURL: "https://app.example", SecureCookies: true}
	h.Register(e)
	for _, path := range []string{"/api/v1/auth/refresh", "/api/v1/auth/logout", "/api/v1/auth/oauth/exchange", "/api/v1/users/me/oauth-accounts/google/authorize"} {
		request := httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{"code":"attacker"}`))
		request.Header.Set("Origin", "https://attacker.example")
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		e.ServeHTTP(response, request)
		if response.Code != http.StatusForbidden {
			t.Fatalf("%s accepted cross-origin mutation: %d", path, response.Code)
		}
	}
}
func TestProtectedAuthEndpointsRequireBearer(t *testing.T) {
	e := New("MyExpense", "http://localhost:8080")
	(&AuthHandler{Service: &services.AuthService{}, FrontendURL: "http://localhost:8080"}).Register(e)
	for _, path := range []string{"/api/v1/auth/me", "/api/v1/users/me", "/api/v1/users/me/oauth-accounts"} {
		response := httptest.NewRecorder()
		e.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if response.Code != http.StatusUnauthorized || strings.Contains(response.Body.String(), "Internal") {
			t.Fatalf("unprotected route %s", path)
		}
	}
}
func TestAuthCookiesHaveRequiredAttributes(t *testing.T) {
	for _, secure := range []bool{false, true} {
		e := New("test", "http://localhost:8080")
		response := httptest.NewRecorder()
		c := e.NewContext(httptest.NewRequest(http.MethodGet, "/", nil), response)
		h := &AuthHandler{SecureCookies: secure}
		h.setCookie(c, refreshCookie, "opaque-refresh", services.RefreshLifetime)
		cookies := response.Result().Cookies()
		if len(cookies) != 1 || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteLaxMode || cookies[0].Secure != secure || cookies[0].Domain != "" || cookies[0].MaxAge != 2592000 {
			t.Fatal("invalid session cookie attributes")
		}
	}
}
func TestUnsupportedProviderIsControlledRedirect(t *testing.T) {
	e := New("MyExpense", "http://localhost:8080")
	(&AuthHandler{Service: &services.AuthService{Providers: map[string]services.IdentityProvider{}}, FrontendURL: "http://localhost:8080"}).Register(e)
	response := httptest.NewRecorder()
	e.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/auth/oauth/unknown/authorize", nil))
	if response.Code != http.StatusSeeOther || response.Header().Get("Location") != "http://localhost:8080/login#error=provider_unavailable" {
		t.Fatal("unexpected unsupported provider response")
	}
}
