package config

import (
	"strings"
	"testing"
)

func TestLineMessagingConfigurationIndependentOfLogin(t *testing.T) {
	t.Setenv("LINE_MESSAGING_ACCESS_TOKEN", "")
	t.Setenv("LINE_MESSAGING_SECRET", "")
	t.Setenv("LINE_BOT_BASIC_ID", "")
	t.Setenv("LINE_LOGIN_CHANNEL_SECRET", "login-only-secret")
	cfg, err := loadLine()
	if err != nil || cfg.Configured() {
		t.Fatal("login secret enabled Messaging", err)
	}
	t.Setenv("LINE_MESSAGING_ACCESS_TOKEN", "messaging-token")
	cfg, err = loadLine()
	if err != nil || cfg.Configured() {
		t.Fatal("missing Messaging secret accepted", err)
	}
	t.Setenv("LINE_MESSAGING_SECRET", "messaging-secret")
	cfg, err = loadLine()
	if err != nil || !cfg.Configured() {
		t.Fatal("Messaging configuration unavailable", err)
	}
	t.Setenv("LINE_MESSAGING_SECRET", "secret\nheader")
	_, err = loadLine()
	if err == nil || strings.Contains(err.Error(), "secret") {
		t.Fatal("unsafe secret accepted or leaked")
	}
}
