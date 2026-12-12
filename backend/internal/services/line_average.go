package services

import (
	"fmt"
	"math/big"
	"myexpense/backend/internal/models"
	"strings"
	"time"
)

func lineDailyAverageQuestion(text string) bool {
	text = strings.ToLower(strings.TrimSpace(text))
	english := (strings.Contains(text, "average") || strings.Contains(text, "avg")) && (strings.Contains(text, "day") || strings.Contains(text, "daily"))
	thai := strings.Contains(text, "เฉลี่ย") && strings.Contains(text, "วัน")
	lao := strings.Contains(text, "ສະເລ່ຍ") && (strings.Contains(text, "ມື້") || strings.Contains(text, "ວັນ"))
	return english || thai || lao
}

func lineAverageOnlyQuestion(text string) bool {
	text = strings.ToLower(strings.TrimSpace(text))
	return strings.Contains(text, "only average") || strings.Contains(text, "average only") ||
		strings.Contains(text, "เฉพาะค่าเฉลี่ย") || strings.Contains(text, "แค่ค่าเฉลี่ย") ||
		strings.Contains(text, "ສະເພາະຄ່າສະເລ່ຍ")
}

func lineAverageCommand(last string, prefs models.UserSettings, timestamp int64) string {
	loc, err := time.LoadLocation(prefs.Timezone)
	if err != nil {
		loc = time.UTC
	}
	now := time.UnixMilli(timestamp).In(loc)
	period := linePeriod{
		start: time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc),
		end:   time.Date(now.Year(), now.Month()+1, 0, 0, 0, 0, 0, loc),
		kind:  "average",
	}
	category, search := "", ""
	if fields := strings.Fields(last); len(fields) > 0 {
		searchArgs, savedSearch, searchErr := extractLineSearch(fields[1:])
		args, savedCategory, categoryErr := extractLineCategory(searchArgs)
		if searchErr == nil && categoryErr == nil {
			switch fields[0] {
			case "/today", "/day", "/week", "/month", "/year", "/summary", "/average":
				if parsed, parseErr := parseLinePeriod(fields[0], args, now); parseErr == nil {
					period = parsed
					category, search = savedCategory, savedSearch
				}
			}
		}
	}
	command := fmt.Sprintf("/average %s %s", period.start.Format("2006-01-02"), period.end.Format("2006-01-02"))
	return command + lineCategorySuffix(category) + lineSearchSuffix(search)
}

func lineDailyAverage(total string, period linePeriod, now time.Time) (string, int, bool) {
	amount, ok := new(big.Rat).SetString(total)
	if !ok || period.end.Before(period.start) {
		return "", 0, false
	}
	loc := period.start.Location()
	today := time.Date(now.In(loc).Year(), now.In(loc).Month(), now.In(loc).Day(), 0, 0, 0, 0, loc)
	end := period.end
	if today.Before(end) {
		end = today
	}
	if end.Before(period.start) {
		return "", 0, false
	}
	days := 0
	for day := period.start; !day.After(end); day = day.AddDate(0, 0, 1) {
		days++
	}
	if days == 0 {
		return "", 0, false
	}
	return new(big.Rat).Quo(amount, big.NewRat(int64(days), 1)).FloatString(4), days, true
}
