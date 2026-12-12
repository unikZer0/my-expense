package services

import (
	"fmt"
	"math/big"
	"myexpense/backend/internal/models"
	"regexp"
	"strings"
	"unicode"
)

var diaryGroupedAmount = regexp.MustCompile(`^([0-9]{1,3}(?:[ \x{00a0}\x{202f}][0-9]{3})+)(.*)$`)
var diaryCurrency = regexp.MustCompile(`(?i)(\b(?:THB|LAK|USD|EUR|JPY|SGD)\b|บาท|กีบ|ກີບ|[$฿₭€¥])`)
var diaryHeading = regexp.MustCompile(`^[\s_—–-]*([0-9]{1,2})/([0-9]{1,2})/([0-9]{4})[\s_—–-]*$`)

// In this diary format space-grouped, currency-less amounts mean LAK.
// Explicit currency always wins. Date headings stay intact for the parser.
func normalizeDiaryText(message string) string {
	lines := strings.Split(message, "\n")
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		match := diaryGroupedAmount.FindStringSubmatch(trimmed)
		if len(match) == 0 {
			if total, ok := diaryQuantityTotal(trimmed); ok {
				lines[i] = total
			}
			continue
		}
		amount := strings.NewReplacer(" ", "", "\u00a0", "", "\u202f", "").Replace(match[1])
		rest := match[2]
		if !diaryCurrency.MatchString(rest) {
			rest = " LAK " + strings.TrimSpace(rest)
		}
		lines[i] = amount + rest
		if total, ok := diaryQuantityTotal(lines[i]); ok {
			lines[i] = total
		}
	}
	return strings.Join(lines, "\n")
}

// A dated, amount-first diary is an explicit entry payload, not a chat question.
func diaryEntryCount(message string) int {
	items, matched, err := datedDiaryExpenses(message, models.UserSettings{Currency: "THB"}, nil)
	if !matched || err != nil {
		return 0
	}
	return len(items)
}
func isDatedExpenseDiary(message string) bool {
	_, matched, _ := datedDiaryExpenses(message, models.UserSettings{Currency: "THB"}, nil)
	return matched
}

var diaryMonthHeading = regexp.MustCompile(`^[\s_—–-]*([0-9]{1,2})/([0-9]{4})[\s_—–-]*$`)
var diaryTrailingAmount = regexp.MustCompile(`^(.+?)\s+([0-9]+(?:\.[0-9]{1,4})?)(?:\s*(THB|LAK|USD|EUR|JPY|SGD|บาท|กีบ|ກີບ|[$฿₭€¥]))?\s*$`)

func diarySection(line string) bool {
	trimmed := strings.TrimSpace(line)
	lower := strings.ToLower(trimmed)
	switch lower {
	case "fix cost", "fixed cost", "fixed costs", "monthly supplies", "unexpected expenses", "ค่าใช้จ่ายประจำ", "ของใช้รายเดือน":
		return true
	}
	if strings.HasPrefix(trimmed, "—") || strings.HasPrefix(trimmed, "–") || strings.HasPrefix(trimmed, "---") {
		return !strings.ContainsFunc(trimmed, unicode.IsDigit)
	}
	return false
}

var diaryUnitPrice = regexp.MustCompile(`^\s*([0-9]+(?:\.[0-9]{1,4})?)`)
var diaryMultiplier = regexp.MustCompile(`[*×]\s*([0-9]+)`)

// The user's diary convention is unit price * quantity. Use decimal arithmetic.
func diaryQuantityTotal(line string) (string, bool) {
	if strings.Contains(strings.ToLower(line), "total") || strings.Contains(line, "รวม") {
		return "", false
	}
	price := diaryUnitPrice.FindStringSubmatchIndex(line)
	multipliers := diaryMultiplier.FindAllStringSubmatchIndex(line, -1)
	if price == nil || len(multipliers) != 1 {
		return "", false
	}
	m := multipliers[0]
	if m[1] < len(line) && line[m[1]] == '.' {
		return "", false
	}
	unit, ok := new(big.Rat).SetString(line[price[2]:price[3]])
	if !ok || unit.Sign() <= 0 {
		return "", false
	}
	count, ok := new(big.Int).SetString(line[m[2]:m[3]], 10)
	if !ok || count.Sign() <= 0 || count.Cmp(big.NewInt(1000)) > 0 {
		return "", false
	}
	total := new(big.Rat).Mul(unit, new(big.Rat).SetInt(count)).FloatString(4)
	if !validExpenseAmount(total, false) {
		return "", false
	}
	rest := strings.TrimSpace(line[price[1]:m[0]] + line[m[1]:])
	return fmt.Sprintf("%s %s (quantity %s; unit price %s; total already calculated)", total, rest, count.String(), unit.FloatString(4)), true
}
func repairDraftQuantities(draft *models.AIDraft) {
	for i := range draft.Expenses {
		entry := &draft.Expenses[i]
		if entry.Amount != nil {
			continue
		}
		normalized := normalizeDiaryText(entry.Notes)
		if !strings.Contains(normalized, "total already calculated") {
			continue
		}
		match := diaryUnitPrice.FindStringSubmatch(normalized)
		if len(match) < 2 {
			continue
		}
		amount := match[1]
		entry.Amount = &amount
		fields := []string{}
		for _, field := range entry.UnresolvedFields {
			if field != "amount" {
				fields = append(fields, field)
			}
		}
		entry.UnresolvedFields = fields
	}
}
