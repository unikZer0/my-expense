package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"myexpense/backend/internal/models"
	"net/url"
	"strings"
	"time"
)

func lineText(en, th, language string) string {
	if language == "lo" {
		if text, ok := lineLao[en]; ok {
			return text
		}
		return en
	}
	if language == "th" {
		return th
	}
	return en
}
func shortLineText(text string, n int) string {
	r := []rune(text)
	if len(r) > n {
		return string(r[:n]) + "…"
	}
	return text
}
func lineMessage(text string, buttons []any) json.RawMessage {
	if len(buttons) > 0 || strings.Contains(text, "\n") {
		return lineCardMessage(text, buttons)
	}
	raw, _ := json.Marshal([]any{map[string]any{"type": "text", "text": shortLineText(text, 2200)}})
	return raw
}
func lineURI(label, uri string) any { return map[string]any{"type": "uri", "label": label, "uri": uri} }
func (s *LineService) send(ctx context.Context, job models.LineJob, accountID, text string, buttons []any) error {
	return s.Repo.Complete(ctx, job, &models.LineDelivery{Subject: job.Event.Source.UserID, AccountID: accountID, Messages: lineMessage(text, buttons)})
}
func (s *LineService) ProcessJob(ctx context.Context, job models.LineJob) error {
	event := job.Event
	subject := event.Source.UserID
	if event.Source.Type != "user" || !lineSubject.MatchString(subject) || event.Timestamp <= 0 || time.Since(time.UnixMilli(event.Timestamp)) > time.Hour || time.UnixMilli(event.Timestamp).After(time.Now().Add(5*time.Minute)) {
		return s.Repo.Complete(ctx, job, nil)
	}
	if event.Type == "unfollow" {
		account, err := s.Repo.Resolve(ctx, subject)
		if err == nil && (job.AccountID == "" || job.AccountID != account.ID) {
			return s.Repo.Complete(ctx, job, nil)
		}
		if err == nil {
			if err = s.Repo.Unlink(ctx, account.UserID, account.ID); err != nil {
				return err
			}
		} else if !errors.Is(err, models.ErrLineNotLinked) {
			return err
		}
		return s.Repo.Complete(ctx, job, nil)
	}
	if event.Type != "message" && event.Type != "postback" && event.Type != "follow" {
		return s.Repo.Complete(ctx, job, nil)
	}
	account, err := s.Repo.Resolve(ctx, subject)
	if errors.Is(err, models.ErrLineNotLinked) {
		if event.Type == "message" && event.Message.Type == "text" && strings.TrimSpace(event.Message.Text) == "/help" {
			_, helpErr := s.processCommand(ctx, job, models.PlatformAccount{}, models.UserSettings{Language: "en"}, "/help")
			return helpErr
		}
		return s.send(ctx, job, "", "Connect LINE Login in MyExpense → Profile, then send your expense again. If you disconnected the bot, remove and add it again. / เชื่อมต่อ LINE Login ใน MyExpense → โปรไฟล์ แล้วส่งค่าใช้จ่ายอีกครั้ง หากเคยตัดการเชื่อมต่อบอต ให้เพิ่มเพื่อนบอตใหม่", []any{lineURI("MyExpense", s.FrontendURL+"/profile")})
	}
	if err != nil {
		return err
	}
	if job.AccountID == "" {
		return s.send(ctx, job, account.ID, "Your account is now connected. Please resend your expense. / เชื่อมต่อบัญชีแล้ว กรุณาส่งค่าใช้จ่ายอีกครั้ง", nil)
	}
	if job.AccountID != "" && (account.ID != job.AccountID || account.UserID != job.OwnerID) {
		return s.Repo.Complete(ctx, job, nil)
	}
	if err = s.Repo.Bind(ctx, job, account); err != nil {
		return err
	}
	settings, err := s.Settings.Get(ctx, account.UserID)
	if err != nil {
		return err
	}
	lang := settings.Language
	if event.Type == "postback" && strings.HasPrefix(event.Postback.Data, "income-cancel:") && s.Income != nil {
		token := strings.TrimPrefix(event.Postback.Data, "income-cancel:")
		if len(token) > 128 {
			return s.Repo.Complete(ctx, job, nil)
		}
		err := s.Income.Repo.UndoForLine(ctx, account.UserID, account.ID, TokenHash("line-income:"+token))
		if errors.Is(err, models.ErrLineAction) {
			return s.send(ctx, job, account.ID, lineText("Income action expired. Check your saved income on the website.", "ปุ่มรายรับหมดอายุแล้ว ตรวจสอบรายรับที่บันทึกไว้บนเว็บ", lang), []any{lineURI(lineText("Income", "รายรับ", lang), s.FrontendURL+"/income")})
		}
		if err != nil {
			return err
		}
		return s.send(ctx, job, account.ID, lineText("Income cancelled. Only the income from this message was removed.", "ยกเลิกรายรับแล้ว ลบเฉพาะรายรับจากข้อความนี้", lang), nil)
	}
	if event.Type == "postback" {
		kind, token, ok := strings.Cut(event.Postback.Data, ":")
		if !ok || (kind != "confirm" && kind != "cancel") || len(token) > 128 {
			return s.Repo.Complete(ctx, job, nil)
		}
		action, bound, err := s.Repo.Action(ctx, subject, TokenHash("line-action:"+token))
		if errors.Is(err, models.ErrLineAction) {
			return s.send(ctx, job, account.ID, lineText("This action has expired or is no longer available. Check your saved expenses on the web.", "ปุ่มนี้หมดอายุหรือไม่พร้อมใช้งานแล้ว กรุณาตรวจสอบค่าใช้จ่ายที่บันทึกไว้บนเว็บ", lang), []any{lineURI(lineText("Open expenses", "ดูค่าใช้จ่าย", lang), s.FrontendURL+"/expenses")})
		}
		if err != nil {
			return err
		}
		if bound.ID != account.ID || action.Kind != kind {
			return s.Repo.Complete(ctx, job, nil)
		}
		if kind == "cancel" {
			repo, ok := s.Parser.Drafts.(interface {
				CancelForPlatform(context.Context, string, string, string) error
			})
			if !ok {
				return models.ErrLineUnavailable
			}
			err = repo.CancelForPlatform(ctx, account.UserID, action.DraftID, account.ID)
		} else {
			var draft models.AIDraft
			draft, err = s.Parser.GetDraft(ctx, account.UserID, action.DraftID)
			if err == nil {
				rows := make([]models.ExpensePatch, 0, len(draft.Expenses))
				for _, expense := range draft.Expenses {
					rows = append(rows, models.ExpensePatch{Amount: expense.Amount, Currency: expense.Currency, Description: expense.Description, CategoryID: expense.CategoryID, ExpenseDate: expense.ExpenseDate, Notes: &expense.Notes})
				}
				_, err = s.Parser.ConfirmForPlatform(ctx, account.UserID, account.ID, models.AIConfirmRequest{DraftID: action.DraftID, Expenses: rows})
			}
		}
		text := lineText("Cancelled. Any expenses saved from this message were removed.", "ยกเลิกแล้ว ลบค่าใช้จ่ายที่บันทึกจากข้อความนี้แล้ว", lang)
		if kind == "confirm" {
			text = lineText("Reviewed expenses saved to your account.", "บันทึกค่าใช้จ่ายที่ตรวจสอบแล้วในบัญชีของคุณ", lang)
		}
		if errors.Is(err, models.ErrAIDraftConfirmed) {
			text = lineText("These expenses were already saved. No duplicates were created.", "ค่าใช้จ่ายนี้บันทึกไปแล้ว ระบบไม่ได้สร้างรายการซ้ำ", lang)
		} else if errors.Is(err, models.ErrAIDraftExpired) || errors.Is(err, models.ErrAIDraftNotFound) || errors.Is(err, models.ErrAIDraftCancelled) {
			text = lineText("This action has expired or was cancelled. Existing saved expenses are unchanged; edit or delete them on the web.", "ปุ่มนี้หมดอายุหรือถูกยกเลิกแล้ว ค่าใช้จ่ายที่บันทึกไว้ยังคงอยู่ สามารถแก้ไขหรือลบบนเว็บได้", lang)
		} else if errors.Is(err, models.ErrExpenseCategory) {
			text = lineText("A category is no longer available. Edit the draft on the web before saving.", "หมวดหมู่ไม่พร้อมใช้งาน กรุณาแก้ไขฉบับร่างบนเว็บก่อนบันทึก", lang)
		} else if err != nil {
			var validation *models.ValidationError
			if errors.As(err, &validation) {
				text = lineText("Some fields need your review. Open the draft on the web.", "กรุณาตรวจสอบข้อมูลที่ยังไม่ครบในฉบับร่างบนเว็บ", lang)
			} else {
				return err
			}
		}
		return s.send(ctx, job, account.ID, text, []any{lineURI(lineText("Open expenses", "ดูค่าใช้จ่าย", lang), s.FrontendURL+"/expenses")})
	}
	text := strings.TrimSpace(event.Message.Text)
	if event.Type == "message" && event.Message.Type == "text" && s.Income != nil {
		if income, ok := incomeCommand(text); ok && (!s.ConversationEnabled || strings.HasPrefix(text, "/")) {
			return s.processIncome(ctx, job, account, income, lang, settings.Timezone)
		}
	}
	if event.Type == "message" && event.Message.Type == "text" {
		if handled, commandErr := s.processCommand(ctx, job, account, settings, text); handled {
			if commandErr == nil && s.ConversationEnabled {
				s.rememberCommand(ctx, job, account, settings, text)
			}
			return commandErr
		}
	}
	if event.Type == "follow" || event.Message.Type != "text" {
		return s.send(ctx, job, account.ID, lineText("Send up to 50 expenses as text. Complete expenses save immediately. Use Cancel to undo or Edit to change them on the web. Missing details must be completed first. Your saved currency and timezone are used.", "ส่งข้อความค่าใช้จ่ายได้สูงสุด 50 รายการ ข้อมูลครบจะบันทึกทันที กดยกเลิกเพื่อลบหรือแก้ไขบนเว็บ หากข้อมูลไม่ครบต้องระบุให้ครบก่อน ระบบใช้สกุลเงินและเขตเวลาที่ตั้งไว้", lang)+"\n"+lineText("Income: /income salary 30000 THB", "รายรับ: /income เงินเดือน 30000 THB", lang)+"\n"+botText(lang, "You can also chat naturally or ask about your spending. Use /help for exact commands.", "คุยตามปกติหรือถามเรื่องค่าใช้จ่ายได้เลย ใช้ /help เพื่อดูคำสั่ง", "ສາມາດລົມຕາມປົກກະຕິ ຫຼືຖາມເລື່ອງຄ່າໃຊ້ຈ່າຍໄດ້. ໃຊ້ /help ເພື່ອເບິ່ງຄຳສັ່ງ."), []any{lineURI(lineText("Profile", "โปรไฟล์", lang), s.FrontendURL+"/profile")})
	}
	explicitEntry := strings.HasPrefix(text, "/")
	if strings.HasPrefix(text, "/diary ") {
		text = strings.TrimSpace(strings.TrimPrefix(text, "/diary "))
	} else if strings.HasPrefix(text, "/add ") {
		text = strings.TrimSpace(strings.TrimPrefix(text, "/add "))
	} else if strings.HasPrefix(text, "/") {
		return s.send(ctx, job, account.ID, lineText("Use /help, /settings, /diary expense, or send an expense directly. Other commands are not available yet.", "ใช้ /help, /settings, /diary ตามด้วยค่าใช้จ่าย หรือส่งค่าใช้จ่ายโดยตรง คำสั่งอื่นยังไม่เปิดใช้งาน", lang), nil)
	}
	if !explicitEntry && !isDatedExpenseDiary(text) && job.DraftID == "" && s.ConversationEnabled {
		if handled, conversationErr := s.converse(ctx, job, account, settings, text); handled {
			return conversationErr
		}
	}
	var draft models.AIDraft
	if job.DraftID != "" {
		batch, savedErr := s.savedBatch(ctx, account, job.DraftID)
		if savedErr == nil {
			return s.queueSaved(ctx, job, account, batch, lang)
		}
		if !errors.Is(savedErr, models.ErrAIDraftNotFound) {
			return savedErr
		}
		draft, err = s.Parser.GetDraft(ctx, account.UserID, job.DraftID)
	} else {
		count, rateErr := s.Repo.Rate(ctx, subject, "parse", 60)
		if rateErr != nil {
			return rateErr
		}
		if count > 6 {
			if count == 7 {
				return s.send(ctx, job, account.ID, lineText("Please wait a minute before sending more expenses.", "กรุณารอสักครู่ก่อนส่งค่าใช้จ่ายเพิ่มเติม", lang), nil)
			}
			return s.Repo.Complete(ctx, job, nil)
		}
		draft, err = s.Parser.ParseAt(ctx, account.UserID, text, time.UnixMilli(event.Timestamp))
		if err == nil {
			err = s.Repo.AttachDraft(ctx, job, draft.ID)
		}
	}
	if err != nil {
		if errors.Is(err, ErrAIUnavailable) && job.Attempts < 3 {
			return err
		}
		if errors.Is(err, ErrAIInvalidResponse) {
			return s.send(ctx, job, account.ID, lineText("The parser returned incomplete or invalid data. Nothing was saved. Send dated, amount-first lines or use /diary.", "ตัวอ่านรายการส่งข้อมูลกลับไม่ครบหรือรูปแบบไม่ถูกต้อง ยังไม่มีการบันทึก ลองส่งวันที่และแต่ละรายการขึ้นต้นด้วยยอดเงิน หรือใช้ /diary", lang), nil)
		}
		var parseValidation *models.ValidationError
		if errors.As(err, &parseValidation) && len(parseValidation.Fields) > 0 {
			code := parseValidation.Fields[0].Code
			switch code {
			case "INVALID_DATE":
				return s.send(ctx, job, account.ID, lineText("A diary date is invalid. Use DD/MM/YYYY headings. Nothing was saved.", "วันที่ในข้อความไม่ถูกต้อง ใช้หัวข้อวันที่แบบ DD/MM/YYYY ยังไม่มีการบันทึก", lang), nil)
			case "INVALID_DIARY", "REQUIRED_DESCRIPTION":
				return s.send(ctx, job, account.ID, lineText("Put a DD/MM/YYYY heading first, then one amount and description per line. Nothing was saved.", "ใส่วันที่ DD/MM/YYYY ก่อนรายการ แล้วขึ้นต้นแต่ละบรรทัดด้วยยอดเงินตามด้วยรายละเอียด ยังไม่มีการบันทึก", lang), nil)
			case "AMBIGUOUS_CURRENCY":
				return s.send(ctx, job, account.ID, lineText("A line contains conflicting currencies. Use one currency per expense. Nothing was saved.", "มีรายการที่ระบุสกุลเงินขัดกัน กรุณาใช้สกุลเงินเดียวต่อรายการ ยังไม่มีการบันทึก", lang), nil)
			}
		}
		return s.send(ctx, job, account.ID, lineText("I couldn't prepare this draft. Send clear descriptions and amounts (up to 50 expenses, 4000 characters), or add them on the web. Please try again if AI is unavailable.", "ไม่สามารถเตรียมฉบับร่างได้ กรุณาระบุรายละเอียดและจำนวนเงินให้ชัดเจน (ไม่เกิน 50 รายการและ 4000 ตัวอักษร) หรือเพิ่มบนเว็บ หาก AI ไม่พร้อมใช้งานกรุณาลองใหม่", lang), nil)
	}
	return s.queueDraft(ctx, job, account, draft, lang)
}
func (s *LineService) queueDraft(ctx context.Context, job models.LineJob, account models.PlatformAccount, draft models.AIDraft, lang string) error {
	var preview strings.Builder
	preview.WriteString(lineText("Missing or invalid details — complete on the web:\n", "ข้อมูลไม่ครบหรือไม่ถูกต้อง กรุณาแก้ไขบนเว็บ:\n", lang))
	complete := true
	for i, expense := range draft.Expenses {
		get := func(value *string) string {
			if value == nil {
				return "?"
			}
			return *value
		}
		fmt.Fprintf(&preview, "%d. %s — %s %s\n%s · %s\n", i+1, shortLineText(get(expense.Description), 80), get(expense.Amount), get(expense.Currency), get(expense.ExpenseDate), shortLineText(get(expense.SuggestedCategory), 50))
		if len(expense.UnresolvedFields) > 0 {
			complete = false
		}
	}
	if complete {
		rows := make([]models.ExpensePatch, 0, len(draft.Expenses))
		for _, expense := range draft.Expenses {
			rows = append(rows, models.ExpensePatch{Amount: expense.Amount, Currency: expense.Currency, Description: expense.Description, CategoryID: expense.CategoryID, ExpenseDate: expense.ExpenseDate, Notes: &expense.Notes})
		}
		_, err := s.Parser.ConfirmForPlatform(ctx, account.UserID, account.ID, models.AIConfirmRequest{DraftID: draft.ID, Expenses: rows})
		if err == nil || errors.Is(err, models.ErrAIDraftConfirmed) {
			batch, err := s.savedBatch(ctx, account, draft.ID)
			if err != nil {
				return err
			}
			return s.queueSaved(ctx, job, account, batch, lang)
		}
		var validation *models.ValidationError
		if !errors.As(err, &validation) && !errors.Is(err, models.ErrExpenseCategory) {
			return err
		}
	}
	preview.WriteString(lineText("\nExpires in 10 minutes. Nothing has been saved. Timezone: ", "\nหมดอายุภายใน 10 นาที ยังไม่มีการบันทึก เขตเวลา: ", lang) + draft.Timezone)
	buttons := []any{}
	actions := []models.LineAction{}
	token := RandomToken()
	buttons = append(buttons, map[string]any{"type": "postback", "label": lineText("Cancel", "ยกเลิก", lang), "data": "cancel:" + token})
	actions = append(actions, models.LineAction{Hash: TokenHash("line-action:" + token), Kind: "cancel", DraftID: draft.ID, AccountID: account.ID, ExpiresAt: draft.ExpiresAt})
	buttons = append(buttons, lineURI(lineText("Edit on web", "แก้ไขบนเว็บ", lang), s.FrontendURL+"/expenses?draft="+url.QueryEscape(draft.ID)))
	return s.Repo.Complete(ctx, job, &models.LineDelivery{Subject: account.Subject, AccountID: account.ID, Messages: lineMessage(preview.String(), buttons), Actions: actions})
}
