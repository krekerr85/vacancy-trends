package hh

import (
	"testing"

	"hhru-parser/internal/domain"
)

func TestHHVacancySearchText_curated(t *testing.T) {
	cases := []struct {
		lang domain.Language
		want string
	}{
		{domain.Language{Code: "python", DisplayName: "Python", SearchQuery: `("python" OR "django")`}, "Python"},
		{domain.Language{Code: "go", DisplayName: "Go", SearchQuery: `("golang" OR "go")`}, "Golang"},
		{domain.Language{Code: "javascript", DisplayName: "JavaScript", SearchQuery: `("javascript" OR "node")`}, "JavaScript"},
		{domain.Language{Code: "csharp", DisplayName: "C#", SearchQuery: `("c#" OR ".net")`}, "C#"},
	}
	for _, tc := range cases {
		if got := hhVacancySearchText(tc.lang); got != tc.want {
			t.Errorf("%s: got %q want %q", tc.lang.Code, got, tc.want)
		}
	}
}

func TestHHSearchText(t *testing.T) {
	cases := []struct {
		query, code, want string
	}{
		{`("python" OR "django" OR "fastapi")`, "python", "python"},
		{`("java" OR "spring")`, "java", "java"},
		{`("golang" OR "go developer" OR "разработчик go")`, "go", "golang"},
		{`("kotlin" OR "android")`, "kotlin", "kotlin"},
		{`rust`, "rust", "rust"},
	}
	for _, tc := range cases {
		if got := hhSearchText(tc.query, tc.code); got != tc.want {
			t.Errorf("hhSearchText(%q,%q)=%q want %q", tc.query, tc.code, got, tc.want)
		}
	}
}
