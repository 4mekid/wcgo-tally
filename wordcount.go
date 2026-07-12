package main

import (
	"bufio"
	"io"
	"sort"
	"strings"
	"unicode"
)

type WordCount struct {
	Word  string
	Count int
}

func scanWords(r io.Reader) (map[string]int, error) {
	counts := make(map[string]int)
	scanner := bufio.NewScanner(r)
	scanner.Split(bufio.ScanWords)
	for scanner.Scan() {
		word := normalizeWord(scanner.Text())
		if word == "" {
			continue
		}
		counts[word]++
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return counts, nil
}

func normalizeWord(raw string) string {
	raw = strings.ToLower(raw)
	return strings.TrimFunc(raw, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

func TopWords(counts map[string]int, limit int) []WordCount {
	if limit < 0 {
		limit = 0
	}
	items := make([]WordCount, 0, len(counts))
	for word, count := range counts {
		items = append(items, WordCount{Word: word, Count: count})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Count == items[j].Count {
			return items[i].Word < items[j].Word
		}
		return items[i].Count > items[j].Count
	})
	if limit < len(items) {
		return items[:limit]
	}
	return items
}
