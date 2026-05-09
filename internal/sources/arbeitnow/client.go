package arbeitnow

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

const apiURL = "https://www.arbeitnow.com/api/job-board-api"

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

func (c *Client) Name() string { return "arbeitnow" }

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
		return nil, fmt.Errorf("arbeitnow http %d: %s", resp.StatusCode, string(raw))
	}

	var payload struct {
		Data []struct {
			Slug        string `json:"slug"`
			CompanyName string `json:"company_name"`
			Title       string `json:"title"`
			Description string `json:"description"`
			CreatedAt   string `json:"created_at"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, err
	}

	searchQuery := q.Language.SearchQuery
	var vacancies []sources.Vacancy
	for _, row := range payload.Data {
		if row.Slug == "" || row.Title == "" {
			continue
		}
		hay := strings.Join([]string{row.Title, row.Description, row.CompanyName}, " ")
		if !sources.MatchesSearchQuery(hay, searchQuery) {
			continue
		}

		desc := sources.StripHTML(row.Description)
		var pub *time.Time
		if row.CreatedAt != "" {
			for _, layout := range []string{time.RFC3339, "2006-01-02 15:04:05"} {
				if t, e := time.Parse(layout, row.CreatedAt); e == nil {
					tt := t.UTC()
					pub = &tt
					break
				}
			}
		}

		itemRaw, _ := json.Marshal(row)
		vacancies = append(vacancies, sources.Vacancy{
			Source:      c.Name(),
			ExternalID:  row.Slug,
			Title:       strings.TrimSpace(row.Title),
			Company:     strings.TrimSpace(row.CompanyName),
			URL:         "https://www.arbeitnow.com/view/" + row.Slug,
			Location:    "Germany / EU (check listing)",
			Description: desc,
			Raw:         itemRaw,
			PublishedAt: pub,
		})
	}

	return &sources.SearchResult{
		Vacancies: vacancies,
		HasMore:   false,
		NextPage:  2,
	}, nil
}
