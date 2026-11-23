package config

import (
	"fmt"
	"os"
	"strings"
	"unicode"
)

type LineConfig struct {
	AccessToken string `json:"-"`
	Secret      string `json:"-"`
	BasicID     string
}

func (c LineConfig) Configured() bool { return c.AccessToken != "" && c.Secret != "" }
func loadLine() (LineConfig, error) {
	c := LineConfig{AccessToken: strings.TrimSpace(os.Getenv("LINE_MESSAGING_ACCESS_TOKEN")), Secret: strings.TrimSpace(os.Getenv("LINE_MESSAGING_SECRET")), BasicID: strings.TrimSpace(os.Getenv("LINE_BOT_BASIC_ID"))}
	for _, v := range []string{c.AccessToken, c.Secret, c.BasicID} {
		if strings.ContainsFunc(v, unicode.IsSpace) || strings.ContainsFunc(v, unicode.IsControl) {
			return c, fmt.Errorf("LINE Messaging settings must not contain whitespace")
		}
	}
	if len(c.BasicID) > 100 || strings.ContainsAny(c.BasicID, "/?#&") {
		return c, fmt.Errorf("LINE_BOT_BASIC_ID must be a public bot ID")
	}
	return c, nil
}
