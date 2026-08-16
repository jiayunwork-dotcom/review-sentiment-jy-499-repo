package aspect

import (
	"os"
	"path/filepath"
	"testing"

	"review-sentiment/internal/lexicon"
)

// TestLoadAspectsErrors expects malformed lines (no colon) to return an error.
func TestLoadAspectsErrors(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "asp.txt")
	content := "电池 battery 续航\n屏幕: screen\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := LoadAspects(path)
	if err == nil {
		t.Fatal("expected error for malformed aspect line (no colon), got nil")
	}
}

// TestLoadAspectsOK expects well-formed lines to parse correctly with BOM tolerance.
func TestLoadAspectsOK(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "asp.txt")
	content := "\ufeff电池: battery 续航\n屏幕: screen 显示\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	asp, err := LoadAspects(path)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(asp) != 2 {
		t.Fatalf("expected 2 aspects, got %d", len(asp))
	}
	if len(asp["电池"]) != 2 {
		t.Errorf("expected 2 synonyms for 电池, got %d", len(asp["电池"]))
	}
}

// TestAnalyzePositive expects positive sentiment word with intensifier to produce positive overall.
func TestAnalyzePositive(t *testing.T) {
	lx := &lexicon.Lexicon{
		Scores:       map[string]float64{"好": 2},
		Intensifiers: map[string]float64{"很": 1.5},
		Negations:    []string{"不"},
	}
	asp := Aspects{"屏幕": {"screen"}}
	rr := Analyze("屏幕很好。", lx, asp)
	if rr.Overall <= 0 {
		t.Errorf("expected positive overall, got %v", rr.Overall)
	}
	found := false
	for _, h := range rr.Hits {
		if h.Aspect == "屏幕" {
			found = true
			if h.Score <= 0 {
				t.Errorf("expected positive hit score, got %v", h.Score)
			}
		}
	}
	if !found {
		t.Error("expected 屏幕 aspect hit")
	}
}

// TestAnalyzeNegative expects negation word to flip sentiment.
func TestAnalyzeNegative(t *testing.T) {
	lx := &lexicon.Lexicon{
		Scores:       map[string]float64{"耐用": 1},
		Intensifiers: map[string]float64{},
		Negations:    []string{"不"},
	}
	asp := Aspects{"电池": {"battery"}}
	rr := Analyze("电池不耐用。", lx, asp)
	if rr.Overall >= 0 {
		t.Errorf("expected negative overall after negation, got %v", rr.Overall)
	}
	if Polarity(rr.Overall) != "negative" {
		t.Errorf("expected negative polarity, got %s", Polarity(rr.Overall))
	}
}

// TestAnalyzeIntensifier expects intensifier to multiply sentiment score.
func TestAnalyzeIntensifier(t *testing.T) {
	lx := &lexicon.Lexicon{
		Scores:       map[string]float64{"好": 2},
		Intensifiers: map[string]float64{"很": 1.5},
		Negations:    []string{},
	}
	asp := Aspects{"屏幕": {}}
	rr := Analyze("屏幕很好。", lx, asp)
	if rr.Overall < 2.5 {
		t.Errorf("expected intensified score >= 2.5, got %v", rr.Overall)
	}
}

// TestAnalyzeNoAspects expects nil/empty Hits when no aspects are mentioned.
func TestAnalyzeNoAspects(t *testing.T) {
	lx := &lexicon.Lexicon{
		Scores:       map[string]float64{"好": 2},
		Intensifiers: map[string]float64{},
		Negations:    []string{},
	}
	asp := Aspects{"电池": {"battery"}}
	rr := Analyze("天气真好。", lx, asp)
	if len(rr.Hits) != 0 {
		t.Errorf("expected 0 hits, got %d", len(rr.Hits))
	}
}

// TestPolarity expects correct polarity labels for thresholds.
func TestPolarity(t *testing.T) {
	tests := []struct {
		v    float64
		want string
	}{
		{1.0, "positive"},
		{0.6, "positive"},
		{0.5, "neutral"},
		{0.0, "neutral"},
		{-0.5, "neutral"},
		{-0.6, "negative"},
		{-1.0, "negative"},
	}
	for _, tt := range tests {
		if got := Polarity(tt.v); got != tt.want {
			t.Errorf("Polarity(%v) = %q, want %q", tt.v, got, tt.want)
		}
	}
}
