package repositories

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
	"golang.org/x/oauth2"
	"myexpense/backend/internal/config"
)

type rewriteTransport struct {
	base      string
	transport http.RoundTripper
}

func (r rewriteTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	copy := request.Clone(request.Context())
	destination, _ := url.Parse(r.base)
	copy.URL.Scheme, copy.URL.Host = destination.Scheme, destination.Host
	return r.transport.RoundTrip(copy)
}

func TestProviderAuthorizationUsesPKCEAndNonce(t *testing.T) {
	for _, name := range []string{"google", "line"} {
		provider, err := NewOAuthProvider(name, config.OAuthConfig{ClientID: "client", ClientSecret: "secret", RedirectURI: "https://app.example/api/v1/auth/oauth/" + name + "/callback"}, false)
		if err != nil {
			t.Fatal(err)
		}
		destination, _ := url.Parse(provider.AuthorizationURL("state", "nonce", strings.Repeat("a", 43)))
		query := destination.Query()
		if query.Get("state") != "state" || query.Get("nonce") != "nonce" || query.Get("code_challenge_method") != "S256" || query.Get("code_challenge") != oauth2.S256ChallengeFromVerifier(strings.Repeat("a", 43)) {
			t.Fatal("missing OAuth security parameters")
		}
		if name == "line" && strings.Contains(query.Get("scope"), "email") {
			t.Fatal("LINE requested unapproved email scope")
		}
	}
}

func TestGoogleIdentityVerificationChecksSignatureAndClaims(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	otherKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"", "nonce", "issuer", "audience", "expired", "signature"} {
		t.Run(bad, func(t *testing.T) {
			claims := map[string]any{"iss": "https://accounts.google.com", "aud": "client", "sub": "google-user", "exp": time.Now().Add(time.Hour).Unix(), "iat": time.Now().Unix(), "nonce": "nonce", "name": "Google user", "email": "user@example.com", "email_verified": true}
			switch bad {
			case "nonce":
				claims["nonce"] = "wrong"
			case "issuer":
				claims["iss"] = "https://attacker.example"
			case "audience":
				claims["aud"] = "another-client"
			case "expired":
				claims["exp"] = time.Now().Add(-time.Hour).Unix()
			}
			signingKey := key
			if bad == "signature" {
				signingKey = otherKey
			}
			signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: signingKey}, (&jose.SignerOptions{}).WithHeader("kid", "test-key"))
			if err != nil {
				t.Fatal(err)
			}
			raw, err := jwt.Signed(signer).Claims(claims).Serialize()
			if err != nil {
				t.Fatal(err)
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if r.URL.Path == "/jwks" {
					_ = json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: &key.PublicKey, KeyID: "test-key", Algorithm: "RS256", Use: "sig"}}})
					return
				}
				_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "provider-access", "token_type": "Bearer", "id_token": raw})
			}))
			defer server.Close()
			provider, _ := NewOAuthProvider("google", config.OAuthConfig{ClientID: "client", ClientSecret: "secret", RedirectURI: "http://localhost/callback"}, false)
			provider.Config.Endpoint.TokenURL = server.URL + "/token"
			provider.GoogleVerifier = oidc.NewVerifier("https://accounts.google.com", oidc.NewRemoteKeySet(context.Background(), server.URL+"/jwks"), &oidc.Config{ClientID: "client", SupportedSigningAlgs: []string{oidc.RS256}})
			identity, err := provider.VerifyCode(context.Background(), "code", strings.Repeat("v", 43), "nonce")
			if bad == "" {
				if err != nil || identity.Subject != "google-user" || identity.EmailVerified == nil || !*identity.EmailVerified {
					t.Fatalf("valid Google identity rejected: %v", err)
				}
			} else if err == nil {
				t.Fatal("unverified Google token accepted")
			}
		})
	}
}

func TestLineIdentityVerificationRejectsInvalidClaims(t *testing.T) {
	for _, bad := range []string{"", "nonce", "issuer", "audience", "expired", "subject", "signature"} {
		t.Run(bad, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = r.ParseForm()
				if strings.HasSuffix(r.URL.Path, "/token") {
					if r.Form.Get("code_verifier") != strings.Repeat("v", 43) || r.Form.Get("client_secret") != "secret" {
						t.Error("missing PKCE or client authentication")
					}
					w.Header().Set("Content-Type", "application/json")
					_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "provider-access", "token_type": "Bearer", "id_token": "signed-token"})
					return
				}
				if r.Form.Get("nonce") != "nonce" || r.Form.Get("client_id") != "client" {
					t.Error("missing verification expectations")
				}
				if bad == "signature" {
					w.WriteHeader(http.StatusBadRequest)
					_, _ = w.Write([]byte(`{"error":"invalid_request"}`))
					return
				}
				claims := map[string]any{"iss": "https://access.line.me", "aud": "client", "sub": "line-user", "exp": time.Now().Add(time.Hour).Unix(), "iat": time.Now().Unix(), "nonce": "nonce", "name": "LINE user"}
				switch bad {
				case "nonce":
					claims["nonce"] = "wrong"
				case "issuer":
					claims["iss"] = "wrong"
				case "audience":
					claims["aud"] = "wrong"
				case "expired":
					claims["exp"] = time.Now().Add(-time.Hour).Unix()
				case "subject":
					claims["sub"] = ""
				}
				_ = json.NewEncoder(w).Encode(claims)
			}))
			defer server.Close()
			provider, _ := NewOAuthProvider("line", config.OAuthConfig{ClientID: "client", ClientSecret: "secret", RedirectURI: "http://localhost/callback"}, false)
			provider.Client = &http.Client{Transport: rewriteTransport{base: server.URL, transport: http.DefaultTransport}, Timeout: time.Second}
			identity, err := provider.VerifyCode(context.Background(), "code", strings.Repeat("v", 43), "nonce")
			if bad == "" {
				if err != nil || identity.Subject != "line-user" {
					t.Fatalf("valid identity rejected: %v", err)
				}
			} else if err == nil {
				t.Fatal("invalid provider claims accepted")
			}
		})
	}
}
