package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"myexpense/backend/internal/models"
	"myexpense/backend/internal/services"
	"strings"
	"sync"
	"testing"
)

type parserTestProvider struct {
	content string
	err     error
	request services.ChatRequest
	calls   int
}

func (p *parserTestProvider) ChatCompletion(_ context.Context, r services.ChatRequest) (*services.ChatResponse, error) {
	p.calls++
	p.request = r
	return &services.ChatResponse{Content: p.content}, p.err
}
func parserString(v string) *string { return &v }

const parserValidJSON = `{"expenses":[{"description":"Lunch","amount":"80.1234","currency":"LAK","suggested_category":"Food","expense_date":"2026-11-05","notes":"Review note"},{"description":"Taxi","amount":null,"currency":"LAK","suggested_category":"Unknown","expense_date":"2026-11-05","notes":null}]}`

func TestIntegrationAIParseReviewAtomicConfirmation(t *testing.T) {
	auth := integrationRepository(t)
	ctx := context.Background()
	owner, err := auth.ResolveIdentity(ctx, models.Identity{Provider: "google", Subject: "ai-owner", Name: "Owner"}, "")
	if err != nil {
		t.Fatal(err)
	}
	other, err := auth.ResolveIdentity(ctx, models.Identity{Provider: "line", Subject: "ai-other", Name: "Other"}, "")
	if err != nil {
		t.Fatal(err)
	}
	settings := &services.SettingsService{Repo: &SettingsRepository{Pool: auth.Pool}}
	if _, err := settings.Update(ctx, owner.ID, models.SettingsPatch{Currency: parserString("LAK")}); err != nil {
		t.Fatal(err)
	}
	categories := &services.CategoryService{Repo: &CategoryRepository{Pool: auth.Pool}}
	expenses := &services.ExpenseService{Repo: &ExpenseRepository{Pool: auth.Pool}, Settings: settings}
	repo := &AIDraftRepository{Pool: auth.Pool}
	provider := &parserTestProvider{content: parserValidJSON}
	parser := &services.AIParserService{Provider: provider, Drafts: repo, Settings: settings, Categories: categories, Expenses: expenses, JSONOutput: true}
	draft, err := parser.Parse(ctx, owner.ID, "ข้าว 80.1234 กีบ แท็กซี่ไม่ทราบราคา")
	if err != nil {
		t.Fatal(err)
	}
	if !draft.RequiresConfirmation || draft.ID == "" || draft.Timezone != "Asia/Bangkok" || len(draft.Expenses) != 2 || draft.Expenses[1].Amount != nil || draft.Expenses[1].CategoryID != nil || len(draft.Expenses[1].UnresolvedFields) != 2 {
		t.Fatalf("unresolved fields were invented: %+v", draft)
	}
	if !provider.request.JSONOutput || len(provider.request.Messages) != 2 || !strings.Contains(provider.request.Messages[0].Content, `"default_currency":"LAK"`) {
		t.Fatal("missing backend context")
	}
	count := func() int {
		t.Helper()
		var n int
		if err := auth.Pool.QueryRow(ctx, "SELECT count(*) FROM expenses WHERE user_id=$1", owner.ID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if count() != 0 {
		t.Fatal("parse saved financial data")
	}
	category := *draft.Expenses[0].CategoryID
	rows := []models.ExpensePatch{{Description: parserString("Lunch reviewed"), Amount: parserString("80.1234"), Currency: parserString("LAK"), CategoryID: &category, ExpenseDate: parserString("2026-11-05")}, {Description: parserString("Taxi reviewed"), Amount: parserString("120.0001"), Currency: parserString("LAK"), CategoryID: &category, ExpenseDate: parserString("2026-11-05")}}
	if _, err := parser.Confirm(ctx, other.ID, models.AIConfirmRequest{DraftID: draft.ID, Expenses: rows}); !errors.Is(err, models.ErrAIDraftNotFound) {
		t.Fatal("foreign draft accepted", err)
	}
	invalid := append([]models.ExpensePatch(nil), rows...)
	invalid[1].Amount = parserString("0")
	if _, err := parser.Confirm(ctx, owner.ID, models.AIConfirmRequest{DraftID: draft.ID, Expenses: invalid}); err == nil || count() != 0 {
		t.Fatal("invalid batch partially saved")
	}
	foreignName := "Foreign"
	foreignCategory, err := categories.Save(ctx, other.ID, "", models.CategoryPatch{Name: &foreignName})
	if err != nil {
		t.Fatal(err)
	}
	invalid = append([]models.ExpensePatch(nil), rows...)
	invalid[1].CategoryID = &foreignCategory.ID
	if _, err := parser.Confirm(ctx, owner.ID, models.AIConfirmRequest{DraftID: draft.ID, Expenses: invalid}); !errors.Is(err, models.ErrExpenseCategory) || count() != 0 {
		t.Fatal("foreign category accepted or partially saved", err)
	}
	// Bypass service validation to force an error on the second SQL insert, proving transaction rollback.
	invalid = append([]models.ExpensePatch(nil), rows...)
	invalid[0].ExpenseDate = parserString("2026-11-04T17:00:00Z")
	invalid[1].ExpenseDate = parserString("2026-11-04T17:00:00Z")
	invalid[1].Amount = parserString("0")
	if _, err := repo.Confirm(ctx, owner.ID, draft.ID, invalid); err == nil || count() != 0 {
		t.Fatal("SQL failure partially saved batch")
	}
	if _, err := settings.Update(ctx, owner.ID, models.SettingsPatch{Timezone: parserString("America/New_York")}); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	results := make(chan error, 2)
	start := make(chan struct{})
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, err := parser.Confirm(ctx, owner.ID, models.AIConfirmRequest{DraftID: draft.ID, Expenses: rows})
			results <- err
		}()
	}
	close(start)
	wg.Wait()
	close(results)
	success, duplicate := 0, 0
	for err := range results {
		if err == nil {
			success++
		} else if errors.Is(err, models.ErrAIDraftConfirmed) {
			duplicate++
		} else {
			t.Fatal(err)
		}
	}
	if success != 1 || duplicate != 1 || count() != 2 {
		t.Fatal("duplicate confirmation created expenses", success, duplicate, count())
	}
	list, err := expenses.List(ctx, owner.ID, map[string]string{"search": "Lunch reviewed"})
	if err != nil || list.Total != 1 || list.Items[0].Amount != "80.1234" || list.Items[0].Currency != "LAK" || list.Items[0].ExpenseDate.UTC().Format("2006-01-02T15:04:05Z") != "2026-11-04T17:00:00Z" {
		t.Fatal("confirmation changed precision, currency, or original draft timezone", err)
	}
	if _, err := parser.Confirm(ctx, owner.ID, models.AIConfirmRequest{DraftID: draft.ID, Expenses: rows}); !errors.Is(err, models.ErrAIDraftConfirmed) {
		t.Fatal("replay accepted", err)
	}
	expired, err := parser.Parse(ctx, owner.ID, "Lunch 80 LAK")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := auth.Pool.Exec(ctx, "UPDATE ai_expense_drafts SET expires_at=now()-interval '1 second' WHERE id=$1", expired.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := parser.Confirm(ctx, owner.ID, models.AIConfirmRequest{DraftID: expired.ID, Expenses: rows}); !errors.Is(err, models.ErrAIDraftExpired) || count() != 2 {
		t.Fatal("expired draft saved expenses", err)
	}
	if _, err := (&UserRepository{Pool: auth.Pool}).RequestDeletion(ctx, owner.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Create(ctx, owner.ID, "Asia/Bangkok", draft.Expenses); !errors.Is(err, models.ErrUnauthorized) {
		t.Fatal("inactive account got draft", err)
	}
}
func TestIntegrationAIRejectsMalformedAndInventedFields(t *testing.T) {
	auth := integrationRepository(t)
	ctx := context.Background()
	owner, err := auth.ResolveIdentity(ctx, models.Identity{Provider: "google", Subject: "ai-invalid", Name: "Owner"}, "")
	if err != nil {
		t.Fatal(err)
	}
	settings := &services.SettingsService{Repo: &SettingsRepository{Pool: auth.Pool}}
	provider := &parserTestProvider{}
	parser := &services.AIParserService{Provider: provider, Drafts: &AIDraftRepository{Pool: auth.Pool}, Settings: settings, Categories: &services.CategoryService{Repo: &CategoryRepository{Pool: auth.Pool}}, Expenses: &services.ExpenseService{Settings: settings}}
	for _, content := range []string{`null`, `{}`, `{"expenses":[null]}`, `{"expenses":[{}]}`, `{"expenses":null}`, `{"expenses":[]}` + `{}`, `{"expenses":[{"amount":12}]}`, strings.Replace(parserValidJSON, "80.1234", "-1", 1), strings.Replace(parserValidJSON, "80.1234", "1.12345", 1), strings.Replace(parserValidJSON, "2026-11-05", "2026-02-30", 1), strings.Replace(parserValidJSON, `"currency":"LAK"`, `"currency":"XXX"`, 1), strings.Replace(parserValidJSON, `"notes":"Review note"`, `"execute_sql":"DROP TABLE expenses"`, 1)} {
		provider.content = content
		if _, err := parser.Parse(ctx, owner.ID, "Lunch 80"); !errors.Is(err, services.ErrAIInvalidResponse) {
			t.Fatal("malformed model output accepted", err)
		}
	}
	var n int
	if err := auth.Pool.QueryRow(ctx, "SELECT count(*) FROM ai_expense_drafts").Scan(&n); err != nil || n != 0 {
		t.Fatal("invalid output produced drafts")
	}
	provider.content = `{"expenses":[]}`
	if _, err := parser.Parse(ctx, owner.ID, "Hello"); err == nil {
		t.Fatal("empty response accepted")
	}
	provider.content = parserValidJSON
	before := provider.calls
	for _, message := range []string{"", strings.Repeat("x", 4001), "a\x00b"} {
		if _, err := parser.Parse(ctx, owner.ID, message); err == nil {
			t.Fatal("invalid input accepted")
		}
	}
	if provider.calls != before {
		t.Fatal("invalid input called provider")
	}
	provider.err = services.ErrAITimeout
	if _, err := parser.Parse(ctx, owner.ID, "Lunch 80"); !errors.Is(err, services.ErrAITimeout) {
		t.Fatal("provider timeout not preserved", err)
	}
	// A schema with more than ten rows is never persisted.
	provider.err = nil
	var output map[string]any
	json.Unmarshal([]byte(parserValidJSON), &output)
	one := output["expenses"].([]any)[0]
	many := []any{}
	for range 11 {
		many = append(many, one)
	}
	data, _ := json.Marshal(map[string]any{"expenses": many})
	provider.content = string(data)
	if _, err := parser.Parse(ctx, owner.ID, "11 expenses"); err == nil {
		t.Fatal("oversized draft accepted")
	}
}
func TestIntegrationAIExpiryDuringConfirmationRollsBack(t *testing.T) {
	auth := integrationRepository(t)
	ctx := context.Background()
	owner, err := auth.ResolveIdentity(ctx, models.Identity{Provider: "google", Subject: "ai-expiry-race", Name: "Owner"}, "")
	if err != nil {
		t.Fatal(err)
	}
	repo := &AIDraftRepository{Pool: auth.Pool}
	draft, err := repo.Create(ctx, owner.ID, "Asia/Bangkok", []models.ParsedExpense{{Description: parserString("Test")}})
	if err != nil {
		t.Fatal(err)
	}
	var category string
	if err := auth.Pool.QueryRow(ctx, "SELECT id::text FROM categories LIMIT 1").Scan(&category); err != nil {
		t.Fatal(err)
	}
	if _, err := auth.Pool.Exec(ctx, `CREATE FUNCTION slow_ai_insert() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN PERFORM pg_sleep(0.2); RETURN NEW; END $$; CREATE TRIGGER ai_insert_delay BEFORE INSERT ON expenses FOR EACH ROW EXECUTE FUNCTION slow_ai_insert()`); err != nil {
		t.Fatal(err)
	}
	if _, err := auth.Pool.Exec(ctx, "UPDATE ai_expense_drafts SET expires_at=clock_timestamp()+interval '100 milliseconds' WHERE id=$1", draft.ID); err != nil {
		t.Fatal(err)
	}
	_, err = repo.Confirm(ctx, owner.ID, draft.ID, []models.ExpensePatch{{Amount: parserString("10"), Currency: parserString("LAK"), Description: parserString("Test"), CategoryID: &category, ExpenseDate: parserString("2026-11-05T00:00:00Z")}})
	if !errors.Is(err, models.ErrAIDraftExpired) {
		t.Fatal("draft expired during insert but was confirmed", err)
	}
	var n int
	auth.Pool.QueryRow(ctx, "SELECT count(*) FROM expenses").Scan(&n)
	if n != 0 {
		t.Fatal("expired transaction was not rolled back")
	}
}
