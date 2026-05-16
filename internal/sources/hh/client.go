// Package hh implements vacancy search via official api.hh.ru (HeadHunter).
// Requires OAuth (HH_ACCESS_TOKEN or CLIENT_ID + CLIENT_SECRET); anonymous search is often rejected.
package hh

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"hhru-parser/internal/config"
	"hhru-parser/internal/domain"
	"hhru-parser/internal/hhclient"
	"hhru-parser/internal/sources"

	"github.com/redis/go-redis/v9"
)

// Source loads vacancies from https://api.hh.ru/vacancies
type Source struct {
	api         *hhclient.Client
	area        string
	role        string
	fetchDetail bool
}

// New builds an hh.ru API source. Pass nil rdb to skip Redis rate limiting.
func New(cfg *config.Config, rdb *redis.Client) *Source {
	opts := []hhclient.Option{
		hhclient.WithApplicationOAuth(cfg.HHAccessToken, cfg.OAuthHHClientID(), cfg.OAuthHHClientSecret()),
	}
	if rdb != nil {
		opts = append(opts, hhclient.WithRedisLimiter(rdb, "hh:fetcher:rl", cfg.HHRateLimitQPS, cfg.HHRateLimitBurst))
	}
	area := "113"
	for _, p := range strings.Split(cfg.FetcherAreas, ",") {
		p = strings.TrimSpace(p)
		if p != "" {
			area = p
			break
		}
	}
	role := strings.TrimSpace(cfg.FetcherHHProfessionalRole)
	return &Source{
		api:         hhclient.New(cfg.HHUserAgent, opts...),
		area:        area,
		role:        role,
		fetchDetail: !cfg.FetcherHHSkipDetail,
	}
}

func (s *Source) Name() string { return "hh" }

// hhSearchText picks a single token for the ?text= parameter.
// Keywords() turns ("python" OR "django") into "python django …"; on hh.ru several words in `text`
// with search_field=name behave like a strict AND on the title, so stacks that often appear alone
// in headings (Kotlin, Scala, Java) dominate and Python/Go/JS get almost nothing.
func hhSearchText(searchQuery, langCode string) string {
	kw := strings.TrimSpace(sources.Keywords(searchQuery))
	parts := strings.Fields(kw)
	if len(parts) == 0 {
		return langCode
	}
	// Go: avoid bare "go" (noise); prefer "golang" if present.
	if langCode == "go" {
		for _, p := range parts {
			if strings.EqualFold(p, "golang") {
				return "golang"
			}
		}
	}
	// Prefer first token of meaningful length (skip 1-letter leftovers).
	for _, p := range parts {
		if len(strings.TrimSpace(p)) >= 2 {
			return p
		}
	}
	return parts[0]
}

// hhVacancySearchText builds ?text= for api.hh.ru/vacancies. Curated labels match how stacks appear
// in Russian vacancy titles; generic Keywords() was too weak for JS/Python/C#/Go vs JVM-heavy tokens.
func hhVacancySearchText(lang domain.Language) string {
	code := strings.ToLower(strings.TrimSpace(lang.Code))
	curated := map[string]string{
		"python":     "Python",
		"go":         "Golang",
		"javascript": "JavaScript",
		"csharp":     "C#",
		"cpp":        "C++",
		"java":       "Java",
		"kotlin":     "Kotlin",
		"scala":      "Scala",
		"rust":       "Rust",
		"php":        "PHP",
		"ruby":       "Ruby",
		"swift":      "Swift",
		"elixir":     "Elixir",
	}
	if t, ok := curated[code]; ok {
		return t
	}
	if dn := strings.TrimSpace(lang.DisplayName); dn != "" {
		return dn
	}
	return hhSearchText(lang.SearchQuery, lang.Code)
}

func (s *Source) Search(ctx context.Context, q sources.SearchQuery) (*sources.SearchResult, error) {
	text := hhVacancySearchText(q.Language)
	hhPage := q.Page - 1
	if hhPage < 0 {
		hhPage = 0
	}
	per := q.PerPage
	if per <= 0 || per > 100 {
		per = 100
	}

	resp, err := s.api.SearchVacancies(ctx, hhclient.SearchParams{
		Text:             text,
		Area:             s.area,
		ProfessionalRole: s.role,
		// Omit search_field: default search is broader than name-only AND on several keywords.
		SearchField: "",
		DateFrom:    q.From,
		DateTo:      q.To,
		Page:        hhPage,
		PerPage:     per,
	})
	if err != nil {
		return nil, err
	}

	pages := resp.Pages
	if pages == 0 && len(resp.Items) > 0 {
		pages = 1
	}
	hasMore := false
	if pages > 0 {
		hasMore = resp.Page+1 < pages
	}

	vacancies := make([]sources.Vacancy, 0, len(resp.Items))
	for _, it := range resp.Items {
		id := it.IDString()
		if id == "" || strings.TrimSpace(it.Name) == "" {
			continue
		}
		link := strings.TrimSpace(it.AlternateURL)
		if link == "" {
			link = strings.TrimSpace(it.URL)
		}
		if link == "" {
			link = "https://hh.ru/vacancy/" + id
		}
		var pub *time.Time
		if ts := strings.TrimSpace(it.PublishedAt); ts != "" {
			for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05-07:00", "2006-01-02T15:04:05Z07:00"} {
				if t, e := time.Parse(layout, ts); e == nil {
					tt := t.UTC()
					pub = &tt
					break
				}
			}
		}
		skills := make([]string, 0, len(it.KeySkills))
		for _, ks := range it.KeySkills {
			if n := strings.TrimSpace(ks.Name); n != "" {
				skills = append(skills, n)
			}
		}
		company := strings.TrimSpace(it.Employer.Name)
		loc := strings.TrimSpace(it.Area.Name)
		raw, _ := json.Marshal(it)

		var sf, st *float64
		var cur string
		if it.Salary.From != nil {
			f := *it.Salary.From
			sf = &f
		}
		if it.Salary.To != nil {
			f := *it.Salary.To
			st = &f
		}
		cur = strings.TrimSpace(it.Salary.Currency)

		v := sources.Vacancy{
			Source:      s.Name(),
			ExternalID:  id,
			Title:       strings.TrimSpace(it.Name),
			Company:     company,
			URL:         link,
			Location:    loc,
			Description: "",
			Conditions:  "",
			Skills:      skills,
			SalaryFrom:  sf,
			SalaryTo:    st,
			Currency:    cur,
			PublishedAt: pub,
			Raw:         raw,
		}
		// HH search is fuzzy; results often include unrelated stacks. Only keep rows that match
		// the language OR-query (title + employer + key skills), same idea as Remote OK.
		hay := strings.Join(append([]string{v.Title, v.Company}, v.Skills...), " ")
		if !sources.MatchesSearchQuery(hay, q.Language.SearchQuery) {
			continue
		}
		if s.fetchDetail {
			if det, _, err := s.api.GetVacancy(ctx, id); err == nil {
				v.Description = strings.TrimSpace(det.Description)
			}
		}
		vacancies = append(vacancies, v)
	}

	return &sources.SearchResult{
		Vacancies: vacancies,
		HasMore:   hasMore,
		NextPage:  q.Page + 1,
	}, nil
}
