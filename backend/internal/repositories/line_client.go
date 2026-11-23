package repositories

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"myexpense/backend/internal/models"
	"net/http"
	"time"
)

type LineClient struct {
	token  string
	client *http.Client
}

func NewLineClient(token string, transport http.RoundTripper) *LineClient {
	if transport == nil {
		transport = http.DefaultTransport
	}
	return &LineClient{token: token, client: &http.Client{Transport: transport, Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}
func (c *LineClient) Push(ctx context.Context, subject, retryKey string, messages json.RawMessage) error {
	if c.token == "" {
		return models.ErrLineUnavailable
	}
	body, err := json.Marshal(struct {
		To       string          `json:"to"`
		Messages json.RawMessage `json:"messages"`
	}{subject, messages})
	if err != nil {
		return models.ErrLineDeliveryPermanent
	}
	request, err := http.NewRequestWithContext(ctx, "POST", "https://api.line.me/v2/bot/message/push", bytes.NewReader(body))
	if err != nil {
		return models.ErrLineDeliveryPermanent
	}
	request.Header.Set("Authorization", "Bearer "+c.token)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Line-Retry-Key", retryKey)
	response, err := c.client.Do(request)
	if err != nil {
		return models.ErrLineDelivery
	}
	defer response.Body.Close()
	io.Copy(io.Discard, io.LimitReader(response.Body, 4096))
	if response.StatusCode >= 200 && response.StatusCode < 300 {
		return nil
	}
	if response.StatusCode == 409 && response.Header.Get("X-Line-Accepted-Request-Id") != "" {
		return nil
	}
	if response.StatusCode == 429 || response.StatusCode >= 500 {
		return models.ErrLineDelivery
	}
	return models.ErrLineDeliveryPermanent
}
