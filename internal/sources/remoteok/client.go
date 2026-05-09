package remoteok

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"hhru-parser/internal/sources"
)

const apiURL = "https://remoteok.com/api"

// Client loads public JSON from Remote OK (no API key). Respect their ToS: attribute Remote OK + link on your site.
type Client struct {
	http *http.Client
	ua   string
}

func New(userAgent string) *Client {
	if strings.TrimSpace(userAgent) == "" {
		userAgent = "hhru-parser/1.0"
	}
	return &Client{
		http: &http.Client{Timeout: 45 * time.Second},
		ua:   userAgent,
	}
}

func (c *Client) Name() string { return "remoteok" }

func (c *Client) Search(ctx context.Context, q sources.SearchQuery) (*sources.SearchResult, error) {
	if q.Page > 1 {
		return &sources.SearchResult{Vacancies: nil, HasMore: false, NextPage: q.Page}, nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", c.ua)
	req.Header.Set("Accept", "application/json")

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
		return nil, fmt.Errorf("remoteok http %d: %s", resp.StatusCode, string(raw))
	}

	var items []json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, err
	}

	searchQuery := q.Language.SearchQuery
	var vacancies []sources.Vacancy
	for _, item := range items {
		var probe struct {
			Legal string `json:"legal"`
			ID    string `json:"id"`
			Slug  string `json:"slug"`
		}
		if err := json.Unmarshal(item, &probe); err != nil {
			continue
		}
		if probe.Legal != "" || probe.Slug == "" {
			continue
		}

		var row struct {
			ID          string   `json:"id"`
			Slug        string   `json:"slug"`
			Date        string   `json:"date"`
			Company     string   `json:"company"`
			Position    string   `json:"position"`
			Tags        []string `json:"tags"`
			Description string   `json:"description"`
		}
		if err := json.Unmarshal(item, &row); err != nil {
			continue
		}

		hay := strings.Join([]string{
			row.Position,
			row.Description,
			strings.Join(row.Tags, " "),
		}, " ")
		if !sources.MatchesSearchQuery(hay, searchQuery) {
			continue
		}

		ext := row.ID
		if ext == "" {
			ext = row.Slug
		}
		desc := sources.StripHTML(row.Description)
		var pub *time.Time
		if row.Date != "" {
			for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05Z07:00"} {
				if t, e := time.Parse(layout, row.Date); e == nil {
					tt := t.UTC()
					pub = &tt
					break
				}
			}
		}

		itemRaw, _ := json.Marshal(row)
		vacancies = append(vacancies, sources.Vacancy{
			Source:      c.Name(),
			ExternalID:  ext,
			Title:       strings.TrimSpace(row.Position),
			Company:     strings.TrimSpace(row.Company),
			URL:         "https://remoteok.com/remote-jobs/" + row.Slug,
			Location:    "Remote",
			Description: desc,
			Conditions:  "Remote",
			Skills:      row.Tags,
			PublishedAt: pub,
			Raw:         itemRaw,
		})
	}

	return &sources.SearchResult{
		Vacancies: vacancies,
		HasMore:   false,
		NextPage:  2,
	}, nil
}
