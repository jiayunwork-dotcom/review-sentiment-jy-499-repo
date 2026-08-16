package lexicon

import (
	"os"
	"path/filepath"
	"testing"
)

// TestLoadLexicon expects three sections to parse correctly, including BOM tolerance.
func TestLoadLexicon(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "lex.csv")
	// Write with BOM prefix
	content := "\ufeff#sentiment\n好,2\n差,-2\n#negation\n不\n没\n#intensifier\n很,1.5\nvery,1.5\n"
	os.WriteFile(path, []byte(content), 0644)

	lx, err := Load(path)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if got := lx.Scores["好"]; got != 2 {
		t.Errorf("expected 好 score 2, got %v", got)
	}
	if got := lx.Scores["差"]; got != -2 {
		t.Errorf("expected 差 score -2, got %v", got)
	}
	if len(lx.Negations) != 2 {
		t.Errorf("expected 2 negations, got %d", len(lx.Negations))
	}
	if got := lx.Intensifiers["很"]; got != 1.5 {
		t.Errorf("expected 很 multiplier 1.5, got %v", got)
	}
}

// TestLoadLexiconErrors expects unknown section headers to return an error.
func TestLoadLexiconErrorsUnknownSection(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "lex.csv")
	content := "#sentiment\n好,2\n#unknownsection\nfoo,1\n"
	os.WriteFile(path, []byte(content), 0644)

	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error for unknown section, got nil")
	}
}

// TestLoadLexiconErrorsBadScore expects non-numeric scores to return an error.
func TestLoadLexiconErrorsBadScore(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "lex.csv")
	content := "#sentiment\n好,abc\n"
	os.WriteFile(path, []byte(content), 0644)

	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error for non-numeric score, got nil")
	}
}

// TestLookup expects to find existing words and not find missing ones.
func TestLookup(t *testing.T) {
	lx := &Lexicon{
		Scores:       map[string]float64{"好": 2, "差": -2},
		Intensifiers: map[string]float64{},
	}
	v, ok := Lookup(lx, "好")
	if !ok || v != 2 {
		t.Errorf("expected 好=2 found, got %v,%v", v, ok)
	}
	_, ok = Lookup(lx, "missing")
	if ok {
		t.Error("expected missing word not found")
	}
}

// TestLoadLexiconBadIntensifier expects non-numeric multiplier to error.
func TestLoadLexiconBadIntensifier(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "lex.csv")
	content := "#intensifier\n很,xyz\n"
	os.WriteFile(path, []byte(content), 0644)

	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error for bad intensifier multiplier, got nil")
	}
}

// TestLoadLexiconDataBeforeSection expects data before any section header to error.
func TestLoadLexiconDataBeforeSection(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "lex.csv")
	content := "好,2\n#sentiment\n差,-2\n"
	os.WriteFile(path, []byte(content), 0644)

	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error for data before section, got nil")
	}
}
