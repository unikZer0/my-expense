package repositories

import (
	"context"
	"errors"
	"math/big"
	"myexpense/backend/internal/config"
	"myexpense/backend/internal/models"
	"myexpense/backend/internal/services"
	"os"
	"testing"
	"time"
)

type liveParserContext struct{ saved []models.ParsedExpense }

func (r *liveParserContext) Get(context.Context, string) (models.UserSettings, error) {
	return models.UserSettings{Currency: "LAK", Timezone: "Asia/Bangkok", Language: "th", DateFormat: "DD/MM/YYYY"}, nil
}
func (r *liveParserContext) Update(context.Context, string, models.SettingsPatch) (models.UserSettings, error) {
	return models.UserSettings{}, errors.New("live test must not write settings")
}

type liveParserCategories struct{ services.CategoryRepository }

func (r *liveParserCategories) List(context.Context, string) ([]models.Category, error) {
	return []models.Category{{ID: "00000000-0000-0000-0000-000000000001", Name: "Food"}, {ID: "00000000-0000-0000-0000-000000000002", Name: "Transport"}}, nil
}

type liveParserDrafts struct {
	context *liveParserContext
	services.AIDraftRepository
}

func (r *liveParserDrafts) Create(_ context.Context, owner, timezone string, rows []models.ParsedExpense) (models.AIDraft, error) {
	r.context.saved = rows
	return models.AIDraft{ID: "00000000-0000-0000-0000-000000000003", Expenses: rows, Timezone: timezone, ExpiresAt: time.Now().Add(10 * time.Minute), RequiresConfirmation: true}, nil
}
func TestAIParserLive(t *testing.T) {
	if os.Getenv("ALIBABA_PARSER_LIVE_TEST") != "1" {
		t.Skip("opt-in paid synthetic parser test; no database writes")
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal("invalid AI configuration")
	}
	provider, err := NewAlibabaProvider(cfg.AI, nil)
	if err != nil {
		t.Fatal(err)
	}
	memory := &liveParserContext{}
	settings := &services.SettingsService{Repo: memory}
	parser := &services.AIParserService{Provider: provider, Settings: settings, Categories: &services.CategoryService{Repo: &liveParserCategories{}}, Expenses: &services.ExpenseService{Settings: settings}, Drafts: &liveParserDrafts{context: memory}, JSONOutput: !cfg.AI.EnableThinking}
	draft, err := parser.Parse(context.Background(), "synthetic-user", "ข้าว 80 THB, กาแฟ 60 THB, taxi 120 THB, ເຂົ້າ 25000 LAK")
	if err != nil {
		t.Fatal(err)
	}
	if len(draft.Expenses) != 4 || !draft.RequiresConfirmation {
		t.Fatal("wrong number of synthetic expenses")
	}
	amounts := map[string]string{"80": "THB", "60": "THB", "120": "THB", "25000": "LAK"}
	for _, expense := range draft.Expenses {
		if expense.Amount == nil || expense.Currency == nil || len(expense.UnresolvedFields) != 0 {
			t.Fatal("synthetic explicit fields were not resolved")
		}
		number, ok := new(big.Rat).SetString(*expense.Amount)
		if !ok || !number.IsInt() {
			t.Fatal("synthetic amount invalid")
		}
		key := number.Num().String()
		if amounts[key] != *expense.Currency {
			t.Fatal("amount or original currency was changed")
		}
		delete(amounts, key)
	}
	if len(amounts) != 0 {
		t.Fatal("missing synthetic expense")
	}
}
