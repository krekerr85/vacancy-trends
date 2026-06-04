package sources

import (
	"context"
	"crypto/sha1"
	"encoding/binary"
	"fmt"
	"strings"
	"time"

	"hhru-parser/internal/domain"
)

type SearchQuery struct {
	Language domain.Language
	Area     string
	From     time.Time
	To       time.Time
	Page     int
	PerPage  int
}

type Vacancy struct {
	Source      string
	ExternalID  string
	Title       string
	Company     string
	URL         string
	Location    string
	Description string
	Conditions  string
	Experience  string
	Employment  string
	Schedule    string
	Skills      []string
	SalaryFrom  *float64
	SalaryTo    *float64
	Currency    string
	PublishedAt *time.Time
	Raw         []byte
}

type SearchResult struct {
	Vacancies []Vacancy
	NextPage  int
	HasMore   bool
}

type Source interface {
	Name() string
	Search(ctx context.Context, q SearchQuery) (*SearchResult, error)
}

func StableID(source, externalID string) int64 {
	sum := sha1.Sum([]byte(source + ":" + externalID))
	v := binary.BigEndian.Uint64(sum[:8])
	return int64(v & 0x7fffffffffffffff)
}

// MatchesSearchQuery checks whether haystack contains any OR-separated phrase from the language search_query.
func MatchesSearchQuery(haystack, query string) bool {
	if haystack == "" || query == "" {
		return false
	}
	q := strings.ToLower(query)
	q = strings.ReplaceAll(q, "(", " ")
	q = strings.ReplaceAll(q, ")", " ")
	h := strings.ToLower(haystack)
	for _, part := range strings.Split(q, " or ") {
		p := strings.Trim(strings.TrimSpace(part), `"`)
		if len(p) >= 2 && strings.Contains(h, p) {
			return true
		}
	}
	return false
}

func Keywords(searchQuery string) string {
	s := searchQuery
	replacer := strings.NewReplacer("(", " ", ")", " ", "\"", " ", " OR ", " ", " or ", " ")
	s = replacer.Replace(s)
	parts := strings.Fields(s)
	seen := map[string]bool{}
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" || seen[strings.ToLower(p)] {
			continue
		}
		seen[strings.ToLower(p)] = true
		out = append(out, p)
		if len(out) >= 4 {
			break
		}
	}
	if len(out) == 0 {
		return searchQuery
	}
	return strings.Join(out, " ")
}

func RawOrObject(raw []byte) []byte {
	if len(raw) == 0 {
		return []byte("{}")
	}
	return raw
}

func ErrMissingKey(source, env string) error {
	return fmt.Errorf("%s api key is not configured (%s)", source, env)
}
