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

func TestIntegrationLineIncomeSaveUndoAndRecovery(t *testing.T) {
	auth := integrationRepository(t)
	ctx := context.Background()
	subject := "U" + strings.Repeat("c", 32)
	stranger := "U" + strings.Repeat("f", 32)
	owner, err := auth.ResolveIdentity(ctx, models.Identity{Provider: "line", Subject: subject, Name: "Owner"}, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := auth.ResolveIdentity(ctx, models.Identity{Provider: "line", Subject: stranger, Name: "Other"}, ""); err != nil {
		t.Fatal(err)
	}
	settings := &services.SettingsService{Repo: &SettingsRepository{Pool: auth.Pool}}
	lo := "lo"
	if _, err := settings.Update(ctx, owner.ID, models.SettingsPatch{Language: &lo}); err != nil {
		t.Fatal(err)
	}
	expenses := &services.ExpenseService{Repo: &ExpenseRepository{Pool: auth.Pool}, Settings: settings}
	provider := &parserTestProvider{content: `{"incomes":[{"source":"เงินเดือน","description":"Salary from Employer A","amount":"30000.1234","currency":"THB","income_date":null,"notes":null}]}`}
	incomeRepo := &IncomeRepository{Pool: auth.Pool}
	income := &services.IncomeService{Repo: incomeRepo, Expenses: expenses, Settings: settings, Provider: provider, JSONOutput: true}
	repo := &LineRepository{Pool: auth.Pool}
	line := &services.LineService{Repo: repo, Income: income, Settings: settings, Secret: "messaging-secret", Enabled: true, FrontendURL: "http://localhost:8080"}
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
		job, _, err := repo.Claim(ctx, false)
		if err != nil {
			t.Fatal(err)
		}
		if err := line.ProcessJob(ctx, job); err != nil {
			t.Fatal(err)
		}
		return job
	}
	count := func(table string) int {
		t.Helper()
		var n int
		query := "SELECT count(*) FROM incomes WHERE user_id=$1"
		if table == "expenses" {
			query = "SELECT count(*) FROM expenses WHERE user_id=$1"
		}
		if err := auth.Pool.QueryRow(ctx, query, owner.ID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	process(event("income-follow", "follow", "", subject))
	process(event("income-other-follow", "follow", "", stranger))
	input := event("income-first", "message", "/income เงินเดือน 30000.1234 บาท", subject)
	job := process(input)
	if count("incomes") != 1 || count("expenses") != 0 || provider.calls != 1 {
		t.Fatal("income not saved separately")
	}
	var text string
	var messages []byte
	if err := auth.Pool.QueryRow(ctx, `SELECT messages->0->>'text',messages FROM line_outbox WHERE event_id=$1`, job.ID).Scan(&text, &messages); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(text, "ບັນທຶກລາຍຮັບແລ້ວ:") {
		t.Fatal("saved reply ignored Lao preference", text)
	}
	var payload []struct {
		QuickReply struct {
			Items []struct {
				Action struct{ Type, Data, URI string }
			}
		}
	}
	if err := json.Unmarshal(messages, &payload); err != nil {
		t.Fatal(err)
	}
	token := ""
	for _, button := range payload[0].QuickReply.Items {
		a := button.Action
		if a.Type == "postback" {
			token = a.Data
		}
		if a.Type == "uri" && !strings.Contains(a.URI, "/income?edit=") {
			t.Fatal("Edit targets an expense")
		}
	}
	if !strings.HasPrefix(token, "income-cancel:") {
		t.Fatal("missing income Cancel")
	}
	receive(input)
	if _, _, err := repo.Claim(ctx, false); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal("webhook replay queued", err)
	}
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
	if count("incomes") != 1 || provider.calls != 1 {
		t.Fatal("crash recovery duplicated income or AI calls")
	}
	cancel := event("income-theft", "postback", "", stranger)
	cancel.Postback.Data = token
	process(cancel)
	if count("incomes") != 1 {
		t.Fatal("foreign LINE actor cancelled income")
	}
	today := time.Now().In(time.FixedZone("Bangkok", 7*3600)).Format("2006-01-02")
	if _, err := income.Save(ctx, owner.ID, "", models.IncomePatch{Source: planString("Unrelated gift"), Amount: planString("100"), Date: &today}); err != nil {
		t.Fatal(err)
	}
	cancel.ID = "income-cancel"
	cancel.Source.UserID = subject
	process(cancel)
	cancel.ID = "income-cancel-again"
	process(cancel)
	if count("incomes") != 1 || count("expenses") != 0 {
		t.Fatal("Cancel touched unrelated records")
	}
	// Lao alias follows the same income route; an incomplete batch saves nothing.
	provider.content = `{"incomes":[{"source":"Freelance","amount":"10","currency":"THB","income_date":null,"description":null,"notes":null},{"source":"Unknown amount","amount":null,"currency":"THB","income_date":null,"description":null,"notes":null}]}`
	process(event("income-incomplete", "message", "ລາຍຮັບ ວຽກອິດສະຫຼະ 10 ບາດ", subject))
	if count("incomes") != 1 {
		t.Fatal("incomplete batch partially saved")
	}
	provider.content = `{"incomes":[{"source":"Gift","description":null,"amount":"50.0001","currency":"THB","income_date":null,"notes":null}]}`
	later := process(event("income-later", "message", "รายรับ ของขวัญ 50.0001 บาท", subject))
	if count("incomes") != 2 {
		t.Fatal("Thai income alias not saved")
	}
	if _, err := auth.Pool.Exec(ctx, `UPDATE line_income_actions SET expires_at=clock_timestamp()-interval '1 second' WHERE event_id=$1`, later.ID); err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := auth.Pool.QueryRow(ctx, `SELECT token_hash FROM line_income_actions WHERE event_id=$1 LIMIT 1`, later.ID).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	account, _ := repo.Resolve(ctx, subject)
	if err := incomeRepo.UndoForLine(ctx, owner.ID, account.ID, hash); !errors.Is(err, models.ErrLineAction) || count("incomes") != 2 {
		t.Fatal("expired income action deleted rows", err)
	}
	if err := repo.Unlink(ctx, owner.ID, account.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := incomeRepo.SavedForLine(ctx, owner.ID, later.ID, account.ID); !errors.Is(err, models.ErrIncomeNotFound) {
		t.Fatal("unlinked receipt exposed", err)
	}
}
