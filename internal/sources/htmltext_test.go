package sources

import (
	"strings"
	"testing"
)

func TestHTMLToPlainStructured_listsAndHeaders(t *testing.T) {
	in := `<p>Привет!</p><p>Нам нужен человек, который:</p><ul><li><p><strong>Умеет ML</strong></p></li><li><p><strong>Пишет код</strong></p></li></ul><p><strong>Требования:</strong></p><p>Python 3+ лет</p><p><strong>Будет плюсом:</strong></p><p>ClickHouse</p>`
	got := HTMLToPlainStructured(in)
	for _, want := range []string{"Привет!", "Нам нужен человек", "- Умеет ML", "- Пишет код", "Требования:", "Python 3+ лет", "Будет плюсом:", "ClickHouse"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in:\n%s", want, got)
		}
	}
	if !strings.Contains(got, "\n\n") {
		t.Fatalf("expected paragraph breaks: %q", got)
	}
}

func TestSplitHHDescription(t *testing.T) {
	plain := "Вступление.\n\nТребования:\n\nPython\n\nБудет плюсом:\n\nClickHouse"
	desc, cond := SplitHHDescription(plain)
	if strings.Contains(desc, "ClickHouse") {
		t.Fatalf("desc should not contain conditions: %q", desc)
	}
	if !strings.Contains(cond, "Будет плюсом") || !strings.Contains(cond, "ClickHouse") {
		t.Fatalf("cond=%q", cond)
	}
}
