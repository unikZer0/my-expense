package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"myexpense/backend/internal/config"
	"myexpense/backend/internal/services"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type aiTransport func(*http.Request) (*http.Response, error)

func (f aiTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func aiTestConfig() config.AIConfig {
	return config.AIConfig{Provider: "alibaba", BaseURL: config.DefaultAIBaseURL, APIKey: "test-secret", Model: "qwen-test", Timeout: time.Second, MaxRetries: 2}
}
func aiResponse(content, finish string) string {
	data, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"finish_reason": finish, "message": map[string]any{"role": "assistant", "content": content}}}})
	return string(data)
}
func TestAlibabaWireProtocolAndJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/compatible-mode/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer test-secret" || r.Header.Get("Content-Type") != "application/json" {
			t.Error("incorrect provider wire request")
		}
		var body struct {
			Model          string             `json:"model"`
			Messages       []services.Message `json:"messages"`
			Stream         bool               `json:"stream"`
			MaxTokens      int                `json:"max_tokens"`
			EnableThinking *bool              `json:"enable_thinking"`
			ResponseFormat struct {
				Type string `json:"type"`
			} `json:"response_format"`
		}
		if json.NewDecoder(r.Body).Decode(&body) != nil || body.Model != "qwen-test" || body.MaxTokens != 256 || body.Stream || body.EnableThinking == nil || *body.EnableThinking || body.ResponseFormat.Type != "json_object" || len(body.Messages) != 1 || body.Messages[0].Content != "Return JSON" {
			t.Error("incorrect model configuration")
		}
		io.WriteString(w, aiResponse(`{"ok":true}`, "stop"))
	}))
	defer server.Close()
	target, _ := url.Parse(server.URL)
	provider, err := NewAlibabaProvider(aiTestConfig(), aiTransport(func(r *http.Request) (*http.Response, error) {
		copy := r.Clone(r.Context())
		copy.URL.Scheme = target.Scheme
		copy.URL.Host = target.Host
		return http.DefaultTransport.RoundTrip(copy)
	}))
	if err != nil {
		t.Fatal(err)
	}
	result, err := provider.ChatCompletion(context.Background(), services.ChatRequest{Messages: []services.Message{{Role: "user", Content: "Return JSON"}}, JSONOutput: true, MaxTokens: 256})
	if err != nil || result.Content != `{"ok":true}` {
		t.Fatal("invalid completion", err)
	}
}
func TestAlibabaFailureClassificationAndRetryBound(t *testing.T) {
	for _, test := range []struct {
		status int
		want   error
		calls  int
	}{{401, services.ErrAIConfiguration, 1}, {403, services.ErrAIConfiguration, 1}, {404, services.ErrAIConfiguration, 1}, {400, services.ErrAIConfiguration, 1}, {429, services.ErrAIRateLimited, 3}, {503, services.ErrAIUnavailable, 3}, {502, services.ErrAIUnavailable, 3}, {302, services.ErrAIUnavailable, 1}} {
		t.Run(http.StatusText(test.status), func(t *testing.T) {
			calls := 0
			p, _ := NewAlibabaProvider(aiTestConfig(), aiTransport(func(r *http.Request) (*http.Response, error) {
				calls++
				return &http.Response{StatusCode: test.status, Header: http.Header{"Retry-After": []string{"0"}}, Body: io.NopCloser(strings.NewReader("private test-secret raw provider details"))}, nil
			}))
			_, err := p.ChatCompletion(context.Background(), services.ChatRequest{Messages: []services.Message{{Role: "user", Content: "Hello"}}})
			if !errors.Is(err, test.want) || calls != test.calls || strings.Contains(err.Error(), "secret") {
				t.Fatal("wrong failure handling", err, calls)
			}
		})
	}
}
func TestAlibabaTransientRecoveryAndCancellation(t *testing.T) {
	var calls atomic.Int32
	p, _ := NewAlibabaProvider(aiTestConfig(), aiTransport(func(r *http.Request) (*http.Response, error) {
		status := 200
		body := aiResponse("OK", "stop")
		if calls.Add(1) == 1 {
			status = 429
			body = "private"
		}
		return &http.Response{StatusCode: status, Header: http.Header{"Retry-After": []string{"0"}}, Body: io.NopCloser(strings.NewReader(body))}, nil
	}))
	if _, err := p.ChatCompletion(context.Background(), services.ChatRequest{Messages: []services.Message{{Role: "user", Content: "Hello"}}}); err != nil || calls.Load() != 2 {
		t.Fatal("retry did not recover", err)
	}
	p, _ = NewAlibabaProvider(aiTestConfig(), aiTransport(func(r *http.Request) (*http.Response, error) { <-r.Context().Done(); return nil, r.Context().Err() }))
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	if _, err := p.ChatCompletion(ctx, services.ChatRequest{Messages: []services.Message{{Role: "user", Content: "Hello"}}}); !errors.Is(err, services.ErrAITimeout) {
		t.Fatal("deadline not respected", err)
	}
	ctx, cancel = context.WithCancel(context.Background())
	cancel()
	if _, err := p.ChatCompletion(ctx, services.ChatRequest{Messages: []services.Message{{Role: "user", Content: "Hello"}}}); !errors.Is(err, context.Canceled) {
		t.Fatal("cancellation not preserved", err)
	}
	p, _ = NewAlibabaProvider(aiTestConfig(), aiTransport(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 429, Header: http.Header{"Retry-After": []string{"120"}}, Body: io.NopCloser(strings.NewReader(""))}, nil
	}))
	ctx, cancel = context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	if _, err := p.ChatCompletion(ctx, services.ChatRequest{Messages: []services.Message{{Role: "user", Content: "Hello"}}}); !errors.Is(err, services.ErrAITimeout) {
		t.Fatal("retry wait ignored deadline", err)
	}
}
func TestAlibabaRejectsInvalidResponses(t *testing.T) {
	for _, body := range []string{`not json`, `{"choices":[]}`, aiResponse("", "stop"), aiResponse("partial", "length"), aiResponse("{}", "tool_calls"), aiResponse("[]", "stop"), aiResponse("null", "stop"), aiResponse("{} trailing", "stop"), `{"error":{"message":"test-secret"},"choices":[]}`, strings.Repeat("x", maxAIResponseBytes+1), `{"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"{}","tool_calls":[{}]}}]}`} {
		p, _ := NewAlibabaProvider(aiTestConfig(), aiTransport(func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body))}, nil
		}))
		_, err := p.ChatCompletion(context.Background(), services.ChatRequest{Messages: []services.Message{{Role: "user", Content: "Return JSON"}}, JSONOutput: true})
		if !errors.Is(err, services.ErrAIInvalidResponse) {
			t.Fatal("invalid response accepted", err)
		}
	}
}
func TestAlibabaRejectsInvalidRequestsWithoutNetwork(t *testing.T) {
	p, _ := NewAlibabaProvider(aiTestConfig(), aiTransport(func(*http.Request) (*http.Response, error) {
		t.Fatal("invalid request reached network")
		return nil, nil
	}))
	for _, request := range []services.ChatRequest{{}, {Messages: []services.Message{{Role: "tool", Content: "x"}}}, {Messages: []services.Message{{Role: "user", Content: ""}}}, {Messages: []services.Message{{Role: "user", Content: strings.Repeat("x", 65537)}}}, {Messages: []services.Message{{Role: "user", Content: "Hello"}}, JSONOutput: true}, {Messages: []services.Message{{Role: "user", Content: "Hello"}}, MaxTokens: 8193}} {
		if _, err := p.ChatCompletion(context.Background(), request); !errors.Is(err, services.ErrAIInvalidRequest) {
			t.Fatal("invalid request accepted", err)
		}
	}
}
func TestAlibabaLiveConnection(t *testing.T) {
	if os.Getenv("ALIBABA_LIVE_TEST") != "1" {
		t.Skip("set ALIBABA_LIVE_TEST=1 and backend AI environment variables for a paid provider smoke check")
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal("configuration invalid")
	}
	p, err := NewAlibabaProvider(cfg.AI, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := (&services.AIService{Provider: p, Model: cfg.AI.Model}).Check(context.Background()); err != nil {
		t.Fatal(err)
	}
}
