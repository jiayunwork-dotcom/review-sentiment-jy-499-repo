// Package aspect performs rule-based aspect-level sentiment analysis.
package aspect

import (
	"bufio"
	"os"
	"sort"
	"strconv"
	"strings"

	"review-sentiment/internal/lexicon"
)

// Aspects maps an aspect name to its synonym list.
type Aspects map[string][]string

// AspectHit records one aspect mention found in a sentence.
type AspectHit struct {
	Aspect   string
	Score    float64
	Sentence string
}

// ReviewResult holds the analysis result for one review.
type ReviewResult struct {
	Overall float64
	Hits    []AspectHit
}

// AspectParseError describes an aspect file parse failure.
type AspectParseError struct {
	Line int
	Msg  string
}

func (e *AspectParseError) Error() string {
	return "aspect parse error at line " + strconv.Itoa(e.Line) + ": " + e.Msg
}

// LoadAspects reads an aspect file. Each line: "aspect: synonym1 synonym2".
// Malformed lines return an error.
func LoadAspects(path string) (Aspects, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	asp := make(Aspects)
	scanner := bufio.NewScanner(f)
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		if lineNum == 1 {
			line = strings.TrimPrefix(line, "\ufeff")
		}
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		idx := strings.Index(line, ":")
		if idx <= 0 {
			return nil, &AspectParseError{Line: lineNum, Msg: "missing colon separator"}
		}
		name := strings.TrimSpace(line[:idx])
		rest := strings.TrimSpace(line[idx+1:])
		if name == "" {
			return nil, &AspectParseError{Line: lineNum, Msg: "empty aspect name"}
		}
		var syns []string
		if rest != "" {
			syns = strings.Fields(rest)
		}
		asp[name] = syns
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return asp, nil
}

// splitSentences splits text by Chinese and English sentence-ending punctuation.
func splitSentences(text string) []string {
	var result []string
	var buf strings.Builder
	for _, r := range text {
		buf.WriteRune(r)
		if r == '。' || r == '！' || r == '？' || r == '.' || r == '!' || r == '?' {
			s := strings.TrimSpace(buf.String())
			if s != "" {
				result = append(result, s)
			}
			buf.Reset()
		}
	}
	s := strings.TrimSpace(buf.String())
	if s != "" {
		result = append(result, s)
	}
	return result
}

// runesOf converts a string to a slice of runes.
func runesOf(s string) []rune {
	return []rune(s)
}

// indexRunes finds the first occurrence of needle in hay starting from position from.
// Returns the rune index, or -1 if not found.
func indexRunes(hay, needle []rune, from int) int {
	if len(needle) == 0 {
		return -1
	}
	for i := from; i+len(needle) <= len(hay); i++ {
		match := true
		for j := range needle {
			if hay[i+j] != needle[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}

// negationWindow is how many runes before a sentiment word are inspected
// for negations. Uses 3 to match Chinese "前3词" semantics.
const negationWindow = 3

// intensifierWindow is how many runes before a sentiment word are inspected
// for intensifiers. Uses 10 to accommodate multi-char English words like "slightly".
const intensifierWindow = 10

// containsNegationBefore checks if any negation word appears within 3 runes before pos.
func containsNegationBefore(runes []rune, negations []string, pos int) bool {
	start := pos - negationWindow
	if start < 0 {
		start = 0
	}
	window := string(runes[start:pos])
	for _, neg := range negations {
		if neg != "" && strings.Contains(window, neg) {
			return true
		}
	}
	return false
}

// findIntensifierBefore finds the best intensifier within the window before pos.
// Returns the multiplier and whether one was found.
func findIntensifierBefore(runes []rune, intensifiers map[string]float64, pos int) (float64, bool) {
	start := pos - intensifierWindow
	if start < 0 {
		start = 0
	}
	window := string(runes[start:pos])
	// Sort intensifier keys by rune length descending for longest-match preference
	keys := make([]string, 0, len(intensifiers))
	for k := range intensifiers {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		return len([]rune(keys[i])) > len([]rune(keys[j]))
	})
	for _, k := range keys {
		if k != "" && strings.Contains(window, k) {
			return intensifiers[k], true
		}
	}
	return 1.0, false
}

// findAspectsInSentence returns aspect names found in the sentence (by name or synonym).
func findAspectsInSentence(sentence string, asp Aspects) []string {
	names := make([]string, 0, len(asp))
	for n := range asp {
		names = append(names, n)
	}
	sort.Strings(names)
	var found []string
	for _, name := range names {
		if strings.Contains(sentence, name) {
			found = append(found, name)
			continue
		}
		for _, syn := range asp[name] {
			if syn != "" && strings.Contains(sentence, syn) {
				found = append(found, name)
				break
			}
		}
	}
	return found
}

// Analyze performs rule-based aspect-level sentiment analysis on a review text.
// Splits by sentence-ending punctuation; within each sentence, looks up sentiment words,
// applies intensifier multipliers and negation flipping (negation within 3 runes before the word).
// Aspects found in the same sentence are recorded with the computed score.
func Analyze(text string, lx *lexicon.Lexicon, asp Aspects) ReviewResult {
	rr := ReviewResult{}
	sentences := splitSentences(text)

	for _, sent := range sentences {
		runes := runesOf(sent)
		var sentenceScores []float64

		// Sort sentiment words by rune length descending for longest-match first
		words := make([]string, 0, len(lx.Scores))
		for w := range lx.Scores {
			words = append(words, w)
		}
		sort.Slice(words, func(i, j int) bool {
			return len([]rune(words[i])) > len([]rune(words[j]))
		})

		// Track consumed positions to avoid double-counting overlapping shorter words
		consumed := make([]bool, len(runes))

		for _, w := range words {
			wr := runesOf(w)
			for start := 0; ; {
				idx := indexRunes(runes, wr, start)
				if idx < 0 {
					break
				}
				// Check if any position is already consumed
				overlap := false
				for k := idx; k < idx+len(wr); k++ {
					if k < len(consumed) && consumed[k] {
						overlap = true
						break
					}
				}
				if !overlap {
					for k := idx; k < idx+len(wr); k++ {
						consumed[k] = true
					}
					score := lx.Scores[w]
					if mult, ok := findIntensifierBefore(runes, lx.Intensifiers, idx); ok {
						score *= mult
					}
					if containsNegationBefore(runes, lx.Negations, idx) {
						score *= -1
					}
					sentenceScores = append(sentenceScores, score)
				}
				start = idx + len(wr)
			}
		}

		var sentScore float64
		if len(sentenceScores) > 0 {
			total := 0.0
			for _, s := range sentenceScores {
				total += s
			}
			sentScore = total / float64(len(sentenceScores))
		}

		// Find aspects in this sentence and record hits
		foundAspects := findAspectsInSentence(sent, asp)
		for _, aspName := range foundAspects {
			rr.Hits = append(rr.Hits, AspectHit{
				Aspect:   aspName,
				Score:    sentScore,
				Sentence: sent,
			})
		}

		rr.Overall += sentScore
	}

	if len(sentences) > 0 {
		rr.Overall /= float64(len(sentences))
	}

	return rr
}

// Polarity returns a string label for a sentiment value.
// >0.5 positive, <-0.5 negative, else neutral.
func Polarity(v float64) string {
	if v >= 0.5 {
		return "positive"
	}
	if v < -0.5 {
		return "negative"
	}
	return "neutral"
}
