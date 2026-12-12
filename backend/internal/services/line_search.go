package services

import (
	"fmt"
	"myexpense/backend/internal/models"
	"net/url"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

func extractLineSearch(args []string) ([]string, string, error) {
	clean := []string{}
	search := ""
	for _, arg := range args {
		if strings.HasPrefix(arg, "search=") {
			value, e := url.QueryUnescape(strings.TrimPrefix(arg, "search="))
			if e != nil || search != "" || strings.TrimSpace(value) == "" || utf8.RuneCountInString(value) > 200 || strings.ContainsFunc(value, unicode.IsControl) {
				return nil, "", fmt.Errorf("invalid search")
			}
			search = models.NormalizeExpenseSearch(value)
		} else {
			clean = append(clean, arg)
		}
	}
	return clean, search, nil
}
func lineSearchSuffix(search string) string {
	if search == "" {
		return ""
	}
	return " search=" + url.QueryEscape(search)
}
func lineSearchLabel(search, lang string) string {
	if strings.HasPrefix(search, "@labels:") {
		return botText(lang, "Matched saved item names", "รายการจริงที่ตรงกับคำถาม", "ລາຍການຈິງທີ່ກົງກັບຄຳຖາມ")
	}
	if models.NormalizeExpenseSearch(search) == "@seven-rice" {
		return botText(lang, "7-Eleven rice (including spelling variants)", "ข้าวเซเว่น (รวมชื่อสะกดต่างกัน)", "ເຂົ້າເຊເວັນ (ລວມຊື່ສະກົດຕ່າງກັນ)")
	}
	if models.NormalizeExpenseSearch(search) == "@tissue" {
		return botText(lang, "Tissue (including spelling variants)", "ทิชชู่ (รวมชื่อสะกดต่างกัน)", "ເຈ້ຍທິດຊູ (ລວມຊື່ສະກົດຕ່າງກັນ)")
	}
	if search == "@gaming" {
		return botText(lang, "Game top-ups / game items", "เติมเกม / ไอเทมเกม", "ຕື່ມເກມ / ໄອເທັມເກມ")
	}
	return search
}
func lineRequestedSearch(text string) string {
	for _, term := range models.ExpenseSearchTerms("@tissue") {
		if strings.Contains(strings.ToLower(text), term) {
			return "@tissue"
		}
	}
	for _, term := range models.ExpenseSearchTerms("@seven-rice") {
		if strings.Contains(strings.ToLower(text), term) {
			return "@seven-rice"
		}
	}
	for _, term := range []string{"เติมเกม", "เติมเกมส์", "เกมเท่าไหร่", "เกมเท่าไร", "game top", "gaming", "ຕື່ມເກມ"} {
		if strings.Contains(strings.ToLower(text), term) {
			return "@gaming"
		}
	}
	return ""
}
func bindLineSearch(command, search string) string {
	fields := strings.Fields(command)
	if len(fields) == 0 {
		return command
	}
	args, _, e := extractLineSearch(fields[1:])
	if e != nil {
		return command
	}
	return strings.Join(append([]string{fields[0]}, args...), " ") + lineSearchSuffix(search)
}
func lineCommandSearch(text, command string, state models.LineConversation) string {
	if current := lineRequestedSearch(text); current != "" {
		return current
	}
	fields := strings.Fields(command)
	if len(fields) > 0 {
		if _, query, e := extractLineSearch(fields[1:]); e == nil && query != "" {
			return query
		}
	}
	if lineCategoryFollowUp(text) {
		_, query, e := extractLineSearch(strings.Fields(state.LastCommand))
		if e == nil {
			return query
		}
	}
	return ""
}

// New item-history questions use the visible report period, not an invented today.
func lineItemHistoryPeriod(text, command string, state models.LineConversation, now time.Time) string {
	fields := strings.Fields(command)
	hasSearch := false
	if len(fields) > 0 {
		_, query, err := extractLineSearch(fields[1:])
		hasSearch = err == nil && query != ""
	}
	if lineRequestedSearch(text) == "" && !hasSearch {
		return command
	}
	for _, word := range []string{"วันนี้", "เมื่อวาน", "พรุ่งนี้", "วันก่อน", "สัปดาห์", "อาทิตย์", "เดือน", "ปี", "today", "yesterday", "week", "month", "year", "ມື້", "ເດືອນ", "ປີ"} {
		if strings.Contains(strings.ToLower(text), word) {
			return command
		}
	}
	if strings.ContainsFunc(text, unicode.IsDigit) {
		return command
	}
	fields = strings.Fields(state.LastCommand)
	if len(fields) > 0 {
		args, _, err := extractLineSearch(fields[1:])
		if err == nil {
			args, _, err = extractLineCategory(args)
			if err == nil {
				cmd := fields[0]
				if cmd == "/details" {
					cmd = "/summary"
					if len(args) == 1 {
						cmd = "/day"
					}
				}
				if period, err := parseLinePeriod(cmd, args, now); err == nil {
					return "/details " + period.start.Format("2006-01-02") + " " + period.end.Format("2006-01-02")
				}
			}
		}
	}
	return "/month " + now.Format("2006-01")
}
