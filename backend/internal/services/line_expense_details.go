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
	searchArgs, search, searchErr := extractLineSearch(args)
	if searchErr != nil {
		return invalid()
	}
	args = searchArgs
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
	list, e := s.Expenses.List(ctx, account.UserID, map[string]string{"start_date": start, "end_date": end, "page": strconv.Itoa(page), "limit": "10", "sort_by": "date", "sort_order": "DESC", "category_id": categoryID, "search": search})
	if e != nil {
		return e
	}
	if list.Total == 0 && search != "" {
		vocabulary, err := s.savedSearchNames(ctx, account.UserID)
		if err != nil {
			return err
		}
		suggestions := lineSearchSuggestions(search, vocabulary)
		if len(suggestions) > 0 {
			message := fmt.Sprintf("%s – %s\n%s: %s\n%s", start, end, tr("Search", "ค้นหา", "ຄົ້ນຫາ"), search, tr("No exact matches. Did you mean one of these saved names?", "ไม่พบชื่อตรงกับคำค้น หมายถึงรายการชื่อใกล้เคียงเหล่านี้ไหม?", "ບໍ່ພົບຊື່ກົງກັນ ໝາຍເຖິງຊື່ໃກ້ຄຽງເຫຼົ່ານີ້ບໍ?"))
			buttons := []any{}
			for _, name := range suggestions {
				message += "\n• " + name
				buttons = append(buttons, lineCommandButton(shortLineText(name, 20), "/details "+start+" "+end+lineCategorySuffix(categoryID)+lineSearchSuffix(name)))
			}
			return s.send(ctx, job, account.ID, message, buttons)
		}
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
	if s.Reports != nil && s.Reports.Rates != nil {
		converted, err := s.Reports.Get(ctx, account.UserID, "summary", map[string]string{"start_date": start, "end_date": end, "currency": prefs.Currency, "category_id": categoryID, "search": search, "convert": "true"})
		if err == nil && converted.Count > 0 {
			fmt.Fprintf(&body, "\n%s\n%s %s\n", tr("Converted total (historical daily rates)", "ยอดรวมเทียบตามอัตราวันที่จ่าย", "ຍອດລວມແປງຕາມອັດຕາວັນທີຈ່າຍ"), prefs.Currency, converted.Total)
		} else if err != nil {
			body.WriteString(tr("\nConversion unavailable; original amounts below.\n", "\nยังแปลงยอดไม่ได้ แสดงยอดต้นฉบับด้านล่าง\n", "\nຍັງແປງຍອດບໍ່ໄດ້ ສະແດງຍອດຕົ້ນສະບັບຂ້າງລຸ່ມ\n"))
		}
	}
	if (start == end || search != "") && s.Reports != nil {
		for _, currency := range []string{"THB", "LAK", "USD", "EUR", "JPY", "SGD"} {
			report, err := s.Reports.Get(ctx, account.UserID, "summary", map[string]string{"start_date": start, "end_date": end, "currency": currency, "category_id": categoryID, "search": search})
			if err != nil {
				return err
			}
			if report.Count > 0 {
				fmt.Fprintf(&body, "\n%s %s · %d %s\n", currency, report.Total, report.Count, tr("expenses", "รายการ", "ລາຍການ"))
			}
		}
	}
	if search != "" {
		fmt.Fprintf(&body, "%s: %s\n", tr("Search", "ค้นหา", "ຄົ້ນຫາ"), lineSearchLabel(search, prefs.Language))
	}
	if strings.HasPrefix(search, "@labels:") && list.Total > 0 {
		fmt.Fprintf(&body, "\n%s\n", tr("Matched saved names are listed below. Counts are expense records, not item quantities.", "รายการด้านล่างคือชื่อที่จับคู่จากข้อมูลจริง จำนวนรายการไม่ใช่จำนวนชิ้นหรือแพ็ก", "ລາຍການຂ້າງລຸ່ມກົງກັບຂໍ້ມູນຈິງ ຈຳນວນລາຍການບໍ່ແມ່ນຈຳນວນຊິ້ນ ຫຼືແພັກ"))
	}
	if models.NormalizeExpenseSearch(search) == "@tissue" && list.Total > 0 {
		fmt.Fprintf(&body, "\n%s: %d\n%s\n", tr("Recorded purchases", "จำนวนครั้งที่ซื้อ", "ຈຳນວນຄັ້ງທີ່ຊື້"), list.Total, tr("Item quantities were not recorded; purchase count is not the number of pieces or packs.", "ข้อมูลเดิมไม่ได้ระบุจำนวนชิ้นหรือแพ็ก จึงยืนยันได้เฉพาะจำนวนครั้งที่ซื้อ", "ຂໍ້ມູນເດີມບໍ່ໄດ້ລະບຸຈຳນວນຊິ້ນ ຫຼືແພັກ ຈຶ່ງຢືນຢັນໄດ້ສະເພາະຈຳນວນຄັ້ງທີ່ຊື້"))
	}
	if models.NormalizeExpenseSearch(search) == "@seven-rice" && list.Total > 0 {
		fmt.Fprintf(&body, "\n%s: %d %s\n%s\n", tr("Recorded purchases", "จำนวนครั้งที่บันทึก", "ຈຳນວນຄັ້ງທີ່ບັນທຶກ"), list.Total, tr("times", "ครั้ง", "ຄັ້ງ"), tr("Boxes per purchase were not recorded; transaction count is not a box quantity.", "ข้อมูลเดิมไม่ได้ระบุจำนวนกล่องต่อครั้ง จึงยืนยันได้เฉพาะจำนวนครั้งที่บันทึก", "ຂໍ້ມູນເດີມບໍ່ໄດ້ລະບຸຈຳນວນກ່ອງຕໍ່ຄັ້ງ ຈຶ່ງຢືນຢັນໄດ້ສະເພາະຈຳນວນຄັ້ງທີ່ບັນທຶກ"))
	}
	for i, x := range list.Items {
		name := names[x.CategoryID]
		if name == "" {
			name = tr("Unavailable category", "หมวดหมู่ไม่พร้อมใช้งาน", "ໝວດໝູ່ບໍ່ພ້ອມໃຊ້")
		}
		fmt.Fprintf(&body, "\n%d. %s\n%s %s · %s\n%s\n", (page-1)*10+i+1, x.Description, x.Currency, x.Amount, name, x.ExpenseDate.In(loc).Format("2006-01-02 15:04"))
	}
	if list.Total == 0 {
		if search == "" {
			body.WriteString(tr("No expenses in this period.", "ไม่มีค่าใช้จ่ายในช่วงนี้", "ບໍ່ມີຄ່າໃຊ້ຈ່າຍໃນຊ່ວງນີ້."))
		} else {
			body.WriteString(tr("No records match these filters. Try another spelling or period.", "ไม่พบรายการตรงกับตัวกรองนี้ ลองเปลี่ยนคำค้นหรือช่วงเวลา", "ບໍ່ພົບລາຍການຕາມຕົວກອງນີ້ ລອງປ່ຽນຄຳຄົ້ນ ຫຼືຊ່ວງເວລາ"))
		}
	}
	pageCommand := func(n int) string {
		return fmt.Sprintf("/details %s %s %d", start, end, n) + lineCategorySuffix(categoryID) + lineSearchSuffix(search)
	}
	buttons := []any{}
	if page > 1 {
		buttons = append(buttons, lineCommandButton(tr("Previous items", "รายการก่อนหน้า", "ລາຍການກ່ອນໜ້າ"), pageCommand(page-1)))
	}
	if int64(page) < pages {
		buttons = append(buttons, lineCommandButton(tr("More expenses", "รายการเพิ่มเติม", "ລາຍການເພີ່ມເຕີມ"), pageCommand(page+1)))
	}
	if start == end {
		day, _ := time.Parse("2006-01-02", start)
		buttons = append(buttons, lineCommandButton(tr("Previous day", "วันก่อนหน้า", "ມື້ກ່ອນໜ້າ"), "/day "+day.AddDate(0, 0, -1).Format("2006-01-02")+lineCategorySuffix(categoryID)+lineSearchSuffix(search)), lineCommandButton(tr("Next day", "วันถัดไป", "ມື້ຖັດໄປ"), "/day "+day.AddDate(0, 0, 1).Format("2006-01-02")+lineCategorySuffix(categoryID)+lineSearchSuffix(search)))
	} else if search == "" {
		buttons = append(buttons, lineCommandButton(tr("Summary", "สรุป", "ສະຫຼຸບ"), "/summary "+start+" "+end+lineCategorySuffix(categoryID)+lineSearchSuffix(search)))
	}
	buttons = append(buttons, lineURI(tr("Edit on web", "แก้ไขบนเว็บ", "ແກ້ໄຂໃນເວັບ"), s.FrontendURL+"/expenses"))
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
