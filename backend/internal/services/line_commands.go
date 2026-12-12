package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"myexpense/backend/internal/models"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// botText supplies all supported languages without translating user-entered data.
func botText(lang, en, th, lo string) string {
	if lang == "th" {
		return th
	}
	if lang == "lo" {
		return lo
	}
	return en
}

type linePeriod struct {
	start, end time.Time
	kind       string
}

func parseLinePeriod(command string, args []string, now time.Time) (linePeriod, error) {
	bad := func() (linePeriod, error) {
		return linePeriod{}, fmt.Errorf("use /today, /day YYYY-MM-DD, /week [-1|YYYY-MM-DD], /month [-1|YYYY-MM], /year [-1|YYYY], /summary YYYY-MM-DD YYYY-MM-DD, /average YYYY-MM-DD YYYY-MM-DD")
	}
	loc := now.Location()
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	parse := func(layout, v string) (time.Time, error) {
		t, e := time.ParseInLocation(layout, v, loc)
		if e == nil && (t.Year() < 1 || t.Year() > 9998 || t.Format(layout) != v) {
			e = fmt.Errorf("invalid date")
		}
		return t, e
	}
	if command == "/summary" || command == "/average" {
		if len(args) != 2 {
			return bad()
		}
		a, e := parse("2006-01-02", args[0])
		if e != nil {
			return bad()
		}
		b, e := parse("2006-01-02", args[1])
		if e != nil || b.Before(a) || b.After(a.AddDate(0, 0, 3659)) {
			return bad()
		}
		kind := "range"
		if command == "/average" {
			kind = "average"
		}
		return linePeriod{a, b, kind}, nil
	}
	if len(args) > 1 {
		return bad()
	}
	if command == "/today" {
		if len(args) != 0 {
			return bad()
		}
		return linePeriod{day, day, "day"}, nil
	}
	if command == "/day" {
		if len(args) != 1 {
			return bad()
		}
		t, e := parse("2006-01-02", args[0])
		if e != nil {
			return bad()
		}
		return linePeriod{t, t, "day"}, nil
	}
	t := day
	offset := 0
	if len(args) == 1 {
		v := args[0]
		if v == "0" || strings.HasPrefix(v, "+") || strings.HasPrefix(v, "-") {
			n, e := strconv.Atoi(v)
			if e != nil || n < -1000 || n > 1000 {
				return bad()
			}
			offset = n
		} else {
			layout := "2006-01-02"
			if command == "/month" {
				layout = "2006-01"
			}
			if command == "/year" {
				layout = "2006"
			}
			var e error
			t, e = parse(layout, v)
			if e != nil {
				return bad()
			}
		}
	}
	var a, b time.Time
	switch command {
	case "/week":
		a = t.AddDate(0, 0, -(int(t.Weekday())+6)%7+offset*7)
		b = a.AddDate(0, 0, 6)
	case "/month":
		a = time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, loc).AddDate(0, offset, 0)
		b = a.AddDate(0, 1, -1)
	case "/year":
		a = time.Date(t.Year()+offset, 1, 1, 0, 0, 0, 0, loc)
		b = a.AddDate(1, 0, -1)
	default:
		return bad()
	}
	if a.Year() < 1 || b.Year() > 9998 {
		return bad()
	}
	return linePeriod{a, b, strings.TrimPrefix(command, "/")}, nil
}
func (p linePeriod) move(n int) string {
	a, b := p.start, p.end
	switch p.kind {
	case "week":
		return "/week " + a.AddDate(0, 0, n*7).Format("2006-01-02")
	case "month":
		return "/month " + a.AddDate(0, n, 0).Format("2006-01")
	case "year":
		return "/year " + a.AddDate(n, 0, 0).Format("2006")
	case "day":
		return "/day " + a.AddDate(0, 0, n).Format("2006-01-02")
	default:
		days := 0
		for d := a; !d.After(b); d = d.AddDate(0, 0, 1) {
			days++
		}
		command := "/summary"
		if p.kind == "average" {
			command = "/average"
		}
		return command + " " + a.AddDate(0, 0, n*days).Format("2006-01-02") + " " + b.AddDate(0, 0, n*days).Format("2006-01-02")
	}
}
func lineCommandButton(label, text string) any {
	return map[string]any{"type": "message", "label": label, "text": text}
}

