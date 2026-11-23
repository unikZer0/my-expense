package repositories

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
	"myexpense/backend/internal/config"
	"myexpense/backend/internal/models"
)

// OAuthProvider exchanges codes server-side and verifies provider identities.
// Provider access/refresh tokens are never persisted or sent to the browser.
type OAuthProvider struct {
	Name           string
	Config         oauth2.Config
	Client         *http.Client
	GoogleVerifier *oidc.IDTokenVerifier
}

func NewOAuthProvider(name string, settings config.OAuthConfig, lineEmail bool) (*OAuthProvider, error) {
	client := &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }}
	p := &OAuthProvider{Name: name, Client: client, Config: oauth2.Config{ClientID: settings.ClientID, ClientSecret: settings.ClientSecret, RedirectURL: settings.RedirectURI, Scopes: []string{"openid", "profile"}}}
	switch name {
	case "google":
		p.Config.Scopes = append(p.Config.Scopes, "email")
		p.Config.Endpoint = oauth2.Endpoint{AuthURL: "https://accounts.google.com/o/oauth2/v2/auth", TokenURL: "https://oauth2.googleapis.com/token", AuthStyle: oauth2.AuthStyleInParams}
		verifierCtx := oidc.ClientContext(context.Background(), client)
		p.GoogleVerifier = oidc.NewVerifier("https://accounts.google.com", oidc.NewRemoteKeySet(verifierCtx, "https://www.googleapis.com/oauth2/v3/certs"), &oidc.Config{ClientID: settings.ClientID, SupportedSigningAlgs: []string{oidc.RS256}})
	case "line":
		if lineEmail {
			p.Config.Scopes = append(p.Config.Scopes, "email")
		}
		p.Config.Endpoint = oauth2.Endpoint{AuthURL: "https://access.line.me/oauth2/v2.1/authorize", TokenURL: "https://api.line.me/oauth2/v2.1/token", AuthStyle: oauth2.AuthStyleInParams}
	default:
		return nil, models.ErrProviderUnavailable
	}
	return p, nil
}

func (p *OAuthProvider) AuthorizationURL(state, nonce, verifier string) string {
	return p.Config.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier), oauth2.SetAuthURLParam("nonce", nonce))
}

func (p *OAuthProvider) VerifyCode(ctx context.Context, code, verifier, nonce string) (models.Identity, error) {
	ctx = context.WithValue(ctx, oauth2.HTTPClient, p.Client)
	token, err := p.Config.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return models.Identity{}, fmt.Errorf("provider exchange unsuccessful")
	}
	raw, ok := token.Extra("id_token").(string)
	if !ok || raw == "" {
		return models.Identity{}, models.ErrUnauthorized
	}
	var claims struct {
		Issuer        string `json:"iss"`
		Subject       string `json:"sub"`
		Audience      string `json:"aud"`
		Expiry        int64  `json:"exp"`
		IssuedAt      int64  `json:"iat"`
		Nonce         string `json:"nonce"`
		Email         string `json:"email"`
		EmailVerified *bool  `json:"email_verified"`
		Name          string `json:"name"`
		Picture       string `json:"picture"`
	}
	if p.Name == "google" {
		verified, err := p.GoogleVerifier.Verify(ctx, raw)
		if err != nil {
			return models.Identity{}, models.ErrUnauthorized
		}
		// Audience may be a list in Google tokens; the OIDC verifier validates it.
		var googleClaims struct {
			Nonce         string `json:"nonce"`
			Email         string `json:"email"`
			EmailVerified *bool  `json:"email_verified"`
			Name          string `json:"name"`
			Picture       string `json:"picture"`
		}
		if err := verified.Claims(&googleClaims); err != nil {
			return models.Identity{}, models.ErrUnauthorized
		}
		claims.Subject, claims.Nonce, claims.Email, claims.EmailVerified, claims.Name, claims.Picture = verified.Subject, googleClaims.Nonce, googleClaims.Email, googleClaims.EmailVerified, googleClaims.Name, googleClaims.Picture
	} else {
		form := url.Values{"id_token": {raw}, "client_id": {p.Config.ClientID}, "nonce": {nonce}}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.line.me/oauth2/v2.1/verify", strings.NewReader(form.Encode()))
		if err != nil {
			return models.Identity{}, err
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		response, err := p.Client.Do(req)
		if err != nil {
			return models.Identity{}, fmt.Errorf("provider verification unavailable")
		}
		defer response.Body.Close()
		// LINE's verification endpoint validates the signature (including HS256),
		// issuer, audience, expiry and nonce. Check returned claims as well.
		if response.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&claims) != nil {
			return models.Identity{}, models.ErrUnauthorized
		}
		if claims.Issuer != "https://access.line.me" || claims.Audience != p.Config.ClientID || claims.Expiry <= time.Now().Unix() || claims.IssuedAt > time.Now().Add(time.Minute).Unix() {
			return models.Identity{}, models.ErrUnauthorized
		}
	}
	if nonce == "" || subtle.ConstantTimeCompare([]byte(claims.Nonce), []byte(nonce)) != 1 || claims.Subject == "" {
		return models.Identity{}, models.ErrUnauthorized
	}
	return models.Identity{Provider: p.Name, Subject: claims.Subject, Email: claims.Email, EmailVerified: claims.EmailVerified, Name: claims.Name, Picture: claims.Picture}, nil
}
