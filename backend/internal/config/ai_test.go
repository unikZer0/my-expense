package config

import (
	"testing"
	"time"
)

func TestAIConfigValidatesGeminiCompatibilityEndpoint(t *testing.T) {
	cfg := AIConfig{
		Provider:   "gemini",
		BaseURL:    DefaultGeminiBaseURL,
		APIKey:     "test-key",
		Model:      "gemini-flash-latest",
		Timeout:    30 * time.Second,
		MaxRetries: 2,
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate() returned error: %v", err)
	}
}

func TestAIConfigRejectsGeminiWithAlibabaEndpoint(t *testing.T) {
	cfg := AIConfig{
		Provider:   "gemini",
		BaseURL:    DefaultAIBaseURL,
		APIKey:     "test-key",
		Model:      "gemini-flash-latest",
		Timeout:    30 * time.Second,
		MaxRetries: 2,
	}
	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate() expected an error")
	}
}

func TestAIConfigRejectsGeminiThinkingExtension(t *testing.T) {
	cfg := AIConfig{
		Provider:       "gemini",
		BaseURL:        DefaultGeminiBaseURL,
		APIKey:         "test-key",
		Model:          "gemini-flash-latest",
		Timeout:        30 * time.Second,
		MaxRetries:     2,
		EnableThinking: true,
	}
	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate() expected an error")
	}
}
