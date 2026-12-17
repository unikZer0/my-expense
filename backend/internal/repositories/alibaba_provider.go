package repositories

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"math/rand/v2"
	"myexpense/backend/internal/config"
	"myexpense/backend/internal/services"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const maxAIResponseBytes = 1 << 20

type AlibabaProvider struct {
	cfg    config.AIConfig
	client *http.Client
}

var _ services.Provider = (*AlibabaProvider)(nil)

// NewCompatibleAIProvider creates a Chat Completions provider for Alibaba, Gemini, or OpenAI.
// Transport injection permits offline HTTP tests; production uses the standard TLS transport.
func NewCompatibleAIProvider(cfg config.AIConfig, transport http.RoundTripper) (*AlibabaProvider, error) {
	if err := cfg.Validate(); err != nil {
		return nil, services.ErrAIConfiguration
	}
	if transport == nil {
		transport = http.DefaultTransport
	}
	return &AlibabaProvider{cfg: cfg, client: &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}

// NewAlibabaProvider is retained for callers that still use the original name.
func NewAlibabaProvider(cfg config.AIConfig, transport http.RoundTripper) (*AlibabaProvider, error) {
	return NewCompatibleAIProvider(cfg, transport)
}
func aiContextError(ctx context.Context) error {
	if errors.Is(ctx.Err(), context.Canceled) {
		return context.Canceled
	}
	return services.ErrAITimeout
}
func (p *AlibabaProvider) ChatCompletion(parent context.Context, input services.ChatRequest) (*services.ChatResponse, error) {
	if !p.cfg.Configured() {
		return nil, services.ErrAIConfiguration
	}
	if len(input.Messages) == 0 || len(input.Messages) > 32 || input.MaxTokens < 0 || input.MaxTokens > 8192 || (input.JSONOutput && p.cfg.EnableThinking) {
		return nil, services.ErrAIInvalidRequest
	}
	size := 0
	jsonInstruction := false
	user := false
	for _, message := range input.Messages {
		if (message.Role != "system" && message.Role != "user" && message.Role != "assistant") || strings.TrimSpace(message.Content) == "" || !utf8.ValidString(message.Content) {
			return nil, services.ErrAIInvalidRequest
		}
		size += len(message.Content)
		jsonInstruction = jsonInstruction || strings.Contains(strings.ToLower(message.Content), "json")
		user = user || message.Role == "user"
	}
	if !user || size > 64*1024 || (input.JSONOutput && !jsonInstruction) {
		return nil, services.ErrAIInvalidRequest
	}
	tokens := input.MaxTokens
	if tokens == 0 {
		tokens = 4096
	}
	payload := struct {
		Model          string             `json:"model"`
		Messages       []services.Message `json:"messages"`
		Stream         bool               `json:"stream"`
		MaxTokens      int                `json:"max_tokens"`
		EnableThinking bool               `json:"enable_thinking,omitempty"`
		ResponseFormat any                `json:"response_format,omitempty"`
	}{Model: p.cfg.Model, Messages: input.Messages, MaxTokens: tokens, EnableThinking: p.cfg.EnableThinking}
	if input.JSONOutput {
		payload.ResponseFormat = map[string]string{"type": "json_object"}
	}
	body, _ := json.Marshal(payload)
	ctx, cancel := context.WithTimeout(parent, p.cfg.Timeout)
	defer cancel()
	for attempt := 0; attempt <= p.cfg.MaxRetries; attempt++ {
		if ctx.Err() != nil {
			return nil, aiContextError(ctx)
		}
		request, err := http.NewRequestWithContext(ctx, http.MethodPost, p.cfg.BaseURL+"/chat/completions", bytes.NewReader(body))
		if err != nil {
			return nil, services.ErrAIConfiguration
		}
		request.Header.Set("Authorization", "Bearer "+p.cfg.APIKey)
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("Accept", "application/json")
		response, err := p.client.Do(request)
		retryAfter := ""
		failure := services.ErrAIUnavailable
		retry := false
		if err != nil {
			if ctx.Err() != nil {
				return nil, aiContextError(ctx)
			}
			retry = true
		} else {
			retryAfter = response.Header.Get("Retry-After")
			if response.StatusCode == http.StatusOK {
				data, readErr := io.ReadAll(io.LimitReader(response.Body, maxAIResponseBytes+1))
				response.Body.Close()
				if ctx.Err() != nil {
					return nil, aiContextError(ctx)
				}
				if readErr != nil {
					return nil, services.ErrAIUnavailable
				}
				if len(data) > maxAIResponseBytes {
					return nil, services.ErrAIInvalidResponse
				}
				return validateAIResponse(data, input.JSONOutput)
			}
			// Never retain, log, or return an upstream error body (it can contain prompts or credentials).
			response.Body.Close()
			switch response.StatusCode {
			case 400, 401, 403, 404:
				failure = services.ErrAIConfiguration
			case 429:
				failure = services.ErrAIRateLimited
				retry = true
			case 408, 500, 502, 503, 504:
				retry = true
			}
		}
		if !retry || attempt == p.cfg.MaxRetries {
			return nil, failure
		}
		delay := time.Duration(250*(1<<attempt)+rand.IntN(125)) * time.Millisecond
		if seconds, err := strconv.Atoi(retryAfter); err == nil && seconds >= 0 {
			if seconds > 120 {
				return nil, failure
			}
			delay = time.Duration(seconds) * time.Second
		} else if date, err := http.ParseTime(retryAfter); err == nil {
			delay = max(0, time.Until(date))
			if delay > 120*time.Second {
				return nil, failure
			}
		}
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, aiContextError(ctx)
		case <-timer.C:
		}
	}
	return nil, services.ErrAIUnavailable
}
func validateAIResponse(data []byte, jsonOutput bool) (*services.ChatResponse, error) {
	if !utf8.Valid(data) {
		return nil, services.ErrAIInvalidResponse
	}
	var envelope struct {
		Error   json.RawMessage `json:"error"`
		Choices []struct {
			FinishReason string `json:"finish_reason"`
			Message      struct {
				Role      string          `json:"role"`
				Content   string          `json:"content"`
				ToolCalls json.RawMessage `json:"tool_calls"`
				Refusal   json.RawMessage `json:"refusal"`
			} `json:"message"`
		} `json:"choices"`
	}
	if json.Unmarshal(data, &envelope) != nil || len(envelope.Choices) != 1 || (len(envelope.Error) > 0 && string(envelope.Error) != "null") {
		return nil, services.ErrAIInvalidResponse
	}
	choice := envelope.Choices[0]
	message := choice.Message
	content := strings.TrimSpace(message.Content)
	if choice.FinishReason != "stop" || message.Role != "assistant" || content == "" || len(content) > 64*1024 || !utf8.ValidString(content) || (len(message.ToolCalls) > 0 && string(message.ToolCalls) != "null" && string(message.ToolCalls) != "[]") || (len(message.Refusal) > 0 && string(message.Refusal) != "null" && string(message.Refusal) != `""`) {
		return nil, services.ErrAIInvalidResponse
	}
	if jsonOutput {
		var object map[string]json.RawMessage
		if json.Unmarshal([]byte(content), &object) != nil || object == nil {
			return nil, services.ErrAIInvalidResponse
		}
	}
	return &services.ChatResponse{Content: content}, nil
}
