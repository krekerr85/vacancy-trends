package postgres

import (
	"fmt"
	"regexp"
	"strings"
)

const searchMaxWords = 8

var searchTokenRe = regexp.MustCompile(`[\p{L}\p{N}#+]+`)

// ParseSearchWords splits a user query into lowercase tokens (min length 2, or known short tech tokens).
func ParseSearchWords(q string) []string {
	q = strings.TrimSpace(q)
	if q == "" {
		return nil
	}
	seen := make(map[string]bool)
	var out []string
	for _, tok := range searchTokenRe.FindAllString(strings.ToLower(q), -1) {
		tok = strings.TrimSpace(tok)
		if tok == "" {
			continue
		}
		if len(tok) < 2 && !shortSearchToken(tok) {
			continue
		}
		if len(tok) > 64 {
			tok = tok[:64]
		}
		if seen[tok] {
			continue
		}
		seen[tok] = true
		out = append(out, tok)
		if len(out) >= searchMaxWords {
			break
		}
	}
	return out
}

func shortSearchToken(tok string) bool {
	switch tok {
	case "go", "c#", "c", "ai", "ml", "qa", "hr", "ui", "ux", "db":
		return true
	default:
		return false
	}
}

// vacancySearchHaystackSQL is a lowercased text blob for ILIKE matching (alias v, e, a must be in scope).
func vacancySearchHaystackSQL() string {
	return `lower(concat_ws(' ',
		v.name,
		COALESCE(v.company_name, ''),
		COALESCE(e.name, ''),
		COALESCE(v.location, ''),
		COALESCE(a.name, ''),
		COALESCE(v.description, ''),
		COALESCE(v.conditions, ''),
		COALESCE((SELECT string_agg(lower(vs.skill), ' ') FROM vacancy_skills vs WHERE vs.vacancy_id = v.id), '')
	))`
}

// searchFilterSQL returns AND-clause and the words array arg for $paramIdx (empty words → "", nil).
func searchFilterSQL(words []string, paramIdx int) (string, []any) {
	if len(words) == 0 {
		return "", nil
	}
	return fmt.Sprintf(` AND (
			SELECT COALESCE(bool_and(%s LIKE '%%' || w || '%%'), true)
			FROM unnest($%d::text[]) AS w
			WHERE char_length(w) >= 1
		)`, vacancySearchHaystackSQL(), paramIdx), []any{words}
}

// searchRankSQL orders by relevance when searching (uses same words array param).
func searchRankSQL(words []string, paramIdx int, prefix string) string {
	if len(words) == 0 {
		return "0"
	}
	// prefix is table alias prefix for pick step, e.g. "p." — haystack built from pick columns
	h := fmt.Sprintf(`lower(concat_ws(' ',
		%sname,
		COALESCE(%sdisp_company, ''),
		COALESCE(%sdisp_loc, ''),
		COALESCE(%saname, '')
	))`, prefix, prefix, prefix, prefix)
	parts := make([]string, 0, len(words)+2)
	parts = append(parts, fmt.Sprintf(`(CASE WHEN %s LIKE '%%' || ($%d::text[])[1] || '%%' THEN 100 ELSE 0 END)`, prefix+"name", paramIdx))
	parts = append(parts, fmt.Sprintf(`(CASE WHEN %s LIKE '%%' || ($%d::text[])[1] || '%%' THEN 40 ELSE 0 END)`, prefix+"disp_company", paramIdx))
	for i := range words {
		parts = append(parts, fmt.Sprintf(`(CASE WHEN %s LIKE '%%' || ($%d::text[])[%d] || '%%' THEN 10 ELSE 0 END)`, h, paramIdx, i+1))
	}
	return strings.Join(parts, " + ")
}
