package service

import (
	"strings"
	"unicode"

	"github.com/tahminator/fin/internal/domain"
)

const (
	maxCategoryKeyWords   = 3
	minSingleWordKeyChars = 4
)

type categoryGuesser struct {
	counts map[string]map[string]int
}

func newCategoryGuesser(known []domain.NameCategory) categoryGuesser {
	guesser := categoryGuesser{counts: map[string]map[string]int{}}

	for _, item := range known {
		for _, key := range categoryKeys(item.Name, item.Outflow) {
			if guesser.counts[key] == nil {
				guesser.counts[key] = map[string]int{}
			}

			guesser.counts[key][item.Category]++
		}
	}

	return guesser
}

func (g categoryGuesser) guess(name, amount string) *string {
	for _, key := range categoryKeys(name, strings.HasPrefix(amount, "-")) {
		counts, ok := g.counts[key]
		if !ok {
			continue
		}

		best := ""

		for category, count := range counts {
			if count > counts[best] || (count == counts[best] && category < best) {
				best = category
			}
		}

		return &best
	}

	return nil
}

func categoryKeys(name string, outflow bool) []string {
	words := keyWords(name)
	direction := "in"

	if outflow {
		direction = "out"
	}

	keys := make([]string, 0, maxCategoryKeyWords)

	for size := min(len(words), maxCategoryKeyWords); size > 0; size-- {
		if size == 1 && len(words[0]) < minSingleWordKeyChars {
			continue
		}

		keys = append(keys, direction+":"+strings.Join(words[:size], " "))
	}

	return keys
}

func keyWords(name string) []string {
	fields := strings.FieldsFunc(strings.ToUpper(name), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})

	words := make([]string, 0, len(fields))

	for _, field := range fields {
		if len(field) < 2 || strings.ContainsFunc(field, unicode.IsDigit) {
			continue
		}

		words = append(words, field)
	}

	return words
}
