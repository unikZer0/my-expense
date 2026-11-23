package services

import (
	"context"
	"errors"
)

var (
	ErrAIConfiguration   = errors.New("AI provider configuration is unavailable or invalid")
	ErrAIUnavailable     = errors.New("AI provider is temporarily unavailable")
	ErrAITimeout         = errors.New("AI request timed out")
	ErrAIRateLimited     = errors.New("AI provider rate limit reached")
	ErrAIInvalidResponse = errors.New("AI provider returned an invalid response")
	ErrAIInvalidRequest  = errors.New("AI request is invalid")
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatRequest struct {
	Messages   []Message
	JSONOutput bool
	MaxTokens  int
}

type ChatResponse struct {
	Content string
}

// Provider isolates application logic from the Alibaba-compatible HTTP client.
// Model responses must be validated before producing an expense draft.
type Provider interface {
	ChatCompletion(context.Context, ChatRequest) (*ChatResponse, error)
}
