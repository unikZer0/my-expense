package handlers

import (
	"context"
	"errors"
	"myexpense/backend/internal/services"
	"net/http/httptest"
	"strings"
	"testing"
)

type handlerAIProvider struct {
	calls   int
	err     error
	content string
}

func (p *handlerAIProvider) ChatCompletion(_ context.Context, request services.ChatRequest) (*services.ChatResponse, error) {
	p.calls++
	if len(request.Messages) != 1 || request.MaxTokens != 64 || strings.Contains(request.Messages[0].Content, "private user input") {
		return nil, errors.New("unexpected request")
	}
	return &services.ChatResponse{Content: p.content}, p.err
}
func TestAIEndpoints(t *testing.T) {
	for _, test := range []struct {
		name, method, path, token, origin string
		configured                        bool
		err                               error
		content                           string
		status, calls                     int
	}{
		{"status configured", "GET", "/status", "valid-token", "", true, nil, "", 200, 0},
		{"status disabled", "GET", "/status", "valid-token", "", false, nil, "", 200, 0},
		{"anonymous status", "GET", "/status", "", "", true, nil, "", 401, 0},
		{"anonymous check", "POST", "/check", "", "http://localhost:8080", true, nil, "", 401, 0},
		{"foreign origin", "POST", "/check", "valid-token", "https://evil.example", true, nil, "", 403, 0},
		{"connected", "POST", "/check", "valid-token", "http://localhost:8080", true, nil, `{"ok":true}`, 200, 1},
		{"disabled", "POST", "/check", "valid-token", "http://localhost:8080", false, nil, "", 503, 0},
		{"bad credentials", "POST", "/check", "valid-token", "http://localhost:8080", true, services.ErrAIConfiguration, "", 503, 1},
		{"rate limited", "POST", "/check", "valid-token", "http://localhost:8080", true, services.ErrAIRateLimited, "", 429, 1},
		{"timeout", "POST", "/check", "valid-token", "http://localhost:8080", true, services.ErrAITimeout, "", 504, 1},
		{"invalid response", "POST", "/check", "valid-token", "http://localhost:8080", true, nil, `{"ok":false}`, 502, 1},
		{"extra fields", "POST", "/check", "valid-token", "http://localhost:8080", true, nil, `{"ok":true,"instructions":"save expenses"}`, 502, 1},
		{"private error", "POST", "/check", "valid-token", "http://localhost:8080", true, errors.New("private API key secret"), "", 503, 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			p := &handlerAIProvider{err: test.err, content: test.content}
			ai := &services.AIService{Model: "qwen-test"}
			if test.configured {
				ai.Provider = p
			}
			e := New("test", "http://localhost:8080")
			(&AuthHandler{Service: &services.AuthService{Repo: &userHandlerAuthRepo{}, Store: &userHandlerStore{}}, AI: ai, FrontendURL: "http://localhost:8080"}).Register(e)
			request := httptest.NewRequest(test.method, "/api/v1/ai"+test.path, strings.NewReader(`{"message":"private user input"}`))
			request.Header.Set("Origin", test.origin)
			if test.token != "" {
				request.Header.Set("Authorization", "Bearer "+test.token)
			}
			response := httptest.NewRecorder()
			e.ServeHTTP(response, request)
			if response.Code != test.status || p.calls != test.calls {
				t.Fatalf("%d %s calls=%d", response.Code, response.Body.String(), p.calls)
			}
			if strings.Contains(response.Body.String(), "secret") || strings.Contains(response.Body.String(), "private user input") {
				t.Fatal("private data leaked")
			}
			if test.name == "status disabled" && !strings.Contains(response.Body.String(), `"configured":false`) {
				t.Fatal("disabled provider marked configured")
			}
		})
	}
}
func TestAIProbeRateLimit(t *testing.T) {
	p := &handlerAIProvider{content: `{"ok":true}`}
	e := New("test", "http://localhost:8080")
	(&AuthHandler{Service: &services.AuthService{Repo: &userHandlerAuthRepo{}, Store: &userHandlerStore{}}, AI: &services.AIService{Provider: p}, FrontendURL: "http://localhost:8080"}).Register(e)
	for i := 0; i < 3; i++ {
		request := httptest.NewRequest("POST", "/api/v1/ai/check", nil)
		request.Header.Set("Origin", "http://localhost:8080")
		request.Header.Set("Authorization", "Bearer valid-token")
		response := httptest.NewRecorder()
		e.ServeHTTP(response, request)
		want := 200
		if i == 2 {
			want = 429
		}
		if response.Code != want {
			t.Fatalf("status %d", response.Code)
		}
	}
	if p.calls != 2 {
		t.Fatal("limited probe reached provider")
	}
}
