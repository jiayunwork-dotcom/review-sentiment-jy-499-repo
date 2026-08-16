package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"

	"review-sentiment/internal/aspect"
	"review-sentiment/internal/lexicon"
	"review-sentiment/internal/report"
)

type reviewEntry struct {
	id   string
	text string
}

func loadReviews(path string) ([]reviewEntry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var entries []reviewEntry
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) < 2 {
			return nil, fmt.Errorf("invalid TSV line: %q", line)
		}
		entries = append(entries, reviewEntry{id: strings.TrimSpace(parts[0]), text: strings.TrimSpace(parts[1])})
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return entries, nil
}

func main() {
	reviewsPath := flag.String("reviews", "", "path to reviews TSV file")
	lexiconPath := flag.String("lexicon", "", "path to lexicon file")
	aspectsPath := flag.String("aspects", "", "path to aspects file")
	flag.Parse()

	if *reviewsPath == "" || *lexiconPath == "" || *aspectsPath == "" {
		fmt.Fprintln(os.Stderr, "usage: review-sentiment -reviews <tsv> -lexicon <csv> -aspects <txt>")
		os.Exit(2)
	}

	lx, err := lexicon.Load(*lexiconPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error loading lexicon:", err)
		os.Exit(1)
	}

	asp, err := aspect.LoadAspects(*aspectsPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error loading aspects:", err)
		os.Exit(1)
	}

	entries, err := loadReviews(*reviewsPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error loading reviews:", err)
		os.Exit(1)
	}

	var results []aspect.ReviewResult
	for _, e := range entries {
		rr := aspect.Analyze(e.text, lx, asp)
		results = append(results, rr)
	}

	output := report.Render(results)
	fmt.Print(output)
}
