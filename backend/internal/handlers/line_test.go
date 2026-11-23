package handlers

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"myexpense/backend/internal/services"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLineWebhookChecksSignatureBeforeJSON(t *testing.T) {
	for _, tc := range []struct {
		body, signature string
		enabled         bool
		status          int
	}{
		{"not-json", "", true, 401}, {`{"events":[]}`, "invalid", true, 401},
		{`{"events":[]}`, "", false, 503}, {strings.Repeat("x", (1<<20)+1), "", true, 413},
	} {
		e := New("MyExpense", "https://app.example")
		h := &AuthHandler{Line: &services.LineService{Enabled: tc.enabled, Secret: "test-secret"}}
		e.POST("/webhook", h.lineWebhook)
		r := httptest.NewRequest("POST", "/webhook", strings.NewReader(tc.body))
		r.Header.Set("X-Line-Signature", tc.signature)
		w := httptest.NewRecorder()
		e.ServeHTTP(w, r)
		if w.Code != tc.status {
			t.Fatalf("expected %d got %d", tc.status, w.Code)
		}
	}
	// A valid signature still requires valid JSON; no repository is touched.
	body := "not-json"
	mac := hmac.New(sha256.New, []byte("test-secret"))
	mac.Write([]byte(body))
	e := New("MyExpense", "https://app.example")
	h := &AuthHandler{Line: &services.LineService{Enabled: true, Secret: "test-secret"}}
	e.POST("/webhook", h.lineWebhook)
	r := httptest.NewRequest("POST", "/webhook", strings.NewReader(body))
	r.Header.Set("X-Line-Signature", base64.StdEncoding.EncodeToString(mac.Sum(nil)))
	w := httptest.NewRecorder()
	e.ServeHTTP(w, r)
	if w.Code != 400 {
		t.Fatalf("signed invalid JSON returned %d", w.Code)
	}
}
