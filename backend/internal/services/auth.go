package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"time"

	"myexpense/backend/internal/models"
)

const AccessLifetime = 15 * time.Minute
const RefreshLifetime = 30 * 24 * time.Hour
const TransactionLifetime = 10 * time.Minute

type AuthRepository interface {
	ResolveIdentity(context.Context, models.Identity, string) (models.User, error)
	User(context.Context, string) (models.User, error)
	CreateSession(context.Context, string, string, time.Time) (models.Session, error)
	RotateSession(context.Context, string, string, time.Time) (models.Session, error)
	ActiveSession(context.Context, string) (models.Session, error)
	RevokeSession(context.Context, string) error
	Accounts(context.Context, string) ([]models.OAuthAccount, error)
	Unlink(context.Context, string, string) error
}

type AuthStore interface {
	Put(context.Context, string, any, time.Duration) error
	Take(context.Context, string, any) error
	Get(context.Context, string, any) error
}

type IdentityProvider interface {
	AuthorizationURL(state, nonce, verifier string) string
	VerifyCode(context.Context, string, string, string) (models.Identity, error)
}

type AuthService struct {
	Repo      AuthRepository
	Store     AuthStore
	Providers map[string]IdentityProvider
}

type oauthTransaction struct {
	Provider      string
	Nonce         string
	Verifier      string
	BrowserHash   string
	LinkUserID    string
	LinkSessionID string
}

type exchangeGrant struct {
	UserID        string
	BrowserHash   string
	Linked        bool
	LinkSessionID string
}

type LoginResult struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RedirectTo   string `json:"redirect_to"`
	RefreshToken string `json:"-"`
}

func RandomToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic("secure random source unavailable")
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

func TokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
func equal(a, b string) bool { return a != "" && subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1 }

func (s *AuthService) Begin(ctx context.Context, provider, browser string, link models.AccessSession) (string, error) {
	p, ok := s.Providers[provider]
	if !ok {
		return "", models.ErrProviderUnavailable
	}
	if browser == "" {
		return "", models.ErrUnauthorized
	}
	state, nonce, verifier := RandomToken(), RandomToken(), RandomToken()
	transaction := oauthTransaction{Provider: provider, Nonce: nonce, Verifier: verifier, BrowserHash: TokenHash(browser), LinkUserID: link.UserID, LinkSessionID: link.SessionID}
	if err := s.Store.Put(ctx, "oauth:state:"+TokenHash(state), transaction, TransactionLifetime); err != nil {
		return "", err
	}
	return p.AuthorizationURL(state, nonce, verifier), nil
}

func (s *AuthService) Callback(ctx context.Context, provider, state, code, browser string) (string, error) {
	if state == "" || code == "" || browser == "" {
		return "", models.ErrUnauthorized
	}
	var transaction oauthTransaction
	if err := s.Store.Take(ctx, "oauth:state:"+TokenHash(state), &transaction); err != nil {
		return "", err
	}
	if transaction.Provider != provider || !equal(transaction.BrowserHash, TokenHash(browser)) {
		return "", models.ErrUnauthorized
	}
	p, ok := s.Providers[provider]
	if !ok {
		return "", models.ErrProviderUnavailable
	}
	if transaction.LinkUserID != "" {
		session, err := s.Repo.ActiveSession(ctx, transaction.LinkSessionID)
		if err != nil || session.UserID != transaction.LinkUserID {
			return "", models.ErrUnauthorized
		}
	}
	identity, err := p.VerifyCode(ctx, code, transaction.Verifier, transaction.Nonce)
	if err != nil {
		return "", err
	}
	if identity.Provider != provider || identity.Subject == "" {
		return "", models.ErrUnauthorized
	}
	user, err := s.Repo.ResolveIdentity(ctx, identity, transaction.LinkUserID)
	if err != nil {
		return "", err
	}
	grant := RandomToken()
	err = s.Store.Put(ctx, "oauth:exchange:"+TokenHash(grant), exchangeGrant{UserID: user.ID, BrowserHash: TokenHash(browser), Linked: transaction.LinkUserID != "", LinkSessionID: transaction.LinkSessionID}, time.Minute)
	return grant, err
}

func (s *AuthService) Exchange(ctx context.Context, code, browser string) (LoginResult, error) {
	if code == "" || browser == "" {
		return LoginResult{}, models.ErrUnauthorized
	}
	var grant exchangeGrant
	if err := s.Store.Take(ctx, "oauth:exchange:"+TokenHash(code), &grant); err != nil {
		return LoginResult{}, err
	}
	if !equal(grant.BrowserHash, TokenHash(browser)) {
		return LoginResult{}, models.ErrUnauthorized
	}
	if grant.Linked {
		session, err := s.Repo.ActiveSession(ctx, grant.LinkSessionID)
		if err != nil || session.UserID != grant.UserID {
			return LoginResult{}, models.ErrUnauthorized
		}
	}
	refresh := RandomToken()
	session, err := s.Repo.CreateSession(ctx, grant.UserID, TokenHash(refresh), time.Now().Add(RefreshLifetime))
	if err != nil {
		return LoginResult{}, err
	}
	result, err := s.issueAccess(ctx, session, refresh)
	if grant.Linked {
		result.RedirectTo = "/profile"
	}
	return result, err
}

func (s *AuthService) Refresh(ctx context.Context, refresh string) (LoginResult, error) {
	if refresh == "" {
		return LoginResult{}, models.ErrUnauthorized
	}
	next := RandomToken()
	session, err := s.Repo.RotateSession(ctx, TokenHash(refresh), TokenHash(next), time.Now().Add(RefreshLifetime))
	if err != nil {
		return LoginResult{}, err
	}
	return s.issueAccess(ctx, session, next)
}

func (s *AuthService) issueAccess(ctx context.Context, session models.Session, refresh string) (LoginResult, error) {
	access := RandomToken()
	if err := s.Store.Put(ctx, "auth:access:"+TokenHash(access), models.AccessSession{SessionID: session.ID, UserID: session.UserID}, AccessLifetime); err != nil {
		_ = s.Repo.RevokeSession(ctx, TokenHash(refresh))
		return LoginResult{}, err
	}
	return LoginResult{AccessToken: access, TokenType: "Bearer", ExpiresIn: int(AccessLifetime.Seconds()), RefreshToken: refresh, RedirectTo: "/dashboard"}, nil
}

func (s *AuthService) Authenticate(ctx context.Context, token string) (models.AccessSession, error) {
	if token == "" {
		return models.AccessSession{}, models.ErrUnauthorized
	}
	var access models.AccessSession
	if err := s.Store.Get(ctx, "auth:access:"+TokenHash(token), &access); err != nil {
		return models.AccessSession{}, err
	}
	session, err := s.Repo.ActiveSession(ctx, access.SessionID)
	if err != nil {
		return models.AccessSession{}, err
	}
	if session.UserID != access.UserID {
		return models.AccessSession{}, models.ErrUnauthorized
	}
	return access, nil
}

func (s *AuthService) Logout(ctx context.Context, refresh string) error {
	if refresh == "" {
		return nil
	}
	return s.Repo.RevokeSession(ctx, TokenHash(refresh))
}
