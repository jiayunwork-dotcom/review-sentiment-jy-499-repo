// Package lexicon loads the rule-based sentiment resources: sentiment words
// with scores, negation words, and intensifier words with multipliers.
package lexicon

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Lexicon holds all rule resources used during analysis.
type Lexicon struct {
	// Scores maps a sentiment word to its base score (positive or negative).
	Scores map[string]float64
	// Negations lists words that flip the polarity of a nearby sentiment word.
	Negations []string
	// Intensifiers maps a modifier word to its score multiplier.
	Intensifiers map[string]float64
}

// Load reads a lexicon file. The file has three sections introduced by the
// headers "#sentiment", "#negation" and "#intensifier". Sentiment and
// intensifier rows are "word,value" pairs; negation rows are single words.
// A UTF-8 BOM at the start of the file is ignored.
func Load(path string) (*Lexicon, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	text := strings.TrimPrefix(string(b), "\ufeff")
	lx := &Lexicon{
		Scores:       map[string]float64{},
		Intensifiers: map[string]float64{},
	}
	section := ""
	entries := 0
	for i, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "#") {
			switch line {
			case "#sentiment", "#negation", "#intensifier":
				section = line
			default:
				return nil, fmt.Errorf("line %d: unknown section %q", i+1, line)
			}
			continue
		}
		entries++
		switch section {
		case "#sentiment":
			word, val, err := parsePair(line, i+1)
			if err != nil {
				return nil, err
			}
			lx.Scores[word] = val
		case "#negation":
			lx.Negations = append(lx.Negations, line)
		case "#intensifier":
			word, mul, err := parsePair(line, i+1)
			if err != nil {
				return nil, err
			}
			lx.Intensifiers[word] = mul
		default:
			return nil, fmt.Errorf("line %d: entry %q appears before any section header", i+1, line)
		}
	}
	if entries == 0 {
		return nil, fmt.Errorf("lexicon file %s has no entries", path)
	}
	if len(lx.Scores) == 0 {
		return nil, fmt.Errorf("lexicon file %s has no #sentiment entries", path)
	}
	return lx, nil
}

func parsePair(line string, lineNo int) (string, float64, error) {
	idx := strings.Index(line, ",")
	if idx <= 0 || idx == len(line)-1 {
		return "", 0, fmt.Errorf("line %d: expected \"word,value\", got %q", lineNo, line)
	}
	word := strings.TrimSpace(line[:idx])
	val, err := strconv.ParseFloat(strings.TrimSpace(line[idx+1:]), 64)
	if err != nil {
		return "", 0, fmt.Errorf("line %d: value of %q is not a number", lineNo, word)
	}
	return word, val, nil
}

// Lookup returns the base score of a word and whether it is a known
// sentiment word.
func Lookup(l *Lexicon, word string) (float64, bool) {
	val, ok := l.Scores[word]
	return val, ok
}
