package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var errHelp = errors.New("help requested")

type options struct {
	path string
	top  int
}

func parseArgs(args []string) (options, error) {
	opts := options{top: 10}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-h" || arg == "--help":
			return opts, errHelp
		case arg == "--top":
			i++
			if i >= len(args) {
				return opts, errors.New("missing value for --top")
			}
			n, err := positiveInt(args[i])
			if err != nil {
				return opts, err
			}
			opts.top = n
		case strings.HasPrefix(arg, "--top="):
			n, err := positiveInt(strings.TrimPrefix(arg, "--top="))
			if err != nil {
				return opts, err
			}
			opts.top = n
		case strings.HasPrefix(arg, "-"):
			return opts, fmt.Errorf("unknown flag %q", arg)
		default:
			if opts.path != "" {
				return opts, errors.New("only one file path is supported")
			}
			opts.path = arg
		}
	}
	if opts.path == "" {
		return opts, errors.New("missing file path")
	}
	return opts, nil
}

func positiveInt(raw string) (int, error) {
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		return 0, errors.New("--top must be a positive integer")
	}
	return n, nil
}

func printUsage() {
	fmt.Println("usage: wcgo FILE [--top N]")
	fmt.Println("Count unique words and print the most frequent ones.")
}

func main() {
	opts, err := parseArgs(os.Args[1:])
	if errors.Is(err, errHelp) {
		printUsage()
		return
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "wcgo:", err)
		printUsage()
		os.Exit(2)
	}
	file, err := os.Open(opts.path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "wcgo:", err)
		os.Exit(1)
	}
	defer file.Close()
	counts, err := scanWords(file)
	if err != nil {
		fmt.Fprintln(os.Stderr, "wcgo:", err)
		os.Exit(1)
	}
	if len(counts) == 0 {
		fmt.Println("no words found")
		return
	}
	for _, item := range TopWords(counts, opts.top) {
		fmt.Printf("%-20s %d\n", item.Word, item.Count)
	}
}
