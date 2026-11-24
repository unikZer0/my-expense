package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"myexpense/backend/internal/handlers"
	"myexpense/backend/internal/models"
	"myexpense/backend/internal/services"
)

func integrationRepository(t *testing.T) *AuthRepository {
	t.Helper()
	connection := os.Getenv("AUTH_INTEGRATION_DATABASE_URL")
	if connection == "" {
		t.Skip("set AUTH_INTEGRATION_DATABASE_URL for isolated PostgreSQL integration tests")
	}
	ctx := context.Background()
	admin, err := pgxpool.New(ctx, connection)
	if err != nil {
		t.Fatal(err)
	}
	schema := "oauth_test_" + services.TokenHash(services.RandomToken())[:20]
	safeSchema := pgx.Identifier{schema}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+safeSchema); err != nil {
		admin.Close()
		t.Fatal(err)
	}
	cfg, err := pgxpool.ParseConfig(connection)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Close()
		_, err := admin.Exec(context.Background(), "DROP SCHEMA "+safeSchema+" CASCADE")
		if err != nil {
			t.Error(err)
		}
		admin.Close()
	})
	for _, name := range []string{"000001_initial.up.sql", "000002_session_families.up.sql", "000003_user_deletion_requests.up.sql", "000004_ai_expense_drafts.up.sql", "000005_line_messaging.up.sql", "000006_line_auto_link.up.sql", "000007_line_saved_batches.up.sql", "000008_plans.up.sql", "000009_overall_budgets_income.up.sql", "000010_line_conversations.up.sql"} {
		data, err := os.ReadFile(filepath.Join("..", "..", "migrations", name))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, string(data)); err != nil {
			t.Fatal(err)
		}
	}
	return &AuthRepository{Pool: pool}
}

func TestIntegrationConcurrentRefreshReplayRevokesFamily(t *testing.T) {
	r := integrationRepository(t)
	ctx := context.Background()
	user, err := r.ResolveIdentity(ctx, models.Identity{Provider: "google", Subject: "concurrent-refresh", Name: "Concurrency user"}, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = r.CreateSession(ctx, user.ID, services.TokenHash("shared-refresh"), time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	var accepted atomic.Int32
	var wg sync.WaitGroup
	var acceptedSessions sync.Map
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			session, err := r.RotateSession(ctx, services.TokenHash("shared-refresh"), services.TokenHash(services.RandomToken()), time.Now().Add(time.Hour))
			if err == nil {
				accepted.Add(1)
				acceptedSessions.Store(session.ID, true)
			} else if !errors.Is(err, models.ErrUnauthorized) {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if accepted.Load() != 1 {
		t.Fatal("refresh rotation must accept exactly one use")
	}
	acceptedSessions.Range(func(key, value any) bool {
		if _, err := r.ActiveSession(ctx, key.(string)); !errors.Is(err, models.ErrUnauthorized) {
			t.Error("replay left a concurrently issued child active")
		}
		return true
	})
}

type integrationProvider struct{ nonce, verifier string }

func (p *integrationProvider) AuthorizationURL(state, nonce, verifier string) string {
	p.nonce, p.verifier = nonce, verifier
	return "https://provider.example/authorize?state=" + state
}
func (p *integrationProvider) VerifyCode(_ context.Context, code, verifier, nonce string) (models.Identity, error) {
	if code != "valid-provider-code" || verifier != p.verifier || nonce != p.nonce {
		return models.Identity{}, models.ErrUnauthorized
	}
	return models.Identity{Provider: "google", Subject: "http-integration-user", Name: "HTTP integration user"}, nil
}

func TestIntegrationHTTPLoginRefreshAndLogout(t *testing.T) {
	r := integrationRepository(t)
	redisURL := os.Getenv("AUTH_INTEGRATION_REDIS_URL")
	if redisURL == "" {
		t.Skip("set AUTH_INTEGRATION_REDIS_URL for complete HTTP session integration")
	}
	options, err := redis.ParseURL(redisURL)
	if err != nil {
		t.Fatal(err)
	}
	cache := redis.NewClient(options)
	defer cache.Close()
	service := &services.AuthService{Repo: r, Store: &AuthStore{Client: cache}, Providers: map[string]services.IdentityProvider{"google": &integrationProvider{}}}
	e := handlers.New("integration", "http://localhost:8080")
	(&handlers.AuthHandler{Service: service, FrontendURL: "http://localhost:8080"}).Register(e)
	server := httptest.NewServer(e)
	defer server.Close()
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	response, err := client.Get(server.URL + "/api/v1/auth/oauth/google/authorize")
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusFound {
		t.Fatal("authorization did not redirect")
	}
	providerURL, _ := url.Parse(response.Header.Get("Location"))
	state := providerURL.Query().Get("state")
	if len(state) != 43 {
		t.Fatal("missing random state")
	}
	response, err = client.Get(server.URL + "/api/v1/auth/oauth/google/callback?state=" + state + "&code=valid-provider-code")
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusSeeOther {
		t.Fatal("callback failed")
	}
	frontendURL, _ := url.Parse(response.Header.Get("Location"))
	fragment, _ := url.ParseQuery(frontendURL.Fragment)
	grant := fragment.Get("code")
	if grant == "" {
		t.Fatal("callback did not issue application code")
	}
	post := func(path, body string) *http.Response {
		t.Helper()
		request, _ := http.NewRequest(http.MethodPost, server.URL+path, strings.NewReader(body))
		request.Header.Set("Origin", "http://localhost:8080")
		request.Header.Set("Content-Type", "application/json")
		response, err := client.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		return response
	}
	response = post("/api/v1/auth/oauth/exchange", `{"code":"`+grant+`"}`)
	var envelope struct {
		Data services.LoginResult `json:"data"`
	}
	if err := json.NewDecoder(response.Body).Decode(&envelope); err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusOK || envelope.Data.AccessToken == "" || envelope.Data.RefreshToken != "" {
		t.Fatal("unsafe or invalid session exchange")
	}
	firstAccess := envelope.Data.AccessToken
	t.Cleanup(func() { cache.Del(context.Background(), "myexpense:auth:access:"+services.TokenHash(firstAccess)) })
	foundCookie := false
	for _, cookie := range response.Cookies() {
		if cookie.Name == "myexpense_refresh" {
			foundCookie = true
			if !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode || cookie.MaxAge != 2592000 {
				t.Fatal("invalid refresh cookie")
			}
		}
	}
	if !foundCookie {
		t.Fatal("refresh cookie not issued")
	}
	request, _ := http.NewRequest(http.MethodGet, server.URL+"/api/v1/auth/me", nil)
	request.Header.Set("Authorization", "Bearer "+firstAccess)
	response, err = client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatal("authenticated user unavailable")
	}
	response = post("/api/v1/auth/refresh", "")
	if err := json.NewDecoder(response.Body).Decode(&envelope); err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusOK || envelope.Data.AccessToken == firstAccess {
		t.Fatal("refresh did not rotate access token")
	}
	nextAccess := envelope.Data.AccessToken
	t.Cleanup(func() { cache.Del(context.Background(), "myexpense:auth:access:"+services.TokenHash(nextAccess)) })
	response = post("/api/v1/auth/logout", "")
	response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatal("logout failed")
	}
	request, _ = http.NewRequest(http.MethodGet, server.URL+"/api/v1/auth/me", nil)
	request.Header.Set("Authorization", "Bearer "+nextAccess)
	response, err = client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatal("logout did not revoke access session")
	}
}

