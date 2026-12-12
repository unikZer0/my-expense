package services

import (
	"encoding/json"
	"regexp"
	"strings"
)

const lineCardPurple = "#6D28D9"

var lineCardMoneyPrefix = regexp.MustCompile(`\b(THB|LAK|USD|EUR|JPY|SGD)\s+(-?\d+(?:\.\d+)?)\b`)
var lineCardMoneySuffix = regexp.MustCompile(`\b(-?\d+(?:\.\d+)?)\s+(THB|LAK|USD|EUR|JPY|SGD)\b`)
var lineCardDecimalLiteral = regexp.MustCompile(`^-?\d+\.\d+$`)
var lineCardItem = regexp.MustCompile(`^\d+\.\s`)
var lineCardDate = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}`)

// cardDecimal formats a decimal string without converting money to floating point.
func cardDecimal(value string) string {
	parts := strings.SplitN(value, ".", 2)
	if len(parts) == 1 {
		return parts[0] + ".00"
	}
	fraction := strings.TrimRight(parts[1], "0")
	for len(fraction) < 2 {
		fraction += "0"
	}
	return parts[0] + "." + fraction
}
func formatLineCardMoney(text string) string {
	text = lineCardMoneyPrefix.ReplaceAllStringFunc(text, func(value string) string {
		p := lineCardMoneyPrefix.FindStringSubmatch(value)
		return p[1] + " " + cardDecimal(p[2])
	})
	return lineCardMoneySuffix.ReplaceAllStringFunc(text, func(value string) string {
		p := lineCardMoneySuffix.FindStringSubmatch(value)
		return cardDecimal(p[1]) + " " + p[2]
	})
}
func lineCardText(text, size, color string, bold bool) map[string]any {
	component := map[string]any{"type": "text", "text": text, "size": size, "color": color, "wrap": true}
	if bold {
		component["weight"] = "bold"
	}
	return component
}
func lineCardBody(text string) []any {
	lines := strings.Split(text, "\n")
	body := []any{}
	gap := false
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			gap = true
			continue
		}
		line = formatLineCardMoney(line)
		if gap && len(body) > 0 {
			body = append(body, map[string]any{"type": "separator", "margin": "lg", "color": "#EDE9F3"})
			gap = false
		}
		var component map[string]any
		money := lineCardMoneyPrefix.MatchString(line) || lineCardMoneySuffix.MatchString(line)
		switch {
		case money:
			if lineCardItem.MatchString(line) && strings.Contains(line, " — ") {
				pieces := strings.SplitN(line, " — ", 2)
				item := lineCardText(pieces[0], "md", "#111827", true)
				item["margin"] = "md"
				body = append(body, item, lineCardText(pieces[1], "xl", "#4C1D95", true))
				continue
			}
			pieces := strings.SplitN(line, " · ", 2)
			component = lineCardText(pieces[0], "xl", "#4C1D95", true)
			component["margin"] = "md"
			body = append(body, component)
			if len(pieces) > 1 {
				body = append(body, lineCardText(pieces[1], "xs", "#6B7280", false))
			}
			continue
		case lineCardItem.MatchString(line):
			component = lineCardText(line, "md", "#111827", true)
			component["margin"] = "md"
		case lineCardDate.MatchString(line) || strings.HasPrefix(line, "Asia/") || line == "UTC":
			component = lineCardText(line, "xs", "#6B7280", false)
		default:
			if parts := strings.SplitN(line, ": ", 2); len(parts) == 2 && len([]rune(parts[0])) < 60 && len([]rune(parts[1])) < 90 {
				label := lineCardText(parts[0], "sm", "#6B7280", false)
				label["flex"] = 4
				valueText := parts[1]
				valueSize := "sm"
				if lineCardDecimalLiteral.MatchString(valueText) {
					valueText = cardDecimal(valueText)
					valueSize = "md"
				}
				value := lineCardText(valueText, valueSize, "#111827", true)
				value["flex"] = 5
				value["align"] = "end"
				component = map[string]any{"type": "box", "layout": "horizontal", "spacing": "md", "contents": []any{label, value}}
			} else {
				component = lineCardText(line, "sm", "#374151", false)
			}
		}
		// Merge only consecutive ordinary text with identical styling. Never flatten
		// numbered entries, amounts, dates, label/value rows, or separators.
		if component["type"] == "text" && component["size"] == "sm" && component["weight"] == nil && component["margin"] == nil && len(body) > 0 {
			if previous, ok := body[len(body)-1].(map[string]any); ok && previous["type"] == "text" && previous["size"] == component["size"] && previous["color"] == component["color"] && previous["weight"] == nil && previous["margin"] == nil {
				text := previous["text"].(string) + "\n" + component["text"].(string)
				if len([]rune(text)) <= 900 {
					previous["text"] = text
					continue
				}
			}
		}
		body = append(body, component)
	}
	if len(body) == 0 {
		body = append(body, lineCardText("MyExpense", "sm", "#374151", false))
	}
	return body
}
func lineCardCancel(action map[string]any) bool {
	data, _ := action["data"].(string)
	return strings.HasPrefix(data, "cancel:") || strings.HasPrefix(data, "income-cancel:")
}
func lineCardFooter(buttons []any) []any {
	actions := []map[string]any{}
	for _, button := range buttons {
		if action, ok := button.(map[string]any); ok {
			actions = append(actions, action)
		}
	}
	// Keep editing/navigation prominent and cancellation visibly secondary.
	priority := func(action map[string]any) int {
		if lineCardCancel(action) {
			return 3
		}
		if text, ok := action["text"].(string); ok && (strings.HasPrefix(text, "/details") || text == "/undo") {
			return 0
		}
		if action["type"] == "uri" {
			return 1
		}
		return 2
	}
	if len(actions) > 0 {
		best := 0
		for i := 1; i < len(actions); i++ {
			if priority(actions[i]) < priority(actions[best]) {
				best = i
			}
		}
		if best > 0 {
			primary := actions[best]
			ordered := []map[string]any{primary}
			ordered = append(ordered, actions[:best]...)
			ordered = append(ordered, actions[best+1:]...)
			actions = ordered
		}
	}
	components := []any{}
	for i, action := range actions {
		button := map[string]any{"type": "button", "action": action, "height": "sm", "style": "secondary", "color": "#F1ECFC"}
		if i == 0 && !lineCardCancel(action) {
			button["style"] = "primary"
			button["color"] = lineCardPurple
		}
		if lineCardCancel(action) {
			button["color"] = "#FCE8E8"
		}
		if i < 2 || len(actions) <= 2 {
			components = append(components, button)
			continue
		}
		if (i-2)%2 == 0 {
			components = append(components, map[string]any{"type": "box", "layout": "horizontal", "spacing": "sm", "contents": []any{button}})
		} else {
			row := components[len(components)-1].(map[string]any)
			row["contents"] = append(row["contents"].([]any), button)
		}
	}
	return components
}

// lineCardMessage uses native Flex blocks and preserves the original action payloads.
func lineCardMessage(text string, buttons []any) json.RawMessage {
	original := shortLineText(text, 2200)
	title := "MyExpense"
	bodyText := original
	if parts := strings.SplitN(original, "\n", 2); len(parts) == 2 && strings.TrimSpace(parts[0]) != "" && len([]rune(parts[0])) <= 90 {
		title = strings.TrimSuffix(strings.TrimSpace(parts[0]), ":")
		bodyText = parts[1]
	}
	if lineCardDate.MatchString(title) {
		lang := "en"
		if strings.Contains(original, "รายการ") || strings.Contains(original, "หมวดหมู่:") || strings.Contains(original, "ค่าใช้จ่าย:") || strings.Contains(original, "รายรับทั้งหมด:") {
			lang = "th"
		}
		if strings.Contains(original, "ລາຍການ") || strings.Contains(original, "ໝວດໝູ່:") || strings.Contains(original, "ຄ່າໃຊ້ຈ່າຍ:") || strings.Contains(original, "ລາຍຮັບທັງໝົດ:") {
			lang = "lo"
		}
		title = botText(lang, "Spending summary", "สรุปค่าใช้จ่าย", "ສະຫຼຸບຄ່າໃຊ້ຈ່າຍ")
		if strings.Contains(original, "Expenses:") || strings.Contains(original, "ค่าใช้จ่าย:") || strings.Contains(original, "ຄ່າໃຊ້ຈ່າຍ:") {
			title = botText(lang, "Expense details", "รายละเอียดค่าใช้จ่าย", "ລາຍລະອຽດຄ່າໃຊ້ຈ່າຍ")
		}
		if strings.Contains(original, "Income received:") || strings.Contains(original, "รายรับทั้งหมด:") || strings.Contains(original, "ລາຍຮັບທັງໝົດ:") {
			title = botText(lang, "Income summary", "สรุปรายรับ", "ສະຫຼຸບລາຍຮັບ")
		}
		bodyText = original
	}
	header := map[string]any{"type": "box", "layout": "vertical", "spacing": "sm", "paddingAll": "20px", "backgroundColor": lineCardPurple, "contents": []any{lineCardText("MYEXPENSE", "xs", "#E9D5FF", false), lineCardText(title, "lg", "#FFFFFF", true)}}
	bubble := map[string]any{"type": "bubble", "size": "mega", "header": header, "body": map[string]any{"type": "box", "layout": "vertical", "paddingAll": "20px", "spacing": "sm", "contents": lineCardBody(bodyText)}}
	if footer := lineCardFooter(buttons); len(footer) > 0 {
		bubble["footer"] = map[string]any{"type": "box", "layout": "vertical", "paddingAll": "16px", "spacing": "sm", "backgroundColor": "#FAF8FF", "contents": footer}
		bubble["styles"] = map[string]any{"footer": map[string]any{"separator": true, "separatorColor": "#EDE9F3"}}
	}
	raw, _ := json.Marshal([]any{map[string]any{"type": "flex", "altText": shortLineText(original, 400), "contents": bubble}})
	return raw
}
