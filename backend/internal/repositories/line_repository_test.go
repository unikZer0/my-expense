package repositories

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"myexpense/backend/internal/models"
	"myexpense/backend/internal/services"
)

func signLine(body []byte) string {
	mac := hmac.New(sha256.New, []byte("messaging-secret"))
	mac.Write(body)
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func TestIntegrationLineImmediateSaveUndoAndRetry(t *testing.T) {
	auth := integrationRepository(t)
	ctx := context.Background()
	subject := "U" + strings.Repeat("a", 32)
	stranger := "U" + strings.Repeat("b", 32)
	owner, err := auth.ResolveIdentity(ctx, models.Identity{Provider: "line", Subject: subject, Name: "Owner"}, "")
	if err != nil {
		t.Fatal(err)
	}
	other, err := auth.ResolveIdentity(ctx, models.Identity{Provider: "line", Subject: stranger, Name: "Other"}, "")
	if err != nil {
		t.Fatal(err)
	}
	settings := &services.SettingsService{Repo: &SettingsRepository{Pool: auth.Pool}}
	provider := &parserTestProvider{content: strings.ReplaceAll(parserValidJSON, `"amount":null`, `"amount":"120.0001"`)}
	provider.content = strings.Replace(provider.content, `"suggested_category":"Unknown"`, `"suggested_category":"Transport"`, 1)
	drafts := &AIDraftRepository{Pool: auth.Pool}
	repo := &LineRepository{Pool: auth.Pool}
	parser := &services.AIParserService{Provider: provider, Drafts: drafts, Settings: settings, Categories: &services.CategoryService{Repo: &CategoryRepository{Pool: auth.Pool}}, Expenses: &services.ExpenseService{Repo: &ExpenseRepository{Pool: auth.Pool}, Settings: settings}, JSONOutput: true}
	line := &services.LineService{Repo: repo, Parser: parser, Settings: settings, Secret: "messaging-secret", Enabled: true, FrontendURL: "http://localhost:8080"}
	event := func(id, kind, text, source string) models.LineEvent {
		e := models.LineEvent{ID: id, Type: kind, Timestamp: time.Now().UnixMilli()}
		e.Source.Type = "user"
		e.Source.UserID = source
		e.Message.Type = "text"
		e.Message.Text = text
		return e
	}
	receive := func(e models.LineEvent) {
		t.Helper()
		raw, _ := json.Marshal(map[string]any{"events": []models.LineEvent{e}})
		if err := line.Receive(ctx, raw, signLine(raw)); err != nil {
			t.Fatal(err)
		}
	}
	process := func(e models.LineEvent) models.LineJob {
		t.Helper()
		receive(e)
		j, _, err := repo.Claim(ctx, false)
		if err != nil {
			t.Fatal(err)
		}
		if err := line.ProcessJob(ctx, j); err != nil {
			t.Fatal(err)
		}
		return j
	}
	count := func() int {
		t.Helper()
		var n int
		if err := auth.Pool.QueryRow(ctx, "SELECT count(*) FROM expenses WHERE user_id=$1", owner.ID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	type action struct{ Type, Data, URI string }
	buttons := func(j models.LineJob) []action {
		t.Helper()
		var raw []byte
		if err := auth.Pool.QueryRow(ctx, "SELECT messages FROM line_outbox WHERE event_id=$1", j.ID).Scan(&raw); err != nil {
			t.Fatal(err)
		}
		var msg []struct {
			Text       string
			QuickReply struct{ Items []struct{ Action action } }
		}
		if err := json.Unmarshal(raw, &msg); err != nil {
			t.Fatal(err)
		}
		var result []action
		for _, item := range msg[0].QuickReply.Items {
			result = append(result, item.Action)
		}
		return result
	}
	token := func(j models.LineJob) string {
		t.Helper()
		for _, a := range buttons(j) {
			if strings.HasPrefix(a.Data, "cancel:") {
				return a.Data
			}
		}
		t.Fatal("missing Cancel")
		return ""
	}
	process(event("follow", "follow", "", subject))
	process(event("other-follow", "follow", "", stranger))
	body := []byte(`{"events":[]}`)
	if err := line.Receive(ctx, append(body, ' '), signLine(body)); !errors.Is(err, models.ErrUnauthorized) {
		t.Fatal("tampered signature accepted", err)
	}
	input := event("expense", "message", "Lunch 80.1234 LAK, taxi 120.0001 LAK", subject)
	job := process(input)
	if provider.calls != 1 || count() != 2 {
		t.Fatal("complete message did not save immediately")
	}
	var draftID string
	if err := auth.Pool.QueryRow(ctx, "SELECT draft_id::text FROM webhook_events WHERE id=$1", job.ID).Scan(&draftID); err != nil {
		t.Fatal(err)
	}
	account, err := repo.Resolve(ctx, subject)
	if err != nil {
		t.Fatal(err)
	}
	batch, err := drafts.GetSavedForPlatform(ctx, owner.ID, draftID, account.ID)
	if err != nil || len(batch.Expenses) != 2 {
		t.Fatal("saved receipt missing", err)
	}
	for _, a := range buttons(job) {
		if strings.HasPrefix(a.Data, "confirm:") {
			t.Fatal("second Save action still exists")
		}
		if a.Type == "uri" && !strings.Contains(a.URI, "/expenses/") {
			t.Fatal("Edit did not target saved expense")
		}
	}
	receive(input)
	if _, _, err := repo.Claim(ctx, false); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal("duplicate webhook queued", err)
	}
	// Simulate a crash after the financial commit but before the final queue ack.
	raw, _ := json.Marshal(input)
	if _, err := auth.Pool.Exec(ctx, "UPDATE webhook_events SET status='pending',payload=$2::jsonb,available_at=clock_timestamp() WHERE id=$1", job.ID, raw); err != nil {
		t.Fatal(err)
	}
	retry, _, err := repo.Claim(ctx, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := line.ProcessJob(ctx, retry); err != nil {
		t.Fatal(err)
	}
	if count() != 2 || provider.calls != 1 {
		t.Fatal("worker retry repeated parse or financial write")
	}
	cancel := event("foreign-cancel", "postback", "", stranger)
	cancel.Postback.Data = token(job)
	process(cancel)
	if count() != 2 {
		t.Fatal("foreign actor undid expenses")
	}
	otherAccount, _ := repo.Resolve(ctx, stranger)
	if _, err := drafts.GetSavedForPlatform(ctx, other.ID, draftID, otherAccount.ID); !errors.Is(err, models.ErrAIDraftNotFound) {
		t.Fatal("foreign saved receipt exposed", err)
	}
	var unrelated string
	if err := auth.Pool.QueryRow(ctx, `INSERT INTO expenses(user_id,amount,currency,description,category_id,expense_date,notes) SELECT user_id,amount,currency,'Unrelated',category_id,expense_date,notes FROM expenses WHERE user_id=$1 LIMIT 1 RETURNING id::text`, owner.ID).Scan(&unrelated); err != nil {
		t.Fatal(err)
	}
	cancel.ID = "cancel"
	cancel.Source.UserID = subject
	process(cancel)
	if count() != 1 {
		t.Fatal("Cancel did not undo only its own batch")
	}
	cancel.ID = "cancel-repeated"
	process(cancel)
	if count() != 1 {
		t.Fatal("repeated Cancel affected unrelated expenses")
	}
	batch, err = drafts.GetSavedForPlatform(ctx, owner.ID, draftID, account.ID)
	if err != nil || !batch.Undone {
		t.Fatal("undo receipt missing", err)
	}
	// Incomplete input stays editable and never inserts a partial batch.
	provider.content = parserValidJSON
	incomplete := process(event("incomplete", "message", "Taxi unknown amount", subject))
	if count() != 1 {
		t.Fatal("incomplete draft saved")
	}
	for _, a := range buttons(incomplete) {
		if strings.HasPrefix(a.Data, "confirm:") {
			t.Fatal("incomplete draft offered Save")
		}
	}
	// An expired undo cannot remove previously saved rows.
	provider.content = strings.ReplaceAll(parserValidJSON, `"amount":null`, `"amount":"120.0001"`)
	provider.content = strings.Replace(provider.content, `"suggested_category":"Unknown"`, `"suggested_category":"Transport"`, 1)
	later := process(event("later", "message", "Lunch 80 LAK", subject))
	var laterDraft string
	auth.Pool.QueryRow(ctx, "SELECT draft_id::text FROM webhook_events WHERE id=$1", later.ID).Scan(&laterDraft)
	auth.Pool.Exec(ctx, "UPDATE ai_expense_drafts SET expires_at=clock_timestamp()-interval '1 second' WHERE id=$1", laterDraft)
	if err := drafts.CancelForPlatform(ctx, owner.ID, laterDraft, account.ID); !errors.Is(err, models.ErrAIDraftExpired) || count() != 3 {
		t.Fatal("expired undo deleted rows", err)
	}
	if err := repo.Unlink(ctx, owner.ID, account.ID); err != nil {
		t.Fatal(err)
	}
	if err := drafts.CancelForPlatform(ctx, owner.ID, laterDraft, account.ID); !errors.Is(err, models.ErrLineNotLinked) {
		t.Fatal("unlinked actor retained undo access", err)
	}
}
