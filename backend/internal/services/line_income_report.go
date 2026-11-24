package services

import (
	"context"
	"errors"
	"fmt"
	"myexpense/backend/internal/models"
	"strings"
	"time"
)

func (s *LineService) lineIncomeReport(ctx context.Context, job models.LineJob, account models.PlatformAccount, prefs models.UserSettings, args []string) error {
	tr := func(en, th, lo string) string { return botText(prefs.Language, en, th, lo) }
	invalid := func() error {
		return s.send(ctx, job, account.ID, tr("Use /income-report [YYYY-MM] [CURRENCY].", "ใช้ /income-report [YYYY-MM] [สกุลเงิน]", "ໃຊ້ /income-report [YYYY-MM] [ສະກຸນເງິນ]."), nil)
	}
	if len(args) > 2 {
		return invalid()
	}
	loc, e := time.LoadLocation(prefs.Timezone)
	if e != nil {
		return e
	}
	month := time.UnixMilli(job.Event.Timestamp).In(loc).Format("2006-01")
	currency := prefs.Currency
	if len(args) > 0 {
		month = args[0]
	}
	if len(args) == 2 {
		currency = args[1]
	}
	date, e := time.Parse("2006-01", month)
	if e != nil || date.Year() < 1 || date.Year() > 9998 {
		return invalid()
	}
	if s.Income == nil {
		return s.send(ctx, job, account.ID, tr("Income reports unavailable.", "รายงานรายรับไม่พร้อมใช้งาน", "ລາຍງານລາຍຮັບບໍ່ພ້ອມໃຊ້."), nil)
	}
	list, e := s.Income.List(ctx, account.UserID, map[string]string{"month": month, "currency": currency, "limit": "1"})
	if e != nil {
		var validation *models.ValidationError
		if errors.As(e, &validation) {
			return invalid()
		}
		return e
	}
	var body strings.Builder
	fmt.Fprintf(&body, "%s – %s\n%s · %s\n%s: %s\n%s: %s\n%s: %s\n%s\n", list.Start, list.End, list.Timezone, list.Currency, tr("Income received", "รายรับทั้งหมด", "ລາຍຮັບທັງໝົດ"), list.Summary.Received, tr("Spending", "ค่าใช้จ่าย", "ຄ່າໃຊ້ຈ່າຍ"), list.Summary.Spent, tr("Net change", "เงินเข้า − เงินออก", "ເງິນເຂົ້າ − ເງິນອອກ"), list.Summary.Net, tr("Net change is not your bank balance.", "ยอดสุทธิไม่ใช่เงินคงเหลือในบัญชีธนาคาร", "ຍອດສຸດທິບໍ່ແມ່ນຍອດເງິນໃນບັນຊີທະນາຄານ."))
	for i, source := range list.Summary.Sources {
		if i >= 10 {
			body.WriteString(tr("More sources on the website.", "ดูแหล่งรายรับเพิ่มเติมบนเว็บ", "ເບິ່ງແຫຼ່ງລາຍຮັບເພີ່ມໃນເວັບ."))
			break
		}
		fmt.Fprintf(&body, "\n%s: %s", source.Source, source.Total)
	}
	if list.Total == 0 {
		body.WriteString("\n" + tr("No income in this month and currency.", "ไม่มีรายรับในเดือนและสกุลเงินนี้", "ບໍ່ມີລາຍຮັບໃນເດືອນແລະສະກຸນເງິນນີ້."))
	}
	buttons := []any{lineCommandButton(tr("Previous", "ก่อนหน้า", "ກ່ອນໜ້າ"), "/income-report "+date.AddDate(0, -1, 0).Format("2006-01")+" "+list.Currency), lineCommandButton(tr("Next", "ถัดไป", "ຖັດໄປ"), "/income-report "+date.AddDate(0, 1, 0).Format("2006-01")+" "+list.Currency), lineURI(tr("Income", "รายรับ", "ລາຍຮັບ"), s.FrontendURL+"/income")}
	return s.send(ctx, job, account.ID, body.String(), buttons)
}
