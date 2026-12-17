package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const (
	DefaultAIBaseURL     = "https://ws-gye7286dcn658fcf.ap-southeast-1.maas.aliyuncs.com/compatible-mode/v1"
	DefaultGeminiBaseURL = "https://generativelanguage.googleapis.com/v1beta/openai"
	DefaultOpenAIBaseURL = "https://api.openai.com/v1"
)

type AIConfig struct {
	Provider       string
	BaseURL        string
	APIKey         string `json:"-"`
	Model          string
	Timeout        time.Duration
	MaxRetries     int
	EnableThinking bool
}

func (c AIConfig) Configured() bool { return c.APIKey != "" && c.Model != "" }
func (c AIConfig) Validate() error {
	if c.Provider != "alibaba" && c.Provider != "gemini" && c.Provider != "openai" {
		return fmt.Errorf("AI_PROVIDER must be alibaba, gemini, or openai")
	}
	u, err := url.Parse(c.BaseURL)
	if err != nil || u.Scheme != "https" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Port() != "" {
		return fmt.Errorf("AI_BASE_URL must be a supported HTTPS URL without credentials, query, fragment, or port")
	}
	if c.Provider == "alibaba" && (u.Path != "/compatible-mode/v1" || !(strings.HasSuffix(u.Hostname(), ".maas.aliyuncs.com") || u.Hostname() == "dashscope-intl.aliyuncs.com" || u.Hostname() == "dashscope.aliyuncs.com")) {
		return fmt.Errorf("AI_BASE_URL must be an Alibaba HTTPS compatible-mode/v1 URL")
	}
	if c.Provider == "gemini" && (u.Hostname() != "generativelanguage.googleapis.com" || u.Path != "/v1beta/openai") {
		return fmt.Errorf("AI_BASE_URL must be https://generativelanguage.googleapis.com/v1beta/openai for Gemini")
	}
	if c.Provider == "openai" && (u.Hostname() != "api.openai.com" || u.Path != "/v1") {
		return fmt.Errorf("AI_BASE_URL must be https://api.openai.com/v1 for OpenAI")
	}
	if c.Provider != "alibaba" && c.EnableThinking {
		return fmt.Errorf("AI_ENABLE_THINKING is only supported by Alibaba")
	}
	if c.Timeout < time.Second || c.Timeout > 120*time.Second {
		return fmt.Errorf("AI_TIMEOUT_SECONDS must be between 1 and 120")
	}
	if c.MaxRetries < 0 || c.MaxRetries > 5 {
		return fmt.Errorf("AI_MAX_RETRIES must be between 0 and 5")
	}
	if len(c.Model) > 200 || strings.ContainsFunc(c.Model, unicode.IsSpace) || strings.ContainsFunc(c.Model, unicode.IsControl) {
		return fmt.Errorf("AI_MODEL must be an exact model identifier without whitespace")
	}
	if strings.ContainsFunc(c.APIKey, unicode.IsSpace) || strings.ContainsFunc(c.APIKey, unicode.IsControl) {
		return fmt.Errorf("AI_API_KEY must not contain whitespace")
	}
	return nil
}
func loadAI() (AIConfig, error) {
	provider := strings.ToLower(strings.TrimSpace(value("AI_PROVIDER", "alibaba")))
	defaultBaseURL := DefaultAIBaseURL
	if provider == "gemini" {
		defaultBaseURL = DefaultGeminiBaseURL
	} else if provider == "openai" {
		defaultBaseURL = DefaultOpenAIBaseURL
	}
	c := AIConfig{Provider: provider, BaseURL: strings.TrimRight(strings.TrimSpace(value("AI_BASE_URL", defaultBaseURL)), "/"), APIKey: strings.TrimSpace(os.Getenv("AI_API_KEY")), Model: strings.TrimSpace(os.Getenv("AI_MODEL"))}
	seconds, err := strconv.Atoi(value("AI_TIMEOUT_SECONDS", "30"))
	if err != nil || seconds < 1 || seconds > 120 {
		return c, fmt.Errorf("AI_TIMEOUT_SECONDS must be an integer between 1 and 120")
	}
	c.Timeout = time.Duration(seconds) * time.Second
	c.MaxRetries, err = strconv.Atoi(value("AI_MAX_RETRIES", "2"))
	if err != nil {
		return c, fmt.Errorf("AI_MAX_RETRIES must be an integer")
	}
	c.EnableThinking, err = strconv.ParseBool(value("AI_ENABLE_THINKING", "false"))
	if err != nil {
		return c, fmt.Errorf("AI_ENABLE_THINKING must be true or false")
	}
	return c, c.Validate()
}
