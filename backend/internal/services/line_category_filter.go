package services

import (
	"fmt"
	"myexpense/backend/internal/models"
	"strings"
	"unicode"
)

func extractLineCategory(args []string) ([]string, string, error) {
	clean := []string{}
	category := ""
	for _, arg := range args {
		if strings.HasPrefix(arg, "category=") {
			id := strings.TrimPrefix(arg, "category=")
			if category != "" || !categoryUUID.MatchString(id) {
				return nil, "", fmt.Errorf("invalid category filter")
			}
			category = strings.ToLower(id)
		} else {
			clean = append(clean, arg)
		}
	}
	return clean, category, nil
}
func lineCategorySuffix(id string) string {
	if id == "" {
		return ""
	}
	return " category=" + id
}
func lineCategoryDisplay(name, lang string) string {
	labels := map[string][2]string{"Other": {"อื่น ๆ", "ອື່ນໆ"}, "Food": {"อาหาร", "ອາຫານ"}, "Food & drinks": {"อาหารและเครื่องดื่ม", "ອາຫານແລະເຄື່ອງດື່ມ"}, "Bills": {"บิลและบริการ", "ບິນແລະບໍລິການ"}, "Shopping": {"ช้อปปิ้ง", "ຊື້ເຄື່ອງ"}, "Transport": {"การเดินทาง", "ການເດີນທາງ"}}
	if pair, ok := labels[name]; ok {
		if lang == "th" {
			return pair[0]
		}
		if lang == "lo" {
			return pair[1]
		}
	}
	return name
}
func lineCategoryAliases(c models.Category) []string {
	aliases := []string{c.Name}
	if !c.System {
		return aliases
	}
	switch c.Name {
	case "Other":
		aliases = append(aliases, "others", "อื่นๆ", "อื่น ๆ", "หมวดอื่น", "ອື່ນໆ", "ອື່ນ ໆ")
	case "Food", "Food & drinks":
		aliases = append(aliases, "อาหาร", "อาหารและเครื่องดื่ม", "ອາຫານ")
	case "Transport":
		aliases = append(aliases, "เดินทาง", "ขนส่ง", "ການເດີນທາງ")
	case "Shopping":
		aliases = append(aliases, "ซื้อของ", "ชอปปิง", "ช้อปปิ้ง", "ช็อปปิ้ง", "ของใช้", "ຊື້ເຄື່ອງ", "ຊື້ຂອງ")
	case "Bills":
		aliases = append(aliases, "บิล", "บิลและบริการ", "ບິນ")
	}
	return aliases
}
func lineContainsAlias(text, alias string) bool {
	haystack, needle := []rune(strings.ToLower(text)), []rune(strings.ToLower(strings.TrimSpace(alias)))
	if len(needle) == 0 {
		return false
	}
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if string(haystack[i:i+len(needle)]) != string(needle) {
			continue
		}
		// English names must match complete words ("Other" must not match "another").
		if needle[0] < 128 && unicode.IsLetter(needle[0]) {
			if i > 0 && (unicode.IsLetter(haystack[i-1]) || unicode.IsDigit(haystack[i-1])) {
				continue
			}
			end := i + len(needle)
			if end < len(haystack) && (unicode.IsLetter(haystack[end]) || unicode.IsDigit(haystack[end])) {
				continue
			}
		}
		return true
	}
	return false
}
func lineAllCategories(text string) bool {
	for _, negated := range []string{"ไม่ใช่ทุกหมวด", "ไม่เอาทุกหมวด", "not all categories", "not every category", "ບໍ່ແມ່ນທຸກໝວດ"} {
		if strings.Contains(strings.ToLower(text), negated) {
			return false
		}
	}
	for _, term := range []string{"all categories", "all category", "ทุกหมวด", "รวมทุกหมวด", "ທຸກໝວດ", "overall spending"} {
		if lineContainsAlias(text, term) {
			return true
		}
	}
	return false
}
func lineAffirmative(text string) bool {
	switch strings.ToLower(strings.Trim(strings.TrimSpace(text), ".!? ")) {
	case "yes", "yes please", "yep", "yeah", "ok", "okay", "ใช่", "ใช่ครับ", "ใช่ค่ะ", "ได้", "ตกลง", "แม่น", "ແມ່ນ", "ໄດ້", "ຕົກລົງ":
		return true
	}
	return false
}
func requestedLineCategory(text string, state models.LineConversation, categories []models.Category) (string, bool) {
	if lineAllCategories(text) {
		return "", true
	}
	match := func(input string) string {
		best, length := "", 0
		for _, c := range categories {
			for _, alias := range lineCategoryAliases(c) {
				size := len([]rune(alias))
				if size > length && lineContainsAlias(input, alias) {
					best = c.ID
					length = size
				}
			}
		}
		return best
	}
	if id := match(text); id != "" {
		return id, false
	}
	if lineAffirmative(text) {
		for i := len(state.History) - 1; i >= 0; i-- {
			if state.History[i].Role != "user" {
				continue
			}
			if lineAllCategories(state.History[i].Content) {
				return "", true
			}
			if id := match(state.History[i].Content); id != "" {
				return id, false
			}
		}
	}
	_, id, e := extractLineCategory(strings.Fields(state.LastCommand))
	if e == nil {
		return id, false
	}
	return "", false
}
func bindLineCategory(command, id string, clear bool) string {
	fields := strings.Fields(command)
	if len(fields) == 0 {
		return command
	}
	switch fields[0] {
	case "/today", "/day", "/week", "/month", "/year", "/summary", "/details":
	default:
		return command
	}
	args, existing, e := extractLineCategory(fields[1:])
	if e != nil {
		return command
	}
	if id == "" && !clear {
		id = existing
	}
	return strings.Join(append([]string{fields[0]}, args...), " ") + lineCategorySuffix(id)
}

func lineCategoryFollowUp(text string) bool {
	if lineAffirmative(text) {
		return true
	}
	normalized := strings.Join(strings.Fields(strings.ToLower(strings.Trim(text, " .!?"))), " ")
	switch normalized {
	case "more", "show more", "please show more", "details", "show details", "previous", "next", "previous month", "last month", "next month", "same period", "แล้วเดือนก่อนล่ะ", "แล้วเดือนนี้ล่ะ", "แล้วเดือนถัดไปล่ะ", "เมื่อวานล่ะ", "วันนี้ล่ะ", "ขอรายละเอียด", "รายละเอียด", "รายละเอียดทั้งหมด", "ดูต่อ", "ລາຍລະອຽດ", "ເດືອນກ່ອນ":
		return true
	}
	return false
}

// A new explicit category outranks context. A validated model choice may resolve
// a new paraphrase; genuine follow-ups retain the active category instead.
func lineCommandCategory(text, command string, state models.LineConversation, categories []models.Category) (string, bool, bool) {
	selected, clear := requestedLineCategory(text, state, categories)
	explicit, _ := requestedLineCategory(text, models.LineConversation{}, categories)
	if clear || explicit != "" {
		return selected, clear, true
	}
	fields := strings.Fields(command)
	if len(fields) == 0 {
		return selected, clear, true
	}
	_, modelCategory, err := extractLineCategory(fields[1:])
	if err != nil {
		return "", false, false
	}
	if modelCategory != "" {
		available := false
		for _, c := range categories {
			if c.ID == modelCategory {
				available = true
				break
			}
		}
		if !available {
			return "", false, false
		}
		if !lineCategoryFollowUp(text) {
			selected = modelCategory
		}
	}
	return selected, clear, true
}
