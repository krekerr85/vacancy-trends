package sources

import (
	"regexp"
	"strings"
)

var htmlTagRE = regexp.MustCompile(`<[^>]+>`)

// StripHTML removes tags and collapses whitespace for storing plain-text snippets.
func StripHTML(s string) string {
	s = htmlTagRE.ReplaceAllString(s, " ")
	s = strings.ReplaceAll(s, "\n", " ")
	return strings.Join(strings.Fields(s), " ")
}
