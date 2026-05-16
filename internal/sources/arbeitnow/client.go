package arbeitnow

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"hhru-parser/internal/sources"
)

const apiURL = "https://www.arbeitnow.com/api/job-board-api"

// cloudflare tends to challenge rapid identical GETs (fetcher calls Search once per language).
const payloadCacheTTL = 5 * time.Minute

type Client struct {
	http *http.Client
	ua   string

	mu        sync.Mutex
	cachedRaw []byte
	cachedAt  time.Time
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

	raw, err := c.fetchPayload(ctx)
	if err != nil {
		return nil, err
	}

	var payload struct {
		Data []struct {
			Slug        string          `json:"slug"`
			CompanyName string          `json:"company_name"`
			Title       string          `json:"title"`
			Description string          `json:"description"`
			CreatedAt   json.RawMessage `json:"created_at"`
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
		pub := parseArbeitnowCreatedAt(row.CreatedAt)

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

func (c *Client) fetchPayload(ctx context.Context) ([]byte, error) {
	c.mu.Lock()
	if len(c.cachedRaw) > 0 && time.Since(c.cachedAt) < payloadCacheTTL {
		raw := bytes.Clone(c.cachedRaw)
		c.mu.Unlock()
		return raw, nil
	}
	c.mu.Unlock()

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

	c.mu.Lock()
	c.cachedRaw = bytes.Clone(raw)
	c.cachedAt = time.Now()
	c.mu.Unlock()
	return raw, nil
}

// parseArbeitnowCreatedAt accepts API drift: Unix seconds/ms as JSON number or a time string.
func parseArbeitnowCreatedAt(b json.RawMessage) *time.Time {
	b = bytes.TrimSpace(b)
	if len(b) == 0 || bytes.Equal(b, []byte("null")) {
		return nil
	}
	var n float64
	if err := json.Unmarshal(b, &n); err == nil && n != 0 {
		sec := int64(n)
		if n > 1e12 {
			sec = int64(n / 1000)
		}
		t := time.Unix(sec, 0).UTC()
		return &t
	}
	var s string
	if err := json.Unmarshal(b, &s); err != nil || s == "" {
		return nil
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02 15:04:05"} {
		if t, e := time.Parse(layout, s); e == nil {
			tt := t.UTC()
			return &tt
		}
	}
	return nil
}
