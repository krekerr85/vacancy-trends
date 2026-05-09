package sources

import "testing"

func TestMatchesSearchQuery(t *testing.T) {
	q := `("golang" OR "go developer" OR "разработчик go")`
	if !MatchesSearchQuery("We need a Golang engineer", q) {
		t.Fatal("expected golang match")
	}
	if !MatchesSearchQuery("Senior go developer", q) {
		t.Fatal("expected go developer match")
	}
	if MatchesSearchQuery("Java only team", q) {
		t.Fatal("unexpected java match")
	}
}
