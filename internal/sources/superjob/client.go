package superjob

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"hhru-parser/internal/sources"
)

const baseURL = "https://api.superjob.ru/2.0"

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

func (c *Client) Name() string { return "superjob" }

func (c *Client) Search(ctx context.Context, q sources.SearchQuery) (*sources.SearchResult, error) {
	if c.apiKey == "" {
		return nil, sources.ErrMissingKey(c.Name(), "SUPERJOB_API_KEY")
	}
	perPage := q.PerPage
	if perPage <= 0 || perPage > 100 {
		perPage = 100
	}
	page := q.Page
	if page < 0 {
		page = 0
	}
	params := url.Values{}
	params.Set("keyword", sources.Keywords(q.Language.SearchQuery))
	params.Set("count", strconv.Itoa(perPage))
	params.Set("page", strconv.Itoa(page))
	if !q.From.IsZero() {
		params.Set("date_published_from", strconv.FormatInt(q.From.Unix(), 10))
	}
	if !q.To.IsZero() {
		params.Set("date_published_to", strconv.FormatInt(q.To.Unix(), 10))
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/vacancies/?"+params.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Api-App-Id", c.apiKey)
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
		return nil, fmt.Errorf("superjob http %d: %s", resp.StatusCode, string(raw))
	}

	var out struct {
		Objects []struct {
			ID         int64  `json:"id"`
			Profession string `json:"profession"`
			FirmName   string `json:"firm_name"`
			Town       *struct {
				Title string `json:"title"`
			} `json:"town"`
			Link       string `json:"link"`
			Candidat   string `json:"candidat"`
			TypeOfWork *struct {
				Title string `json:"title"`
			} `json:"type_of_work"`
			PaymentFrom float64 `json:"payment_from"`
			PaymentTo   float64 `json:"payment_to"`
			Currency    string  `json:"currency"`
			DatePubTo   int64   `json:"date_pub_to"`
		} `json:"objects"`
		More bool `json:"more"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}

	vacancies := make([]sources.Vacancy, 0, len(out.Objects))
	for _, item := range out.Objects {
		externalID := strconv.FormatInt(item.ID, 10)
		var loc string
		if item.Town != nil {
			loc = item.Town.Title
		}
		var sf, st *float64
		if item.PaymentFrom > 0 {
			v := item.PaymentFrom
			sf = &v
		}
		if item.PaymentTo > 0 {
			v := item.PaymentTo
			st = &v
		}
		var published *time.Time
		if item.DatePubTo > 0 {
			t := time.Unix(item.DatePubTo, 0).UTC()
			published = &t
		}
		itemRaw, _ := json.Marshal(item)
		var conditions string
		if item.TypeOfWork != nil {
			conditions = item.TypeOfWork.Title
		}
		vacancies = append(vacancies, sources.Vacancy{
			Source:      c.Name(),
			ExternalID:  externalID,
			Title:       item.Profession,
			Company:     item.FirmName,
			URL:         item.Link,
			Location:    loc,
			Description: item.Candidat,
			Conditions:  conditions,
			SalaryFrom:  sf,
			SalaryTo:    st,
			Currency:    item.Currency,
			PublishedAt: published,
			Raw:         itemRaw,
		})
	}
	return &sources.SearchResult{
		Vacancies: vacancies,
		HasMore:   out.More,
		NextPage:  page + 1,
	}, nil
}
