package services

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"sync"
	"testing"
	"time"

	"myexpense/backend/internal/models"
)

type memoryAuthStore struct {
	mu   sync.Mutex
	data map[string][]byte
}

func (m *memoryAuthStore) Put(_ context.Context, key string, value any, _ time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	data, err := json.Marshal(value)
	m.data[key] = data
	return err
}
func (m *memoryAuthStore) Get(_ context.Context, key string, value any) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	data, ok := m.data[key]
	if !ok {
		return models.ErrUnauthorized
	}
	return json.Unmarshal(data, value)
}
func (m *memoryAuthStore) Take(_ context.Context, key string, value any) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	data, ok := m.data[key]
	if !ok {
		return models.ErrUnauthorized
	}
	delete(m.data, key)
	return json.Unmarshal(data, value)
}

type fakeProvider struct {
	provider string
	calls    int
	verifier string
	nonce    string
}

func (p *fakeProvider) AuthorizationURL(state, nonce, verifier string) string {
	p.verifier, p.nonce = verifier, nonce
	return "https://provider.example/authorize?state=" + state
}
func (p *fakeProvider) VerifyCode(_ context.Context, code, verifier, nonce string) (models.Identity, error) {
	p.calls++
	if code != "valid-code" || verifier != p.verifier || nonce != p.nonce {
		return models.Identity{}, models.ErrUnauthorized
	}
	return models.Identity{Provider: p.provider, Subject: "provider-user", Name: "Verified user"}, nil
}

type fakeAuthRepo struct {
	AuthRepository
	resolved      int
	linkUser      string
	sessionActive bool
}

func (r *fakeAuthRepo) ResolveIdentity(_ context.Context, identity models.Identity, link string) (models.User, error) {
	r.resolved++
	r.linkUser = link
	return models.User{ID: "user-1"}, nil
}
func (r *fakeAuthRepo) CreateSession(_ context.Context, user, hash string, expiry time.Time) (models.Session, error) {
	return models.Session{ID: "session-1", UserID: user, ExpiresAt: expiry}, nil
}
func (r *fakeAuthRepo) ActiveSession(_ context.Context, id string) (models.Session, error) {
	if !r.sessionActive {
		return models.Session{}, models.ErrUnauthorized
	}
	return models.Session{ID: id, UserID: "user-1"}, nil
}
func (r *fakeAuthRepo) RevokeSession(context.Context, string) error {
	r.sessionActive = false
	return nil
}

func testAuth() (*AuthService, *fakeProvider, *fakeAuthRepo) {
	provider := &fakeProvider{provider: "google"}
	repo := &fakeAuthRepo{sessionActive: true}
	return &AuthService{Store: &memoryAuthStore{data: map[string][]byte{}}, Repo: repo, Providers: map[string]IdentityProvider{"google": provider}}, provider, repo
}
func beginState(t *testing.T, service *AuthService, link models.AccessSession) string {
	t.Helper()
	destination, err := service.Begin(context.Background(), "google", "browser-secret", link)
	if err != nil {
		t.Fatal(err)
	}
	parsed, _ := url.Parse(destination)
	return parsed.Query().Get("state")
}

func TestOAuthExchangeIsSingleUseAndBrowserBound(t *testing.T) {
	for _, providerName := range []string{"google", "line"} {
		t.Run(providerName, func(t *testing.T) {
			ctx := context.Background()
			service, provider, repo := testAuth()
			provider.provider = providerName
			service.Providers[providerName] = provider
			destination, err := service.Begin(ctx, providerName, "browser-secret", models.AccessSession{})
			if err != nil {
				t.Fatal(err)
			}
			parsed, _ := url.Parse(destination)
			state := parsed.Query().Get("state")
			code, err := service.Callback(ctx, providerName, state, "valid-code", "browser-secret")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := service.Callback(ctx, providerName, state, "valid-code", "browser-secret"); !errors.Is(err, models.ErrUnauthorized) {
				t.Fatal("state replay accepted")
			}
			result, err := service.Exchange(ctx, code, "browser-secret")
			if err != nil {
				t.Fatal(err)
			}
			if result.AccessToken == "" || result.RefreshToken == "" || result.AccessToken == result.RefreshToken {
				t.Fatal("invalid session token pair")
			}
			if result.ExpiresIn != 900 || repo.resolved != 1 || provider.calls != 1 {
				t.Fatal("unexpected exchange")
			}
			if _, err := service.Exchange(ctx, code, "browser-secret"); !errors.Is(err, models.ErrUnauthorized) {
				t.Fatal("code replay accepted")
			}
			if _, err := service.Authenticate(ctx, result.AccessToken); err != nil {
				t.Fatal(err)
			}
			repo.sessionActive = false
			if _, err := service.Authenticate(ctx, result.AccessToken); !errors.Is(err, models.ErrUnauthorized) {
				t.Fatal("revoked session accepted")
			}
		})
	}
}
func TestOAuthRejectsMismatchedBrowserAndProvider(t *testing.T) {
	for _, test := range []struct{ name, provider, browser string }{{"browser", "google", "other-browser"}, {"provider", "line", "browser-secret"}} {
		t.Run(test.name, func(t *testing.T) {
			service, provider, repo := testAuth()
			state := beginState(t, service, models.AccessSession{})
			_, err := service.Callback(context.Background(), test.provider, state, "valid-code", test.browser)
			if !errors.Is(err, models.ErrUnauthorized) || provider.calls != 0 || repo.resolved != 0 {
				t.Fatal("unsafe callback reached provider or repository")
			}
		})
	}
	service, _, _ := testAuth()
	state := beginState(t, service, models.AccessSession{})
	code, err := service.Callback(context.Background(), "google", state, "valid-code", "browser-secret")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.Exchange(context.Background(), code, "other-browser"); !errors.Is(err, models.ErrUnauthorized) {
		t.Fatal("exchange accepted another browser")
	}
}
func TestLinkRequiresLiveOriginalSession(t *testing.T) {
	service, provider, repo := testAuth()
	state := beginState(t, service, models.AccessSession{UserID: "user-1", SessionID: "original"})
	repo.sessionActive = false
	if _, err := service.Callback(context.Background(), "google", state, "valid-code", "browser-secret"); !errors.Is(err, models.ErrUnauthorized) || provider.calls != 0 {
		t.Fatal("link accepted revoked session")
	}
	service, _, repo = testAuth()
	state = beginState(t, service, models.AccessSession{UserID: "user-1", SessionID: "original"})
	code, err := service.Callback(context.Background(), "google", state, "valid-code", "browser-secret")
	if err != nil {
		t.Fatal(err)
	}
	if repo.linkUser != "user-1" {
		t.Fatal("link did not preserve authenticated user")
	}
	result, err := service.Exchange(context.Background(), code, "browser-secret")
	if err != nil || result.RedirectTo != "/profile" {
		t.Fatal("link exchange failed")
	}
}
