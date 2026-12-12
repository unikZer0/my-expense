package services

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"myexpense/backend/internal/models"
)

func (s *LineService) savedBatch(ctx context.Context, account models.PlatformAccount, draftID string) (models.LineSavedBatch, error) {
	repo, ok := s.Parser.Drafts.(interface {
		GetSavedForPlatform(context.Context, string, string, string) (models.LineSavedBatch, error)
	})
	if !ok {
		return models.LineSavedBatch{}, models.ErrAIDraftNotFound
	}
	return repo.GetSavedForPlatform(ctx, account.UserID, draftID, account.ID)
}
func (s *LineService) queueSaved(ctx context.Context, job models.LineJob, account models.PlatformAccount, batch models.LineSavedBatch, lang string) error {
	if batch.Undone {
		return s.send(ctx, job, account.ID, lineText("Cancelled. The expenses from this message were removed.", "ยกเลิกแล้ว ลบค่าใช้จ่ายจากข้อความนี้แล้ว", lang), nil)
	}
	var text strings.Builder
	text.WriteString(lineText("Saved:\n", "บันทึกแล้ว:\n", lang))
	loc, err := time.LoadLocation(batch.Timezone)
	if err != nil {
		return err
	}
	buttons := []any{}
	actions := []models.LineAction{}
	if time.Now().Before(batch.ExpiresAt) {
		token := RandomToken()
		buttons = append(buttons, map[string]any{"type": "postback", "label": lineText("Cancel", "ยกเลิก", lang), "data": "cancel:" + token})
		actions = append(actions, models.LineAction{Hash: TokenHash("line-action:" + token), Kind: "cancel", DraftID: batch.DraftID, AccountID: account.ID, ExpiresAt: batch.ExpiresAt})
		text.WriteString(lineText("Cancel is available for 10 minutes after parsing. You can edit on the web.\n", "ยกเลิกได้ภายใน 10 นาทีหลังแยกข้อความ และแก้ไขบนเว็บได้\n", lang))
	}
	for i, expense := range batch.Expenses {
		fmt.Fprintf(&text, "%d. %s — %s %s\n%s\n", i+1, shortLineText(expense.Description, 80), expense.Amount, expense.Currency, expense.ExpenseDate.In(loc).Format("2006-01-02"))
		label := lineText("Edit", "แก้ไข", lang)
		if len(batch.Expenses) > 1 {
			label = fmt.Sprintf("%s %d", label, i+1)
		}
		if len(batch.Expenses) <= 10 {
			buttons = append(buttons, lineURI(label, s.FrontendURL+"/expenses/"+expense.ID))
		}
	}
	if len(batch.Expenses) > 10 {
		buttons = append(buttons, lineURI(lineText("Edit on web", "แก้ไขบนเว็บ", lang), s.FrontendURL+"/expenses"))
	}
	chunks := splitLineReport(text.String())
	messages := []any{}
	for i, chunk := range chunks {
		var quick []any
		if i == len(chunks)-1 {
			quick = buttons
		}
		var part []any
		if err := json.Unmarshal(lineMessage(chunk, quick), &part); err != nil {
			return err
		}
		messages = append(messages, part...)
	}
	raw, err := json.Marshal(messages)
	if err != nil {
		return err
	}
	return s.Repo.Complete(ctx, job, &models.LineDelivery{Subject: account.Subject, AccountID: account.ID, Messages: raw, Actions: actions})
}
