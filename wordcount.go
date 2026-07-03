package main

import (
	"bufio"
	"io"
	"strings"
	"unicode"
)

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
