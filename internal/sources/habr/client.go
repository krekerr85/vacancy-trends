package habr

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"hhru-parser/internal/sources"
)

const baseURL = "https://career.habr.com/vacancies/rss"

var htmlTagRE = regexp.MustCompile(`<[^>]+>`)
var skillRE = regexp.MustCompile(`#([^\s,\.]+)`)
var salaryRE = regexp.MustCompile(`(?i)(?:от\s+)?([0-9][0-9\s]*)\s*(?:₽|руб\.?|\$|€)(?:\s+до\s+([0-9][0-9\s]*)\s*(?:₽|руб\.?|\$|€))?`)

type Client struct {
	http *http.Client
}

func New() *Client {
	return &Client{http: &http.Client{Timeout: 30 * time.Second}}
}

func (c *Client) Name() string { return "habr" }

func (c *Client) Search(ctx context.Context, q sources.SearchQuery) (*sources.SearchResult, error) {
	page := q.Page
	if page <= 0 {
		page = 1
	}
	params := url.Values{}
	params.Set("q", sources.Keywords(q.Language.SearchQuery))
	params.Set("page", strconv.Itoa(page))
	params.Set("per_page", "25")
	params.Set("sort", "date")
	params.Set("type", "all")
	if q.Area != "" && q.Area != "113" {
		params.Set("city", q.Area)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"?"+params.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/rss+xml, application/xml;q=0.9, */*;q=0.8")
	req.Header.Set("User-Agent", "hhru-parser/1.0")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("habr http %d: %s", resp.StatusCode, string(raw))
	}

	var feed rssFeed
	if err := xml.Unmarshal(raw, &feed); err != nil {
		return nil, err
	}

	vacancies := make([]sources.Vacancy, 0, len(feed.Channel.Items))
	for _, item := range feed.Channel.Items {
		externalID := strings.TrimSpace(item.GUID.Value)
		if externalID == "" {
			externalID = strings.TrimSpace(item.Link)
		}
		if externalID == "" {
			continue
		}
		published := parsePubDate(item.PubDate)
		description := stripHTML(item.Description)
		salaryFrom, salaryTo, currency := parseSalary(description)
		location := parseLocation(description)
		conditions := parseConditions(description)
		skills := parseSkills(description)
		itemRaw, _ := json.Marshal(item)
		vacancies = append(vacancies, sources.Vacancy{
			Source:      c.Name(),
			ExternalID:  externalID,
			Title:       normalizeTitle(item.Title),
			Company:     strings.TrimSpace(item.Author),
			URL:         strings.TrimSpace(item.Link),
			Location:    location,
			Description: description,
			Conditions:  conditions,
			Skills:      skills,
			SalaryFrom:  salaryFrom,
			SalaryTo:    salaryTo,
			Currency:    currency,
			PublishedAt: published,
			Raw:         itemRaw,
		})
	}

	return &sources.SearchResult{
		Vacancies: vacancies,
		HasMore:   len(vacancies) == 25,
		NextPage:  page + 1,
	}, nil
}

type rssFeed struct {
	Channel struct {
		Items []rssItem `xml:"item"`
	} `xml:"channel"`
}

type rssItem struct {
	Title       string  `xml:"title" json:"title"`
	Link        string  `xml:"link" json:"link"`
	Description string  `xml:"description" json:"description"`
	Author      string  `xml:"author" json:"author"`
	PubDate     string  `xml:"pubDate" json:"pubDate"`
	GUID        rssGUID `xml:"guid" json:"guid"`
}

type rssGUID struct {
	Value string `xml:",chardata" json:"value"`
}

func parsePubDate(s string) *time.Time {
	for _, layout := range []string{time.RFC1123Z, time.RFC1123, time.RFC822Z, time.RFC822} {
		if t, err := time.Parse(layout, strings.TrimSpace(s)); err == nil {
			tt := t.UTC()
			return &tt
		}
	}
	return nil
}

func stripHTML(s string) string {
	s = htmlTagRE.ReplaceAllString(s, " ")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.Join(strings.Fields(s), " ")
	return s
}

func normalizeTitle(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "Требуется ")
	if idx := strings.LastIndex(s, "»"); idx > 0 && strings.HasPrefix(s, "«") {
		return strings.TrimSpace(s[len("«"):idx])
	}
	if idx := strings.LastIndex(s, "\""); idx > 0 && strings.HasPrefix(s, "\"") {
		return strings.TrimSpace(s[1:idx])
	}
	s = strings.Trim(s, "«» ")
	return s
}

func parseSkills(desc string) []string {
	matches := skillRE.FindAllStringSubmatch(desc, -1)
	seen := map[string]bool{}
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		if len(m) < 2 {
			continue
		}
		skill := strings.TrimSpace(m[1])
		key := strings.ToLower(skill)
		if skill == "" || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, skill)
	}
	return out
}

func parseSalary(desc string) (*float64, *float64, string) {
	m := salaryRE.FindStringSubmatch(desc)
	if len(m) == 0 {
		return nil, nil, ""
	}
	cur := "RUR"
	full := salaryRE.FindString(desc)
	if strings.Contains(full, "$") {
		cur = "USD"
	} else if strings.Contains(full, "€") {
		cur = "EUR"
	}
	from := parseAmount(m[1])
	var to *float64
	if len(m) > 2 && strings.TrimSpace(m[2]) != "" {
		to = parseAmount(m[2])
	}
	return from, to, cur
}

func parseAmount(s string) *float64 {
	s = strings.ReplaceAll(s, " ", "")
	if s == "" {
		return nil
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return nil
	}
	return &v
}

func parseLocation(desc string) string {
	parts := strings.Split(desc, ".")
	if len(parts) < 2 {
		return ""
	}
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if strings.Contains(p, "(Россия)") || strings.Contains(p, "(Беларусь)") || strings.Contains(p, "(Сербия)") {
			return p
		}
	}
	return ""
}

func parseConditions(desc string) string {
	var parts []string
	if strings.Contains(desc, "Полный рабочий день") {
		parts = append(parts, "Полный рабочий день")
	}
	if strings.Contains(desc, "Можно удалённо") {
		parts = append(parts, "Можно удалённо")
	}
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, ". ")
}
