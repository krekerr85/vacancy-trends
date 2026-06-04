package postgres

import "testing"

func TestParseSearchWords(t *testing.T) {
	words := ParseSearchWords(`Senior Go удалёнка "team lead"`)
	if len(words) < 2 {
		t.Fatalf("words=%v", words)
	}
	foundGo := false
	for _, w := range words {
		if w == "go" {
			foundGo = true
		}
	}
	if !foundGo {
		t.Fatalf("expected go in %v", words)
	}
}

func TestParseSearchWords_empty(t *testing.T) {
	if ParseSearchWords("  ") != nil {
		t.Fatal("expected nil")
	}
}
