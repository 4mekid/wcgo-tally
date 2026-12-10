package main

import (
	"strings"
	"testing"
)

func TestScanWordsCountsCaseAndPunctuation(t *testing.T) {
	counts, err := scanWords(strings.NewReader("Go go GO! don't stop, stop."))
	if err != nil {
		t.Fatalf("scanWords returned error: %v", err)
	}
	want := map[string]int{"go": 3, "don't": 1, "stop": 2}
	for word, count := range want {
		if counts[word] != count {
			t.Errorf("counts[%q] = %d, want %d", word, counts[word], count)
		}
	}
	if len(counts) != len(want) {
		t.Errorf("got %d unique words, want %d", len(counts), len(want))
	}
}

func TestTopWordsSortsByCountThenWord(t *testing.T) {
	counts := map[string]int{"b": 2, "a": 2, "c": 3}
	got := TopWords(counts, 2)
	if len(got) != 2 {
		t.Fatalf("got %d rows, want 2", len(got))
	}
	if got[0] != (WordCount{Word: "c", Count: 3}) {
		t.Errorf("first row = %+v, want c 3", got[0])
	}
	if got[1] != (WordCount{Word: "a", Count: 2}) {
		t.Errorf("second row = %+v, want a 2", got[1])
	}
}

func TestParseArgsFileBeforeFlag(t *testing.T) {
	opts, err := parseArgs([]string{"file.txt", "--top", "3"})
	if err != nil {
		t.Fatalf("parseArgs returned error: %v", err)
	}
	if opts.path != "file.txt" || opts.top != 3 {
		t.Errorf("opts = %+v, want file.txt top 3", opts)
	}
}

func TestParseArgsRejectsZeroTop(t *testing.T) {
	_, err := parseArgs([]string{"file.txt", "--top", "0"})
	if err == nil {
		t.Fatal("parseArgs accepted --top 0")
	}
}

func TestParseArgsRejectsUnknownFlag(t *testing.T) {
	_, err := parseArgs([]string{"file.txt", "--fast"})
	if err == nil {
		t.Fatal("parseArgs accepted an unknown flag")
	}
}

func TestTopWordsLimitZero(t *testing.T) {
	got := TopWords(map[string]int{"a": 1}, 0)
	if len(got) != 0 {
		t.Errorf("got %d rows, want 0", len(got))
	}
}
