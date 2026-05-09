package jooble

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"hhru-parser/internal/sources"
)

type Client struct {
	apiKey string
	http   *http.Client
}

func New(apiKey string) *Client {
	return &Client{
		apiKey: apiKey,
		http:   &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *Client) Name() string { return "jooble" }

func (c *Client) Search(ctx context.Context, q sources.SearchQuery) (*sources.SearchResult, error) {
	if c.apiKey == "" {
		return nil, sources.ErrMissingKey(c.Name(), "JOOBLE_API_KEY")
	}
	page := q.Page
	if page <= 0 {
		page = 1
	}
	body, err := json.Marshal(map[string]any{
		"keywords": sources.Keywords(q.Language.SearchQuery),
		"location": q.Area,
		"page":     page,
	})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://jooble.org/api/"+c.apiKey, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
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
		return nil, fmt.Errorf("jooble http %d: %s", resp.StatusCode, string(raw))
	}

	var out struct {
		TotalCount int `json:"totalCount"`
		Jobs       []struct {
			ID       json.RawMessage `json:"id"`
			Title    string          `json:"title"`
			Location string          `json:"location"`
			Snippet  string          `json:"snippet"`
			Salary   string          `json:"salary"`
			Source   string          `json:"source"`
			Type     string          `json:"type"`
			Link     string          `json:"link"`
			Company  string          `json:"company"`
			Updated  string          `json:"updated"`
		} `json:"jobs"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}

	vacancies := make([]sources.Vacancy, 0, len(out.Jobs))
	for _, item := range out.Jobs {
		externalID := rawID(item.ID)
		if externalID == "" {
			externalID = item.Link
		}
		var published *time.Time
		if item.Updated != "" {
			if t, err := time.Parse(time.RFC3339, item.Updated); err == nil {
				tt := t.UTC()
				published = &tt
			} else if t, err := time.Parse("2006-01-02", item.Updated); err == nil {
				tt := t.UTC()
				published = &tt
			}
		}
		itemRaw, _ := json.Marshal(item)
		vacancies = append(vacancies, sources.Vacancy{
			Source:      c.Name(),
			ExternalID:  externalID,
			Title:       item.Title,
			Company:     item.Company,
			URL:         item.Link,
			Location:    item.Location,
			Description: item.Snippet,
			Conditions:  item.Type,
			Currency:    currencyFromSalary(item.Salary),
			PublishedAt: published,
			Raw:         itemRaw,
		})
	}
	hasMore := page*len(out.Jobs) < out.TotalCount && len(out.Jobs) > 0
	return &sources.SearchResult{
		Vacancies: vacancies,
		HasMore:   hasMore,
		NextPage:  page + 1,
	}, nil
}

func currencyFromSalary(s string) string {
	if strings.Contains(s, "$") {
		return "USD"
	}
	if strings.Contains(s, "€") {
		return "EUR"
	}
	if strings.Contains(s, "₽") || strings.Contains(strings.ToLower(s), "руб") {
		return "RUR"
	}
	return ""
}

func rawID(raw json.RawMessage) string {
	s := strings.TrimSpace(string(raw))
	if s == "" || s == "null" {
		return ""
	}
	var str string
	if err := json.Unmarshal(raw, &str); err == nil {
		return str
	}
	var n int64
	if err := json.Unmarshal(raw, &n); err == nil {
		return strconv.FormatInt(n, 10)
	}
	return strings.Trim(s, `"`)
}