func TestIntegrationIdentityIsolationAndLinkSafeguards(t *testing.T) {
	r := integrationRepository(t)
	ctx := context.Background()
	google := models.Identity{Provider: "google", Subject: "google-user", Email: "same@example.com", Name: "Google user"}
	first, err := r.ResolveIdentity(ctx, google, "")
	if err != nil {
		t.Fatal(err)
	}
	again, err := r.ResolveIdentity(ctx, google, "")
	if err != nil || again.ID != first.ID {
		t.Fatal("provider subject did not identify existing user")
	}
	line := models.Identity{Provider: "line", Subject: "line-user", Email: "same@example.com", Name: "LINE user"}
	separate, err := r.ResolveIdentity(ctx, line, "")
	if err != nil || separate.ID == first.ID {
		t.Fatal("accounts merged by email")
	}
	if _, err := r.ResolveIdentity(ctx, line, first.ID); !errors.Is(err, models.ErrConflict) {
		t.Fatal("linked another user's identity")
	}
	if err := r.Unlink(ctx, first.ID, "google"); !errors.Is(err, models.ErrLastProvider) {
		t.Fatal("removed last provider")
	}
	line.Subject = "new-line-user"
	if _, err := r.ResolveIdentity(ctx, line, first.ID); err != nil {
		t.Fatal(err)
	}
	accounts, err := r.Accounts(ctx, first.ID)
	if err != nil || len(accounts) != 2 {
		t.Fatal("linked accounts missing")
	}
	if err := r.Unlink(ctx, first.ID, "line"); err != nil {
		t.Fatal(err)
	}
	var defaults int
	if err := r.Pool.QueryRow(ctx, "SELECT count(*) FROM user_settings WHERE user_id=$1", first.ID).Scan(&defaults); err != nil || defaults != 1 {
		t.Fatal("new user settings not initialized")
	}
}

func TestIntegrationRefreshRotationReplayAndLogout(t *testing.T) {
	r := integrationRepository(t)
	ctx := context.Background()
	user, err := r.ResolveIdentity(ctx, models.Identity{Provider: "google", Subject: "rotation-user", Name: "Rotation user"}, "")
	if err != nil {
		t.Fatal(err)
	}
	original, err := r.CreateSession(ctx, user.ID, services.TokenHash("first"), time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	next, err := r.RotateSession(ctx, services.TokenHash("first"), services.TokenHash("second"), time.Now().Add(time.Hour))
	if err != nil || next.FamilyID != original.FamilyID {
		t.Fatal("rotation failed")
	}
	if _, err := r.ActiveSession(ctx, original.ID); !errors.Is(err, models.ErrUnauthorized) {
		t.Fatal("old access session remains active")
	}
	if _, err := r.RotateSession(ctx, services.TokenHash("first"), services.TokenHash("replay"), time.Now().Add(time.Hour)); !errors.Is(err, models.ErrUnauthorized) {
		t.Fatal("refresh replay accepted")
	}
	if _, err := r.ActiveSession(ctx, next.ID); !errors.Is(err, models.ErrUnauthorized) {
		t.Fatal("replayed refresh family remains active")
	}
	fresh, err := r.CreateSession(ctx, user.ID, services.TokenHash("fresh"), time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if err := r.RevokeSession(ctx, services.TokenHash("fresh")); err != nil {
		t.Fatal(err)
	}
	if _, err := r.ActiveSession(ctx, fresh.ID); !errors.Is(err, models.ErrUnauthorized) {
		t.Fatal("logged-out session remains active")
	}
}
