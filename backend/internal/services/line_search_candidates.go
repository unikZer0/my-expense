package services

import (
	"context"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

type expenseSearchVocabulary interface {
	SearchVocabulary(context.Context, string) ([]string, error)
}

func (s *LineService) savedSearchNames(ctx context.Context, owner string) ([]string, error) {
	if s.Expenses == nil {
		return nil, nil
	}
	repo, ok := s.Expenses.Repo.(expenseSearchVocabulary)
	if !ok {
		return nil, nil
	}
	return repo.SearchVocabulary(ctx, owner)
}
func searchRunes(text string) []rune {
	return []rune(strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || unicode.IsPunct(r) {
			return -1
		}
		return unicode.ToLower(r)
	}, text))
}
func searchDistance(a, b []rune) int {
	previous := make([]int, len(b)+1)
	for j := range previous {
		previous[j] = j
	}
	for i, x := range a {
		current := make([]int, len(b)+1)
		current[0] = i + 1
		for j, y := range b {
			cost := 0
			if x != y {
				cost = 1
			}
			current[j+1] = min(current[j]+1, previous[j+1]+1, previous[j]+cost)
		}
		previous = current
	}
	return previous[len(b)]
}

// Approximate labels are suggestions only; they never silently change totals.
func lineSearchSuggestions(query string, names []string) []string {
	if strings.HasPrefix(query, "@") || utf8.RuneCountInString(query) > 80 {
		return nil
	}
	a := searchRunes(query)
	if len(a) < 4 {
		return nil
	}
	type candidate struct {
		name     string
		distance int
	}
	matches := []candidate{}
	seen := map[string]bool{}
	for _, name := range names {
		if seen[name] {
			continue
		}
		seen[name] = true
		b := searchRunes(name)
		if len(b) > 80 {
			continue
		}
		distance := searchDistance(a, b)
		limit := 1
		if len(a) >= 7 {
			limit = 2
		}
		if distance > 0 && distance <= limit {
			matches = append(matches, candidate{name, distance})
		}
	}
	sort.Slice(matches, func(i, j int) bool {
		if matches[i].distance == matches[j].distance {
			return matches[i].name < matches[j].name
		}
		return matches[i].distance < matches[j].distance
	})
	result := []string{}
	for _, match := range matches {
		if len(result) == 3 {
			break
		}
		result = append(result, match.name)
	}
	return result
}
