package config

import (
	"strings"
	"testing"
)

func TestAIConfiguration(t *testing.T) {
	for _, test := range []struct {
		name, key, value string
		valid            bool
	}{
		{"disabled", "AI_API_KEY", "", true}, {"model", "AI_MODEL", "qwen3.8-27b", true}, {"no retries", "AI_MAX_RETRIES", "0", true},
		{"provider", "AI_PROVIDER", "openai", false}, {"insecure", "AI_BASE_URL", "http://dashscope-intl.aliyuncs.com/compatible-mode/v1", false},
		{"non alibaba", "AI_BASE_URL", "https://api.openai.com/compatible-mode/v1", false}, {"query", "AI_BASE_URL", DefaultAIBaseURL + "?token=secret", false},
		{"credentials", "AI_BASE_URL", "https://secret@dashscope-intl.aliyuncs.com/compatible-mode/v1", false},
		{"suffix spoof", "AI_BASE_URL", "https://dashscope-intl.aliyuncs.com.evil.example/compatible-mode/v1", false},
		{"wrong path", "AI_BASE_URL", DefaultAIBaseURL + "/chat/completions", false}, {"trailing slash", "AI_BASE_URL", DefaultAIBaseURL + "/", true},
		{"timeout zero", "AI_TIMEOUT_SECONDS", "0", false}, {"timeout huge", "AI_TIMEOUT_SECONDS", "9223372036854775807", false}, {"timeout invalid", "AI_TIMEOUT_SECONDS", "bad", false},
		{"negative retries", "AI_MAX_RETRIES", "-1", false}, {"excess retries", "AI_MAX_RETRIES", "6", false}, {"thinking", "AI_ENABLE_THINKING", "true", true}, {"thinking invalid", "AI_ENABLE_THINKING", "bad", false},
		{"model whitespace", "AI_MODEL", "bad model", false}, {"key newline", "AI_API_KEY", "secret\nheader", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			for key, value := range map[string]string{"AI_PROVIDER": "alibaba", "AI_BASE_URL": DefaultAIBaseURL, "AI_API_KEY": "", "AI_MODEL": "", "AI_TIMEOUT_SECONDS": "30", "AI_MAX_RETRIES": "2", "AI_ENABLE_THINKING": "false"} {
				t.Setenv(key, value)
			}
			t.Setenv(test.key, test.value)
			cfg, err := loadAI()
			if (err == nil) != test.valid {
				t.Fatalf("unexpected validation %v", err)
			}
			if err != nil && strings.Contains(err.Error(), "secret") {
				t.Fatal("credential leaked")
			}
			if err == nil && cfg.Configured() {
				t.Fatal("missing key should disable provider")
			}
		})
	}
}