// processCommand runs only after the webhook's account and owner binding is checked.
func (s *LineService) processCommand(ctx context.Context, job models.LineJob, account models.PlatformAccount, prefs models.UserSettings, text string) (bool, error) {
	parts := strings.Fields(text)
	if len(parts) == 0 || !strings.HasPrefix(parts[0], "/") {
		return false, nil
	}
	command, args := strings.ToLower(parts[0]), parts[1:]
	if command == "/diary" || command == "/add" || command == "/income" {
		return false, nil
	}
	lang := prefs.Language
	tr := func(en, th, lo string) string { return botText(lang, en, th, lo) }
	send := func(body string, buttons ...any) (bool, error) {
		return true, s.send(ctx, job, account.ID, body, buttons)
	}
	fail := func(usage string) (bool, error) {
		return send(tr("Invalid arguments. Example: ", "รูปแบบไม่ถูกต้อง ตัวอย่าง: ", "ຮູບແບບບໍ່ຖືກຕ້ອງ. ຕົວຢ່າງ: ") + usage)
	}
	web := func(path string) any {
		return lineURI(tr("Open website", "เปิดเว็บไซต์", "ເປີດເວັບໄຊ"), s.FrontendURL+path)
	}
	switch command {
	case "/help":
		if len(args) != 0 {
			return fail("/help")
		}
		return send(tr("Commands", "คำสั่ง", "ຄຳສັ່ງ") + "\n/help /settings\n/language en|th|lo\n/currency THB|LAK|USD|EUR|JPY|SGD\n/timezone Asia/Bangkok\n/diary " + tr("coffee 50", "กาแฟ 50", "ກາເຟ 50") + "\n/add " + tr("coffee 50", "กาแฟ 50", "ກາເຟ 50") + "\n/income " + tr("salary 30000 THB", "เงินเดือน 30000 THB", "ເງິນເດືອນ 30000 THB") + "\n/income-report 2026-11 THB\n/recent /categories\n/today\n/day 2026-11-10\n/details 2026-11-10\n/week -1\n/month 2026-11\n/year 2026\n/summary 2026-11-01 2026-11-23\n/average 2026-11-01 2026-11-23\n/budget 2026-11\n/undo\n" + tr("Complete entries save immediately. Cancel within 10 minutes using the saved message button; Edit opens the website.", "ข้อมูลครบจะบันทึกทันที กดยกเลิกในข้อความภายใน 10 นาที หรือแก้ไขบนเว็บ", "ຂໍ້ມູນຄົບຈະບັນທຶກທັນທີ. ກົດຍົກເລີກໃນຂໍ້ຄວາມພາຍໃນ 10 ນາທີ ຫຼືແກ້ໄຂໃນເວັບ."))
	case "/settings":
		if len(args) != 0 {
			return fail("/settings")
		}
		return send(fmt.Sprintf("%s\n%s: %s\n%s: %s\n%s: %s", tr("Settings", "การตั้งค่า", "ການຕັ້ງຄ່າ"), tr("Language", "ภาษา", "ພາສາ"), prefs.Language, tr("Currency", "สกุลเงิน", "ສະກຸນເງິນ"), prefs.Currency, tr("Timezone", "เขตเวลา", "ເຂດເວລາ"), prefs.Timezone), web("/settings"))
	case "/language", "/currency", "/timezone":
		usage := "/language th|lo|en"
		if command == "/currency" {
			usage = "/currency LAK"
		}
		if command == "/timezone" {
			usage = "/timezone Asia/Bangkok"
		}
		if len(args) != 1 {
			return fail(usage)
		}
		value := args[0]
		patch := models.SettingsPatch{}
		if command == "/language" {
			patch.Language = &value
		}
		if command == "/currency" {
			patch.Currency = &value
		}
		if command == "/timezone" {
			patch.Timezone = &value
		}
		saved, e := s.Settings.Update(ctx, account.UserID, patch)
		if e != nil {
			var v *models.ValidationError
			if errors.As(e, &v) {
				return fail(usage)
			}
			return true, e
		}
		return send(botText(saved.Language, "Settings saved", "บันทึกการตั้งค่าแล้ว", "ບັນທຶກການຕັ້ງຄ່າແລ້ວ") + fmt.Sprintf("\n%s · %s · %s", saved.Language, saved.Currency, saved.Timezone))
	case "/income-report":
		return true, s.lineIncomeReport(ctx, job, account, prefs, args)
	case "/details":
		return true, s.lineExpenseDetails(ctx, job, account, prefs, args)
	case "/today", "/day", "/week", "/month", "/year", "/summary", "/average":
		searchArgs, search, searchErr := extractLineSearch(args)
		if searchErr != nil {
			return fail("/details YYYY-MM-DD search=keyword")
		}
		args = searchArgs
		cleanArgs, categoryID, filterErr := extractLineCategory(args)
		if filterErr != nil {
			return fail("/details YYYY-MM-DD category=UUID")
		}
		args = cleanArgs
		categoryName := ""
		if categoryID != "" {
			if s.Categories == nil {
				return fail("/categories")
			}
			category, categoryErr := s.Categories.Get(ctx, account.UserID, categoryID)
			if categoryErr != nil {
				return fail("/categories")
			}
			categoryName = lineCategoryDisplay(category.Name, lang)
		}

		page := 1
		pageArg := -1
		if (command == "/summary" || command == "/average") && len(args) == 3 {
			pageArg = 2
		}
		if (command == "/day" || command == "/week" || command == "/month" || command == "/year") && len(args) == 2 {
			pageArg = 1
		}
		if pageArg >= 0 {
			n, e := strconv.Atoi(args[pageArg])
			if e != nil || n < 1 || n > 100000 {
				return fail("/summary 2026-11-01 2026-11-30 2")
			}
			page = n
			args = args[:pageArg]
		}
		loc, e := time.LoadLocation(prefs.Timezone)
		if e != nil {
			return true, e
		}
		period, e := parseLinePeriod(command, args, time.UnixMilli(job.Event.Timestamp).In(loc))
		if e != nil {
			return fail(e.Error())
		}
		// Every one-day lookup includes its saved items immediately, even when AI
		// chooses a summary command rather than /details.
		if command != "/average" && (period.start.Equal(period.end) || search != "") {
			detailArgs := []string{period.start.Format("2006-01-02"), period.end.Format("2006-01-02"), strconv.Itoa(page)}
			if categoryID != "" {
				detailArgs = append(detailArgs, "category="+categoryID)
			}
			if search != "" {
				detailArgs = append(detailArgs, "search="+url.QueryEscape(search))
			}
			return true, s.lineExpenseDetails(ctx, job, account, prefs, detailArgs)
		}
		if s.Reports == nil {
			return send(tr("Reports unavailable.", "รายงานไม่พร้อมใช้งาน", "ລາຍງານບໍ່ພ້ອມໃຊ້."))
		}
		var body strings.Builder
		fmt.Fprintf(&body, "%s – %s\n%s\n", period.start.Format("2006-01-02"), period.end.Format("2006-01-02"), prefs.Timezone)
		if categoryID != "" {
			fmt.Fprintf(&body, "%s: %s\n", tr("Category", "หมวดหมู่", "ໝວດໝູ່"), categoryName)
		}
		convertedAverageShown := false
		if s.Reports.Rates != nil {
			converted, err := s.Reports.Get(ctx, account.UserID, "summary", map[string]string{"start_date": period.start.Format("2006-01-02"), "end_date": period.end.Format("2006-01-02"), "currency": prefs.Currency, "category_id": categoryID, "search": search, "convert": "true"})
			if err == nil && converted.Count > 0 {
				if command == "/average" {
					average, days, ok := lineDailyAverage(converted.Total, period, time.UnixMilli(job.Event.Timestamp).In(loc))
					if ok {
						fmt.Fprintf(&body, "%s\n%s %s %s\n%s: %s %s\n%s: %d\n\n", tr("Converted daily average (historical daily rates)", "ค่าเฉลี่ยต่อวันตามอัตราวันที่จ่าย", "ຄ່າສະເລ່ຍຕໍ່ມື້ຕາມອັດຕາວັນທີຈ່າຍ"), prefs.Currency, average, tr("per day", "ต่อวัน", "ຕໍ່ມື້"), tr("Total", "ยอดรวม", "ຍອດລວມ"), prefs.Currency, converted.Total, tr("Elapsed days", "จำนวนวันที่ใช้คำนวณ", "ຈຳນວນມື້ທີ່ຄິດໄລ່"), days)
						convertedAverageShown = true
					}
				} else {
					fmt.Fprintf(&body, "%s\n%s %s\n%s\n\n", tr("Converted total (historical daily rates)", "ยอดรวมเทียบตามอัตราวันที่จ่าย", "ຍອດລວມແປງຕາມອັດຕາວັນທີ່ຈ່າຍ"), prefs.Currency, converted.Total, tr("Original currency breakdown below", "ยอดต้นฉบับแยกตามสกุลเงินด้านล่าง", "ຍອດຕົ້ນສະບັບແຍກຕາມສະກຸນເງິນຂ້າງລຸ່ມ"))
				}
			} else if err != nil {
				body.WriteString(tr("Conversion unavailable; original amounts below.\n", "ยังแปลงยอดไม่ได้ แสดงยอดต้นฉบับด้านล่าง\n", "ຍັງແປງຍອດບໍ່ໄດ້ ສະແດງຍອດຕົ້ນສະບັບຂ້າງລຸ່ມ\n"))
			}
		}
		found := convertedAverageShown
		now := time.UnixMilli(job.Event.Timestamp).In(loc)
		for _, currency := range []string{"THB", "LAK", "USD", "EUR", "JPY", "SGD"} {
			report, e := s.Reports.Get(ctx, account.UserID, "summary", map[string]string{"start_date": period.start.Format("2006-01-02"), "end_date": period.end.Format("2006-01-02"), "currency": currency, "category_id": categoryID, "search": search})
			if e != nil {
				return true, e
			}
			if report.Count == 0 {
				continue
			}
			found = true
			if command == "/average" {
				if convertedAverageShown {
					continue
				}
				average, days, ok := lineDailyAverage(report.Total, period, now)
				if !ok {
					continue
				}
				fmt.Fprintf(&body, "\n%s · %s %s %s\n%s: %s %s\n%s: %d\n", tr("Daily average", "เฉลี่ยต่อวัน", "ສະເລ່ຍຕໍ່ມື້"), currency, average, tr("per day", "ต่อวัน", "ຕໍ່ມື້"), tr("Total", "ยอดรวม", "ຍອດລວມ"), currency, report.Total, tr("Elapsed days", "จำนวนวันที่ใช้คำนวณ", "ຈຳນວນມື້ທີ່ຄິດໄລ່"), days)
				continue
			}
			fmt.Fprintf(&body, "\n%s %s · %d %s\n", currency, report.Total, report.Count, tr("expenses", "รายการ", "ລາຍການ"))
			for _, c := range report.Categories {
				fmt.Fprintf(&body, "%s: %s\n", c.Name, c.Total)
			}
		}
		if !found {
			body.WriteString(tr("No expenses in this period.", "ไม่มีค่าใช้จ่ายในช่วงนี้", "ບໍ່ມີຄ່າໃຊ້ຈ່າຍໃນຊ່ວງນີ້."))
		}
		chunks := splitLineReport(body.String())
		pages := (len(chunks) + 4) / 5
		if page > pages {
			return fail("/summary " + period.start.Format("2006-01-02") + " " + period.end.Format("2006-01-02"))
		}
		buttons := []any{lineCommandButton(tr("Previous", "ก่อนหน้า", "ກ່ອນໜ້າ"), period.move(-1)+lineCategorySuffix(categoryID)+lineSearchSuffix(search)), lineCommandButton(tr("Next", "ถัดไป", "ຖັດໄປ"), period.move(1)+lineCategorySuffix(categoryID)+lineSearchSuffix(search)), lineCommandButton(tr("Choose period", "เลือกช่วงเวลา", "ເລືອກຊ່ວງເວລາ"), "/help"), web("/reports")}
		buttons = append(buttons, lineCommandButton(tr("View expenses", "ดูรายการค่าใช้จ่าย", "ເບິ່ງລາຍການຄ່າໃຊ້ຈ່າຍ"), "/details "+period.start.Format("2006-01-02")+" "+period.end.Format("2006-01-02")+lineCategorySuffix(categoryID)+lineSearchSuffix(search)))
		pageCommand := func(n int) string {
			switch period.kind {
			case "day":
				return fmt.Sprintf("/day %s %d", period.start.Format("2006-01-02"), n) + lineCategorySuffix(categoryID) + lineSearchSuffix(search)
			case "week":
				return fmt.Sprintf("/week %s %d", period.start.Format("2006-01-02"), n) + lineCategorySuffix(categoryID) + lineSearchSuffix(search)
			case "month":
				return fmt.Sprintf("/month %s %d", period.start.Format("2006-01"), n) + lineCategorySuffix(categoryID) + lineSearchSuffix(search)
			case "year":
				return fmt.Sprintf("/year %s %d", period.start.Format("2006"), n) + lineCategorySuffix(categoryID) + lineSearchSuffix(search)
			}
			command := "/summary"
			if period.kind == "average" {
				command = "/average"
			}
			return fmt.Sprintf("%s %s %s %d", command, period.start.Format("2006-01-02"), period.end.Format("2006-01-02"), n) + lineCategorySuffix(categoryID) + lineSearchSuffix(search)
		}
		if page > 1 {
			buttons = append(buttons, lineCommandButton(tr("Earlier categories", "หมวดหมู่ก่อนหน้า", "ໝວດໝູ່ກ່ອນໜ້າ"), pageCommand(page-1)))
		}
		if page < pages {
			buttons = append(buttons, lineCommandButton(tr("More categories", "หมวดหมู่เพิ่มเติม", "ໝວດໝູ່ເພີ່ມເຕີມ"), pageCommand(page+1)))
		}
		start, end := (page-1)*5, page*5
		if end > len(chunks) {
			end = len(chunks)
		}
		messages := []any{}
		for i := start; i < end; i++ {
			var part []any
			var quick []any
			if i == end-1 {
				quick = buttons
			}
			if e := json.Unmarshal(lineMessage(chunks[i], quick), &part); e != nil {
				return true, e
			}
			messages = append(messages, part...)
		}
		raw, e := json.Marshal(messages)
		if e != nil {
			return true, e
		}
		return true, s.Repo.Complete(ctx, job, &models.LineDelivery{Subject: account.Subject, AccountID: account.ID, Messages: raw})
	case "/categories":
		if len(args) != 0 {
			return fail("/categories")
		}
		if s.Categories == nil {
			return send("/categories: unavailable")
		}
		items, e := s.Categories.List(ctx, account.UserID)
		if e != nil {
			return true, e
		}
		names := map[string]string{}
		for _, c := range items {
			names[c.ID] = c.Name
		}
		var body strings.Builder
		body.WriteString(tr("Categories", "หมวดหมู่", "ໝວດໝູ່"))
		for i, c := range items {
			if i >= 20 {
				body.WriteString("\n…")
				break
			}
			body.WriteString("\n" + shortLineText(c.Name, 40))
			if c.ParentID != nil {
				body.WriteString(" ← " + shortLineText(names[*c.ParentID], 30))
			}
		}
		return send(body.String(), web("/categories"))
	case "/recent":
		if len(args) != 0 {
			return fail("/recent")
		}
		if s.Expenses == nil {
			return send("/recent: unavailable")
		}
		list, e := s.Expenses.List(ctx, account.UserID, map[string]string{"limit": "5", "sort_by": "date", "sort_order": "desc"})
		if e != nil {
			return true, e
		}
		loc, e := time.LoadLocation(prefs.Timezone)
		if e != nil {
			return true, e
		}
		var body strings.Builder
		body.WriteString(tr("Recent expenses", "ค่าใช้จ่ายล่าสุด", "ຄ່າໃຊ້ຈ່າຍຫຼ້າສຸດ"))
		buttons := []any{}
		for i, x := range list.Items {
			fmt.Fprintf(&body, "\n%d. %s · %s %s · %s", i+1, shortLineText(x.Description, 80), x.Amount, x.Currency, x.ExpenseDate.In(loc).Format("2006-01-02"))
			buttons = append(buttons, lineURI(fmt.Sprintf("%s %d", tr("Edit / delete", "แก้ไข / ลบ", "ແກ້ໄຂ / ລຶບ"), i+1), s.FrontendURL+"/expenses/"+x.ID))
		}
		if len(list.Items) == 0 {
			body.WriteString("\n" + tr("No expenses yet.", "ยังไม่มีค่าใช้จ่าย", "ຍັງບໍ່ມີຄ່າໃຊ້ຈ່າຍ."))
		}
		buttons = append(buttons, web("/expenses"))
		return send(body.String(), buttons...)
	case "/budget":
		loc, e := time.LoadLocation(prefs.Timezone)
		if e != nil {
			return true, e
		}
		month := time.UnixMilli(job.Event.Timestamp).In(loc).Format("2006-01")
		if len(args) > 1 {
			return fail("/budget 2026-11")
		}
		if len(args) == 1 {
			month = args[0]
		}
		date, e := time.Parse("2006-01", month)
		if e != nil || date.Year() < 1900 || date.Year() > 2100 {
			return fail("/budget 2026-11")
		}
		if s.Plans == nil {
			return send("/budget: unavailable")
		}
		plans, e := s.Plans.List(ctx, account.UserID, "budget")
		if e != nil {
			return true, e
		}
		var body strings.Builder
		fmt.Fprintf(&body, "%s · %s\n", tr("Budgets", "งบประมาณ", "ງົບປະມານ"), month)
		count := 0
		for _, p := range plans {
			if !strings.HasPrefix(p.Date, month+"-") {
				continue
			}
			count++
			if count > 8 {
				continue
			}
			scope := tr("Category budget", "งบหมวดหมู่", "ງົບໝວດໝູ່")
			if p.CategoryID == "" {
				scope = tr("All categories", "ทุกหมวดหมู่", "ທຸກໝວດໝູ່")
			}
			fmt.Fprintf(&body, "\n%s (%s)\n%s: %s %s\n%s: %s %s\n%s: %s %s\n", shortLineText(p.Name, 60), scope, tr("Budget", "วงเงินงบ", "ວົງເງິນງົບ"), p.Currency, cardDecimal(p.Amount), tr("Spent", "ใช้ไปแล้ว", "ໃຊ້ໄປແລ້ວ"), p.Currency, cardDecimal(p.Spent), tr("Remaining budget", "งบคงเหลือ", "ງົບຍັງເຫຼືອ"), p.Currency, cardDecimal(p.Remaining))
		}
		if count == 0 {
			body.WriteString(tr("No budgets for this month.", "ไม่มีงบประมาณสำหรับเดือนนี้", "ບໍ່ມີງົບປະມານສຳລັບເດືອນນີ້."))
		}
		return send(body.String(), web("/budgets"))
	case "/undo":
		if len(args) != 0 {
			return fail("/undo")
		}
		if r, ok := s.Repo.(interface {
			LatestLineSave(context.Context, string, string) (string, string, error)
		}); ok {
			kind, id, e := r.LatestLineSave(ctx, account.UserID, account.ID)
			if e != nil {
				return true, e
			}
			if id != "" && kind == "income" && s.Income != nil {
				batch, e := s.Income.Repo.SavedForLine(ctx, account.UserID, id, account.ID)
				if e != nil {
					return true, e
				}
				return true, s.queueIncome(ctx, job, account, batch, lang, prefs.Timezone)
			}
			if id != "" && kind == "expense" && s.Parser != nil {
				batch, e := s.savedBatch(ctx, account, id)
				if e != nil {
					return true, e
				}
				return true, s.queueSaved(ctx, job, account, batch, lang)
			}
		}
		return send(tr("No eligible expense save. For income, use Cancel on its original saved message within 10 minutes.", "ไม่มีรายการค่าใช้จ่ายที่ยกเลิกได้ สำหรับรายรับ ให้กดยกเลิกในข้อความเดิมภายใน 10 นาที", "ບໍ່ມີລາຍຈ່າຍທີ່ຍົກເລີກໄດ້. ສຳລັບລາຍຮັບ ໃຫ້ກົດຍົກເລີກໃນຂໍ້ຄວາມເດີມພາຍໃນ 10 ນາທີ."))
	case "/confirm", "/cancel":
		return send(tr("Complete entries are saved immediately. Use Cancel on the specific saved message within 10 minutes, or Edit on the website. Text commands do not change a different entry.", "ข้อมูลครบจะบันทึกทันที กดยกเลิกในข้อความรายการนั้นภายใน 10 นาที หรือแก้ไขบนเว็บ คำสั่งนี้จะไม่เปลี่ยนรายการอื่น", "ຂໍ້ມູນຄົບຈະບັນທຶກທັນທີ. ກົດຍົກເລີກໃນຂໍ້ຄວາມນັ້ນພາຍໃນ 10 ນາທີ ຫຼືແກ້ໄຂໃນເວັບ."))
	case "/link":
		return send(tr("Connect LINE Login in Profile, then add the bot. No linking code is needed.", "เชื่อม LINE Login ในโปรไฟล์ แล้วเพิ่มเพื่อนบอท ไม่ต้องใช้รหัสเชื่อมต่อ", "ເຊື່ອມ LINE Login ໃນໂປຣໄຟລ໌ ແລ້ວເພີ່ມເພື່ອນບອທ ບໍ່ຕ້ອງໃຊ້ລະຫັດ."), web("/profile"))
	default:
		return send(tr("Unknown command. Use /help.", "ไม่พบคำสั่ง ใช้ /help เพื่อดูคำสั่ง", "ບໍ່ພົບຄຳສັ່ງ. ໃຊ້ /help."))
	}
}

// splitLineReport preserves the entire report, including non-ASCII names.
// 2200 runes also fit LINE's UTF-16 length limit for supplementary characters.
func splitLineReport(text string) []string {
	remaining := []rune(text)
	chunks := []string{}
	for len(remaining) > 2200 {
		cut := 2200
		for i := cut - 1; i >= 1100; i-- {
			if remaining[i] == '\n' {
				cut = i + 1
				break
			}
		}
		chunks = append(chunks, string(remaining[:cut]))
		remaining = remaining[cut:]
	}
	if len(remaining) > 0 {
		chunks = append(chunks, string(remaining))
	}
	if len(chunks) == 0 {
		chunks = append(chunks, " ")
	}
	return chunks
}
