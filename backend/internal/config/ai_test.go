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

func TestAIConfigValidatesOpenAIEndpoint(t *testing.T) {
	cfg := AIConfig{
		Provider:   "openai",
		BaseURL:    DefaultOpenAIBaseURL,
		APIKey:     "test-key",
		Model:      "gpt-4o-mini",
		Timeout:    30 * time.Second,
		MaxRetries: 2,
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate() returned error: %v", err)
	}
}

func TestAIConfigRejectsOpenAIWithUntrustedEndpoint(t *testing.T) {
	cfg := AIConfig{
		Provider:   "openai",
		BaseURL:    "https://api.openai.com.attacker.example/v1",
		APIKey:     "test-key",
		Model:      "gpt-4o-mini",
		Timeout:    30 * time.Second,
		MaxRetries: 2,
	}
	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate() expected an error")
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

func TestAIConfigRejectsOpenAIThinkingExtension(t *testing.T) {
	cfg := AIConfig{
		Provider:       "openai",
		BaseURL:        DefaultOpenAIBaseURL,
		APIKey:         "test-key",
		Model:          "gpt-4o-mini",
		Timeout:        30 * time.Second,
		MaxRetries:     2,
		EnableThinking: true,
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
