package repositories

import (
	"context"
	"encoding/json"
	"io"
	"myexpense/backend/internal/config"
	"myexpense/backend/internal/services"
	"net/http"
	"strings"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return fn(request)
}

func TestGeminiCompatibleChatCompletion(t *testing.T) {
	transport := roundTripFunc(func(request *http.Request) (*http.Response, error) {
		if request.URL.String() != config.DefaultGeminiBaseURL+"/chat/completions" {
			t.Fatalf("unexpected URL: %s", request.URL)
		}

		if request.Header.Get("Authorization") != "Bearer test-key" {
			t.Fatalf("unexpected authorization header")
		}
		body, err := io.ReadAll(request.Body)
		if err != nil {
			t.Fatalf("read request: %v", err)
		}
		var payload map[string]json.RawMessage
		if err = json.Unmarshal(body, &payload); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		if _, exists := payload["enable_thinking"]; exists {
			t.Fatal("Gemini request included Alibaba-only enable_thinking")
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body: io.NopCloser(strings.NewReader(
				`{"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"hello"}}]}`,
			)),
		}, nil
	})
	cfg := config.AIConfig{Provider: "gemini", BaseURL: config.DefaultGeminiBaseURL, APIKey: "test-key", Model: "gemini-flash-latest", Timeout: time.Second}
	provider, err := NewCompatibleAIProvider(cfg, transport)
	if err != nil {
		t.Fatalf("NewCompatibleAIProvider() returned error: %v", err)
	}
	response, err := provider.ChatCompletion(context.Background(), services.ChatRequest{Messages: []services.Message{{Role: "user", Content: "hello"}}, MaxTokens: 64})
	if err != nil {
		t.Fatalf("ChatCompletion() returned error: %v", err)
	}
	if response.Content != "hello" {
		t.Fatalf("unexpected content: %q", response.Content)
	}
}

func TestOpenAIChatCompletion(t *testing.T) {
	transport := roundTripFunc(func(request *http.Request) (*http.Response, error) {
		if request.URL.String() != config.DefaultOpenAIBaseURL+"/chat/completions" {
			t.Fatalf("unexpected URL: %s", request.URL)
		}
		if request.Header.Get("Authorization") != "Bearer test-key" {
			t.Fatal("unexpected authorization header")
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body: io.NopCloser(strings.NewReader(
				`{"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"hello"}}]}`,
			)),
		}, nil
	})
	cfg := config.AIConfig{Provider: "openai", BaseURL: config.DefaultOpenAIBaseURL, APIKey: "test-key", Model: "gpt-4o-mini", Timeout: time.Second}
	provider, err := NewCompatibleAIProvider(cfg, transport)
	if err != nil {
		t.Fatalf("NewCompatibleAIProvider() returned error: %v", err)
	}
	response, err := provider.ChatCompletion(context.Background(), services.ChatRequest{Messages: []services.Message{{Role: "user", Content: "hello"}}, MaxTokens: 64})
	if err != nil {
		t.Fatalf("ChatCompletion() returned error: %v", err)
	}
	if response.Content != "hello" {
		t.Fatalf("unexpected content: %q", response.Content)
	}
}
