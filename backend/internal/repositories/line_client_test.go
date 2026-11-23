package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"myexpense/backend/internal/models"
	"net/http"
	"strings"
	"testing"
)

type lineTransport func(*http.Request) (*http.Response, error)

func (f lineTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestLinePushRetryAndCredentialBoundary(t *testing.T) {
	for _, tc := range []struct {
		status   int
		accepted string
		want     error
	}{
		{200, "", nil}, {409, "previous-request", nil}, {409, "", models.ErrLineDeliveryPermanent},
		{429, "", models.ErrLineDelivery}, {503, "", models.ErrLineDelivery},
		{401, "", models.ErrLineDeliveryPermanent}, {302, "", models.ErrLineDeliveryPermanent},
	} {
		calls := 0
		client := NewLineClient("test-token", lineTransport(func(r *http.Request) (*http.Response, error) {
			calls++
			if r.URL.String() != "https://api.line.me/v2/bot/message/push" || r.Header.Get("Authorization") != "Bearer test-token" || r.Header.Get("X-Line-Retry-Key") != "same-retry-key" {
				t.Fatal("incorrect transport boundary")
			}
			var body struct {
				To       string
				Messages []map[string]string
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.To != "private-user" || len(body.Messages) != 1 {
				t.Fatal("incorrect recipient or payload", err)
			}
			header := make(http.Header)
			header.Set("Location", "https://untrusted.invalid")
			header.Set("X-Line-Accepted-Request-Id", tc.accepted)
			return &http.Response{StatusCode: tc.status, Header: header, Body: io.NopCloser(strings.NewReader("private provider details"))}, nil
		}))
		err := client.Push(context.Background(), "private-user", "same-retry-key", json.RawMessage(`[{"type":"text","text":"review first"}]`))
		if !errors.Is(err, tc.want) || calls != 1 {
			t.Fatalf("status %d: got %v, calls %d", tc.status, err, calls)
		}
	}
}
