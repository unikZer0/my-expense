package models

import (
	"crypto/md5"
	"encoding/hex"
	"strings"
)

// ExpenseSearchTerms defines literal, case-insensitive substring searches.
// @gaming expands to explicit gaming/top-up terms, not a whole expense category.
var sevenRiceTerms = []string{"ข้าวเซเว่น", "ข้าวเซเวน", "ข้าวเซเว็น", "ข้าวเซเวน์", "ข้าเซเว่น", "ข้าว เซเว่น", "ข้าว7-11", "ข้าว 7-11", "ข้าว711", "7-eleven rice", "7 eleven rice"}

var tissueTerms = []string{"ทิชชู่", "ทิชชู", "ทิชู่", "ทิศซู่", "ทิดชู่", "ทิชชุ่", "ทิชชุ", "tissue", "ເຈ້ຍທິດຊູ"}

// NormalizeExpenseSearch resolves known spelling variants without rewriting records.
func NormalizeExpenseSearch(search string) string {
	search = strings.ToLower(strings.TrimSpace(search))
	if strings.HasPrefix(search, "@") && !IsInternalExpenseSearch(search) {
		search = strings.TrimSpace(strings.TrimLeft(search, "@"))
	}
	for _, term := range sevenRiceTerms {
		if search == term {
			return "@seven-rice"
		}
	}
	for _, term := range tissueTerms {
		if search == term {
			return "@tissue"
		}
	}
	return search
}
func ExpenseSearchTerms(search string) []string {
	search = NormalizeExpenseSearch(search)
	if strings.HasPrefix(search, "@labels:") {
		terms := []string{}
		parts := strings.Split(strings.TrimPrefix(search, "@labels:"), ",")
		if len(parts) > 3 {
			return []string{search}
		}
		for _, part := range parts {
			raw, err := hex.DecodeString(part)
			if err != nil || len(raw) != 16 {
				return []string{search}
			}
			terms = append(terms, "@label:"+part)
		}
		return terms
	}
	if search == "@tissue" {
		return append([]string{}, tissueTerms...)
	}
	if search == "@seven-rice" {
		return append([]string{}, sevenRiceTerms...)
	}
	search = strings.ToLower(strings.TrimSpace(search))
	if search == "" {
		return []string{}
	}
	if search == "@gaming" {
		return []string{"เติมเกม", "เติมเกมส์", "สกินเกม", "สกินวาโล", "วาโล", "valorant", "game top", "gaming", "game credit", "roblox", "garena", "steam", "gacha", "ຕື່ມເກມ"}
	}
	return []string{search}
}

// LabelSearch refers to exact saved descriptions; hashes are selectors, not authorization.
func LabelSearch(names []string) string {
	hashes := []string{}
	seen := map[string]bool{}
	for _, name := range names {
		sum := md5.Sum([]byte(strings.ToLower(name)))
		hash := hex.EncodeToString(sum[:])
		if !seen[hash] {
			hashes = append(hashes, hash)
			seen[hash] = true
		}
		if len(hashes) == 3 {
			break
		}
	}
	return "@labels:" + strings.Join(hashes, ",")
}

// Only recognized, well-formed selectors may bypass semantic resolution.
func IsInternalExpenseSearch(search string) bool {
	switch search {
	case "@gaming", "@tissue", "@seven-rice":
		return true
	}
	if !strings.HasPrefix(search, "@labels:") {
		return false
	}
	parts := strings.Split(strings.TrimPrefix(search, "@labels:"), ",")
	if len(parts) < 1 || len(parts) > 3 {
		return false
	}
	for _, part := range parts {
		raw, err := hex.DecodeString(part)
		if err != nil || len(raw) != 16 {
			return false
		}
	}
	return true
}
