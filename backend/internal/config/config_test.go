package config

import "testing"

func TestOAuthConfigurationURLValidation(t *testing.T) {
	for _, test := range []struct {
		name, frontend, callback, environment string
		valid                                 bool
	}{
		{"local", "http://localhost:8080", "http://localhost:8000/api/v1/auth/oauth/google/callback", "development", true},
		{"production", "https://myexpense.since-kid.site", "https://myexpense.since-kid.site/api/v1/auth/oauth/google/callback", "production", true},
		{"production-http", "http://myexpense.since-kid.site", "http://myexpense.since-kid.site/api/v1/auth/oauth/google/callback", "production", false},
		{"different-cookie-host", "http://localhost:8080", "http://127.0.0.1:8000/api/v1/auth/oauth/google/callback", "development", false},
		{"bad-callback-path", "http://localhost:8080", "http://localhost:8000/anything", "development", false},
		{"frontend-path", "http://localhost:8080/redirect", "http://localhost:8000/api/v1/auth/oauth/google/callback", "development", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("APP_ENV", test.environment)
			t.Setenv("API_PORT", "8000")
			t.Setenv("FRONTEND_URL", test.frontend)
			t.Setenv("GOOGLE_CLIENT_ID", "client")
			t.Setenv("GOOGLE_CLIENT_SECRET", "secret")
			t.Setenv("GOOGLE_REDIRECT_URI", test.callback)
			t.Setenv("LINE_LOGIN_CHANNEL_ID", "")
			t.Setenv("LINE_LOGIN_CHANNEL_SECRET", "")
			cfg, err := Load()
			if (err == nil) != test.valid {
				t.Fatalf("unexpected validation result: %v", err)
			}
			if test.valid && cfg.SecureCookies != (test.environment == "production") {
				t.Fatal("wrong cookie mode")
			}
		})
	}
}
