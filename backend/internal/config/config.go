package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
)

type Config struct {
	Name           string
	Port           string
	FrontendURL    string
	DatabaseURL    string
	RedisURL       string
	Environment    string
	OAuth          map[string]OAuthConfig
	SecureCookies  bool
	LineEmailScope bool
	AI             AIConfig
	LineMessaging  LineConfig
}

type OAuthConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURI  string
}

func Load() (Config, error) {
	c := Config{Name: value("APP_NAME", "MyExpense"), Port: value("API_PORT", "8000"), FrontendURL: value("FRONTEND_URL", "http://localhost:5173"), DatabaseURL: os.Getenv("DATABASE_URL"), RedisURL: os.Getenv("REDIS_URL")}
	port, err := strconv.Atoi(c.Port)
	if err != nil || port < 1 || port > 65535 {
		return Config{}, fmt.Errorf("API_PORT must be between 1 and 65535")
	}
	u, err := url.Parse(c.FrontendURL)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return Config{}, fmt.Errorf("FRONTEND_URL must be an HTTP origin")
	}
	if u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") {
		return Config{}, fmt.Errorf("FRONTEND_URL must contain only scheme, host and optional port")
	}
	c.FrontendURL = u.Scheme + "://" + u.Host
	c.Environment = value("APP_ENV", "development")
	c.SecureCookies = u.Scheme == "https"
	if (!isLocal(u.Hostname()) || c.Environment == "production") && !c.SecureCookies {
		return Config{}, fmt.Errorf("FRONTEND_URL requires HTTPS outside local development")
	}
	c.LineEmailScope = value("LINE_LOGIN_EMAIL_SCOPE", "false") == "true"
	c.OAuth = map[string]OAuthConfig{
		"google": {ClientID: os.Getenv("GOOGLE_CLIENT_ID"), ClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"), RedirectURI: os.Getenv("GOOGLE_REDIRECT_URI")},
		"line":   {ClientID: os.Getenv("LINE_LOGIN_CHANNEL_ID"), ClientSecret: os.Getenv("LINE_LOGIN_CHANNEL_SECRET"), RedirectURI: os.Getenv("LINE_LOGIN_REDIRECT_URI")},
	}
	for name, provider := range c.OAuth {
		if provider.ClientID == "" || provider.ClientSecret == "" {
			delete(c.OAuth, name)
			continue
		}
		callback, err := url.Parse(provider.RedirectURI)
		if err != nil || callback.Host == "" || callback.User != nil || callback.RawQuery != "" || callback.Fragment != "" || callback.Path != "/api/v1/auth/oauth/"+name+"/callback" || (callback.Scheme != "https" && !(callback.Scheme == "http" && isLocal(callback.Hostname()) && c.Environment != "production")) {
			return Config{}, fmt.Errorf("invalid %s OAuth redirect URI", name)
		}
		if callback.Hostname() != u.Hostname() {
			return Config{}, fmt.Errorf("%s callback and frontend must share a hostname for browser-bound cookies", name)
		}
	}
	c.AI, err = loadAI()
	if err != nil {
		return Config{}, err
	}
	c.LineMessaging, err = loadLine()
	if err != nil {
		return Config{}, err
	}
	return c, nil
}

func isLocal(host string) bool { return host == "localhost" || host == "127.0.0.1" || host == "::1" }

func value(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
