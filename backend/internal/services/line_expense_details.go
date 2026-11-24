package services

import (
	"context"
	"encoding/json"
	"fmt"
	"myexpense/backend/internal/models"
	"strconv"
	"strings"
	"time"
)

// lineExpenseDetails lists saved records in chat without invoking the AI parser.
func (s *LineService) lineExpenseDetails(ctx context.Context, job models.LineJob, account models.PlatformAccount, prefs models.UserSettings, args []string) error {
	tr := func(en, th, lo string) string { return botText(prefs.Language, en, th, lo) }
	invalid := func() error {
		return s.send(ctx, job, account.ID, tr("Use /details YYYY-MM-DD or /details START END [PAGE].", "ใช้ /details YYYY-MM-DD หรือ /details วันเริ่ม วันสิ้นสุด [หน้า]", "ໃຊ້ /details YYYY-MM-DD ຫຼື /details ວັນເລີ່ມ ວັນສິ້ນສຸດ [ໜ້າ]."), nil)
	}
	cleanArgs, categoryID, filterErr := extractLineCategory(args)
	if filterErr != nil {
		return invalid()
	}
	args = cleanArgs
	if len(args) < 1 || len(args) > 3 {
		return invalid()
	}
	start, end := args[0], args[0]
	page := 1
	if len(args) >= 2 {
		end = args[1]
	}
	if len(args) == 3 {
		n, e := strconv.Atoi(args[2])
		if e != nil || n < 1 || n > 100000 {
			return invalid()
		}
		page = n
	}
	loc, e := time.LoadLocation(prefs.Timezone)
	if e != nil {
		return e
	}
	if _, e := parseLinePeriod("/summary", []string{start, end}, time.UnixMilli(job.Event.Timestamp).In(loc)); e != nil {
		return invalid()
	}
	if s.Expenses == nil || s.Categories == nil {
		return s.send(ctx, job, account.ID, tr("Expense details unavailable.", "รายละเอียดค่าใช้จ่ายไม่พร้อมใช้งาน", "ລາຍລະອຽດຄ່າໃຊ້ຈ່າຍບໍ່ພ້ອມໃຊ້."), nil)
	}
	if categoryID != "" {
		if _, err := s.Categories.Get(ctx, account.UserID, categoryID); err != nil {
			return invalid()
		}
	}
	list, e := s.Expenses.List(ctx, account.UserID, map[string]string{"start_date": start, "end_date": end, "page": strconv.Itoa(page), "limit": "10", "sort_by": "date", "sort_order": "DESC", "category_id": categoryID})
	if e != nil {
		return e
	}
	pages := (list.Total + 9) / 10
	if pages < 1 {
		pages = 1
	}
	if int64(page) > pages {
		return invalid()
	}
	categories, e := s.Categories.List(ctx, account.UserID)
	if e != nil {
		return e
	}
	names := map[string]string{}
	for _, c := range categories {
		names[c.ID] = lineCategoryDisplay(c.Name, prefs.Language)
	}
	var body strings.Builder
	fmt.Fprintf(&body, "%s – %s\n%s\n%s: %d · %d/%d\n", start, end, prefs.Timezone, tr("Expenses", "ค่าใช้จ่าย", "ຄ່າໃຊ້ຈ່າຍ"), list.Total, page, pages)
	if categoryID != "" {
		fmt.Fprintf(&body, "%s: %s\n", tr("Category", "หมวดหมู่", "ໝວດໝູ່"), names[categoryID])
	}
	for i, x := range list.Items {
		name := names[x.CategoryID]
		if name == "" {
			name = tr("Unavailable category", "หมวดหมู่ไม่พร้อมใช้งาน", "ໝວດໝູ່ບໍ່ພ້ອມໃຊ້")
		}
		fmt.Fprintf(&body, "\n%d. %s\n%s %s · %s\n%s\n", (page-1)*10+i+1, x.Description, x.Currency, x.Amount, name, x.ExpenseDate.In(loc).Format("2006-01-02 15:04"))
	}
	if list.Total == 0 {
		body.WriteString(tr("No expenses in this period.", "ไม่มีค่าใช้จ่ายในช่วงนี้", "ບໍ່ມີຄ່າໃຊ້ຈ່າຍໃນຊ່ວງນີ້."))
	}
	pageCommand := func(n int) string {
		return fmt.Sprintf("/details %s %s %d", start, end, n) + lineCategorySuffix(categoryID)
	}
	buttons := []any{}
	if page > 1 {
		buttons = append(buttons, lineCommandButton(tr("Previous items", "รายการก่อนหน้า", "ລາຍການກ່ອນໜ້າ"), pageCommand(page-1)))
	}
	if int64(page) < pages {
		buttons = append(buttons, lineCommandButton(tr("More expenses", "รายการเพิ่มเติม", "ລາຍການເພີ່ມເຕີມ"), pageCommand(page+1)))
	}
	buttons = append(buttons, lineCommandButton(tr("Summary", "สรุป", "ສະຫຼຸບ"), "/summary "+start+" "+end+lineCategorySuffix(categoryID)), lineURI(tr("Edit on web", "แก้ไขบนเว็บ", "ແກ້ໄຂໃນເວັບ"), s.FrontendURL+"/expenses"))
	chunks := splitLineReport(body.String())
	messages := []any{}
	for i, chunk := range chunks {
		var part []any
		var quick []any
		if i == len(chunks)-1 {
			quick = buttons
		}
		if e := json.Unmarshal(lineMessage(chunk, quick), &part); e != nil {
			return e
		}
		messages = append(messages, part...)
	}
	raw, e := json.Marshal(messages)
	if e != nil {
		return e
	}
	return s.Repo.Complete(ctx, job, &models.LineDelivery{Subject: account.Subject, AccountID: account.ID, Messages: raw})
}
