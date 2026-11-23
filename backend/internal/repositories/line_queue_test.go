package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"myexpense/backend/internal/models"
	"myexpense/backend/internal/services"
	"strings"
	"testing"
	"time"
)

func TestIntegrationLineQueuedEventsCannotMoveToNewAccount(t *testing.T) {
	auth := integrationRepository(t)
	ctx := context.Background()
	repo := &LineRepository{Pool: auth.Pool}
	line := &services.LineService{Repo: repo, Enabled: true}
	first, err := auth.ResolveIdentity(ctx, models.Identity{Provider: "google", Subject: "first-owner", Name: "First"}, "")
	if err != nil {
		t.Fatal(err)
	}
	second, err := auth.ResolveIdentity(ctx, models.Identity{Provider: "google", Subject: "second-owner", Name: "Second"}, "")
	if err != nil {
		t.Fatal(err)
	}
	subject := "U" + strings.Repeat("c", 32)
	link := func(owner string) models.PlatformAccount {
		t.Helper()
		code, err := line.GenerateCode(ctx, owner)
		if err != nil {
			t.Fatal(err)
		}
		a, err := repo.Link(ctx, services.TokenHash("line-link:"+code.Code), subject)
		if err != nil {
			t.Fatal(err)
		}
		return a
	}
	old := link(first.ID)
	for _, kind := range []string{"unfollow", "message"} {
		e := models.LineEvent{ID: "old-" + kind, Type: kind, Timestamp: time.Now().UnixMilli()}
		e.Source.Type = "user"
		e.Source.UserID = subject
		e.Message.Type = "text"
		e.Message.Text = "Old expense 100 LAK"
		if err := repo.Enqueue(ctx, []models.LineEvent{e}); err != nil {
			t.Fatal(err)
		}
	}
	if err := repo.Unlink(ctx, first.ID, old.ID); err != nil {
		t.Fatal(err)
	}
	current := link(second.ID)
	for range 2 {
		job, _, err := repo.Claim(ctx, false)
		if err != nil {
			t.Fatal(err)
		}
		if job.AccountID != old.ID {
			t.Fatal("receipt account binding lost")
		}
		if err := line.ProcessJob(ctx, job); err != nil {
			t.Fatal(err)
		}
	}
	found, err := repo.Resolve(ctx, subject)
	if err != nil || found.ID != current.ID {
		t.Fatal("old event disconnected new account", err)
	}
	var count int
	if err := auth.Pool.QueryRow(ctx, "SELECT count(*) FROM ai_expense_drafts").Scan(&count); err != nil || count != 0 {
		t.Fatal("old expense moved to new account", err)
	}
}

func TestIntegrationLineQueueLeasesAndRetry(t *testing.T) {
	auth := integrationRepository(t)
	ctx := context.Background()
	repo := &LineRepository{Pool: auth.Pool}
	if err := repo.Enqueue(ctx, []models.LineEvent{{ID: "queue-test", Type: "message"}}); err != nil {
		t.Fatal(err)
	}
	first, _, err := repo.Claim(ctx, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := repo.Claim(ctx, false); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal("processing event claimed twice", err)
	}
	if err := repo.Retry(ctx, first.ID, first.Lease, false, "TEST_RETRY", true); err != nil {
		t.Fatal(err)
	}
	if _, err := auth.Pool.Exec(ctx, "UPDATE webhook_events SET available_at=clock_timestamp()-interval '1 second' WHERE id=$1", first.ID); err != nil {
		t.Fatal(err)
	}
	second, _, err := repo.Claim(ctx, false)
	if err != nil || second.Lease == first.Lease || second.Attempts != 2 {
		t.Fatal("retry did not rotate lease", err)
	}
	if err := repo.Complete(ctx, first, nil); !errors.Is(err, models.ErrLineLease) {
		t.Fatal("stale worker completed event", err)
	}
	messages := json.RawMessage(`[{"type":"text","text":"test"}]`)
	if err := repo.Complete(ctx, second, &models.LineDelivery{Subject: "test-subject", Messages: messages}); err != nil {
		t.Fatal(err)
	}
	_, out, err := repo.Claim(ctx, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Retry(ctx, out.ID, out.Lease, true, "RETRY", true); err != nil {
		t.Fatal(err)
	}
	if _, err := auth.Pool.Exec(ctx, "UPDATE line_outbox SET available_at=clock_timestamp()-interval '1 second' WHERE id=$1", out.ID); err != nil {
		t.Fatal(err)
	}
	_, retry, err := repo.Claim(ctx, true)
	if err != nil || retry.ID != out.ID || string(retry.Messages) != string(out.Messages) || retry.Lease == out.Lease {
		t.Fatal("push retry changed key/payload or lease", err)
	}
	if err := repo.Retry(ctx, retry.ID, retry.Lease, true, "PERMANENT", false); err != nil {
		t.Fatal(err)
	}
	var status, payload string
	if err := auth.Pool.QueryRow(ctx, "SELECT status,messages::text FROM line_outbox WHERE id=$1", out.ID).Scan(&status, &payload); err != nil || status != "failed" || payload != "[]" {
		t.Fatal("terminal payload not scrubbed", err)
	}
}
