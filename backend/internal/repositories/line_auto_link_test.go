package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"myexpense/backend/internal/models"
	"myexpense/backend/internal/services"
)

func TestIntegrationLineAutoConnectVerifiedLogin(t *testing.T) {
	auth := integrationRepository(t)
	ctx := context.Background()
	repo := &LineRepository{Pool: auth.Pool}
	subject := "U" + strings.Repeat("d", 32)
	owner, err := auth.ResolveIdentity(ctx, models.Identity{Provider: "google", Subject: "existing-google", Name: "Owner"}, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = auth.ResolveIdentity(ctx, models.Identity{Provider: "line", Subject: subject, Name: "Owner"}, owner.ID); err != nil {
		t.Fatal(err)
	}
	settings := &services.SettingsService{Repo: &SettingsRepository{Pool: auth.Pool}}
	provider := &parserTestProvider{content: parserValidJSON}
	parser := &services.AIParserService{Provider: provider, Drafts: &AIDraftRepository{Pool: auth.Pool}, Settings: settings, Categories: &services.CategoryService{Repo: &CategoryRepository{Pool: auth.Pool}}, Expenses: &services.ExpenseService{Repo: &ExpenseRepository{Pool: auth.Pool}, Settings: settings}, JSONOutput: true}
	line := &services.LineService{Repo: repo, Parser: parser, Settings: settings, Secret: "messaging-secret", Enabled: true, FrontendURL: "http://localhost:8080"}
	event := func(id, kind, sourceType, source string) models.LineEvent {
		e := models.LineEvent{ID: id, Type: kind, Timestamp: time.Now().UnixMilli()}
		e.Source.Type = sourceType
		e.Source.UserID = source
		e.Message.Type = "text"
		e.Message.Text = "Lunch 80 THB"
		return e
	}
	receive := func(e models.LineEvent) models.LineJob {
		t.Helper()
		body, _ := json.Marshal(map[string]any{"events": []models.LineEvent{e}})
		if err := line.Receive(ctx, body, signLine(body)); err != nil {
			t.Fatal(err)
		}
		j, _, err := repo.Claim(ctx, false)
		if err != nil {
			t.Fatal(err)
		}
		return j
	}
	process := func(e models.LineEvent) models.LineJob {
		t.Helper()
		j := receive(e)
		if err := line.ProcessJob(ctx, j); err != nil {
			t.Fatal(err)
		}
		return j
	}
	// No group or unknown-subject enrollment and no new bot-only user.
	process(event("group", "message", "group", subject))
	process(event("unknown", "follow", "user", "U"+strings.Repeat("e", 32)))
	if _, err := repo.Resolve(ctx, subject); !errors.Is(err, models.ErrLineNotLinked) {
		t.Fatal("group enrolled identity", err)
	}
	var users int
	if err := auth.Pool.QueryRow(ctx, "SELECT count(*) FROM users").Scan(&users); err != nil || users != 1 {
		t.Fatal("created separate bot account", err)
	}
	// The first expense binds to the existing account at receipt and parses once.
	first := process(event("first-expense", "message", "user", subject))
	account, err := repo.Resolve(ctx, subject)
	if err != nil || account.UserID != owner.ID || first.AccountID != account.ID || first.OwnerID != owner.ID {
		t.Fatal("did not bind verified owner at receipt", err)
	}
	var drafts, expenses int
	if err := auth.Pool.QueryRow(ctx, "SELECT count(*) FROM ai_expense_drafts WHERE user_id=$1", owner.ID).Scan(&drafts); err != nil || drafts != 1 || provider.calls != 1 {
		t.Fatal("first expense not parsed exactly once", err)
	}
	if err := auth.Pool.QueryRow(ctx, "SELECT count(*) FROM expenses WHERE user_id=$1", owner.ID).Scan(&expenses); err != nil || expenses != 0 {
		t.Fatal("auto-connect saved unreviewed expense", err)
	}
	// Disconnect cannot be undone by more messages or a delayed old follow.
	oldFollow := event("old-follow", "follow", "user", subject)
	if err := repo.Unlink(ctx, owner.ID, account.ID); err != nil {
		t.Fatal(err)
	}
	process(event("after-disconnect", "message", "user", subject))
	process(oldFollow)
	if _, err := repo.Resolve(ctx, subject); !errors.Is(err, models.ErrLineNotLinked) {
		t.Fatal("manual disconnect did not persist", err)
	}
	// Adding/unblocking again is explicit consent to reconnect, without a code.
	follow := event("new-follow", "follow", "user", subject)
	var dbNow time.Time
	auth.Pool.QueryRow(ctx, "SELECT clock_timestamp()").Scan(&dbNow)
	follow.Timestamp = dbNow.Add(time.Second).UnixMilli()
	process(follow)
	renewed, err := repo.Resolve(ctx, subject)
	if err != nil || renewed.UserID != owner.ID || renewed.ID == account.ID {
		t.Fatal("fresh follow did not reconnect", err)
	}
	if provider.calls != 1 {
		t.Fatal("follow reached AI")
	}
}
