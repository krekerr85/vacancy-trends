package hhclient

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/avast/retry-go/v4"
	redisx "hhru-parser/internal/cache/redisx"
	"hhru-parser/internal/metrics"

	"github.com/redis/go-redis/v9"
)

const BaseURL = "https://api.hh.ru"

// Client calls hh.ru public API with retries and optional Redis rate limiting.
type Client struct {
	http    *http.Client
	base    string
	ua      string
	limiter *redisx.TokenBucket
	rdb     *redis.Client
	rlKey   string
	qps     float64
	burst   int

	tokMu          sync.Mutex
	accessToken    string // Bearer token for api.hh.ru
	tokenFromEnv   bool   // if true, do not refresh by time (unknown expiry)
	tokenExpiry    time.Time
	oauthClientID     string
	oauthClientSecret string
}

type Option func(*Client)

func WithRedisLimiter(rdb *redis.Client, key string, qps float64, burst int) Option {
	return func(c *Client) {
		c.rdb = rdb
		c.limiter = redisx.NewTokenBucket(rdb)
		c.rlKey = key
		c.qps = qps
		c.burst = burst
	}
}

// WithApplicationOAuth sets optional OAuth2 application access for api.hh.ru.
// If accessToken is non-empty (e.g. from HH_ACCESS_TOKEN), it is used as-is until you change it.
// If accessToken is empty but clientID and clientSecret are set, the client fetches a token
// (client_credentials) on first request and refreshes before expires_in elapses.
func WithApplicationOAuth(accessToken, clientID, clientSecret string) Option {
	return func(c *Client) {
		t := strings.TrimSpace(accessToken)
		if t != "" {
			c.accessToken = t
			c.tokenFromEnv = true
			c.tokenExpiry = time.Time{}
		}
		c.oauthClientID = strings.TrimSpace(clientID)
		c.oauthClientSecret = strings.TrimSpace(clientSecret)
	}
}

func New(userAgent string, opts ...Option) *Client {
	c := &Client{
		http: &http.Client{Timeout: 30 * time.Second},
		base: BaseURL,
		ua:   userAgent,
	}
	for _, o := range opts {
		o(c)
	}
	return c
}

func (c *Client) ensureAccessToken(ctx context.Context) error {
	c.tokMu.Lock()
	if c.tokenFromEnv && c.accessToken != "" {
		c.tokMu.Unlock()
		return nil
	}
	if c.accessToken != "" && !c.tokenFromEnv {
		if c.tokenExpiry.IsZero() || time.Now().Before(c.tokenExpiry.Add(-2*time.Minute)) {
			c.tokMu.Unlock()
			return nil
		}
	}
	if c.oauthClientID == "" || c.oauthClientSecret == "" {
		c.tokMu.Unlock()
		return nil
	}
	id, sec, ua := c.oauthClientID, c.oauthClientSecret, c.ua
	c.tokMu.Unlock()

	tok, expIn, err := FetchApplicationAccessToken(ctx, ua, id, sec)
	if err != nil {
		return err
	}
	c.tokMu.Lock()
	defer c.tokMu.Unlock()
	c.accessToken = tok
	c.tokenFromEnv = false
	if expIn > 0 {
		c.tokenExpiry = time.Now().Add(time.Duration(expIn) * time.Second)
	} else {
		// API may omit expires_in for long-lived app tokens; avoid hammering oauth.
		c.tokenExpiry = time.Now().Add(14 * 24 * time.Hour)
	}
	return nil
}

func (c *Client) do(ctx context.Context, method, path string, q url.Values) ([]byte, int, error) {
	u := c.base + path
	if q != nil && q.Encode() != "" {
		u += "?" + q.Encode()
	}
	timer := time.Now()
	defer func() {
		metrics.HHRequestDuration.WithLabelValues(method, path).Observe(time.Since(timer).Seconds())
	}()

	var body []byte
	var status int
	err := retry.Do(
		func() error {
			if c.limiter != nil && c.rdb != nil && c.rlKey != "" {
				if err := c.limiter.Wait(ctx, c.rlKey, c.qps, c.burst, 1); err != nil {
					return err
				}
			}
			req, err := http.NewRequestWithContext(ctx, method, u, nil)
			if err != nil {
				return retry.Unrecoverable(err)
			}
			if err := c.ensureAccessToken(ctx); err != nil {
				return retry.Unrecoverable(err)
			}
			c.tokMu.Lock()
			bearer := c.accessToken
			c.tokMu.Unlock()
			if bearer != "" {
				req.Header.Set("Authorization", "Bearer "+bearer)
			}
			// HH OpenAPI требует HH-User-Agent; дублируем в User-Agent для совместимости.
			req.Header.Set("HH-User-Agent", c.ua)
			req.Header.Set("User-Agent", c.ua)
			req.Header.Set("Accept", "application/json")
			resp, err := c.http.Do(req)
			if err != nil {
				return err
			}
			defer resp.Body.Close()
			status = resp.StatusCode
			b, rerr := io.ReadAll(resp.Body)
			if rerr != nil {
				return rerr
			}
			if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
				return fmt.Errorf("hh http %d: %s", resp.StatusCode, truncate(string(b), 200))
			}
			if resp.StatusCode >= 400 {
				return retry.Unrecoverable(fmt.Errorf("hh http %d: %s", resp.StatusCode, truncate(string(b), 200)))
			}
			body = b
			return nil
		},
		retry.Attempts(6),
		retry.DelayType(retry.BackOffDelay),
		retry.MaxDelay(8*time.Second),
		retry.Context(ctx),
	)
	class := statusClass(status)
	metrics.HHRequestsTotal.WithLabelValues(method, path, class).Inc()
	if err != nil {
		return nil, status, err
	}
	return body, status, nil
}

func statusClass(code int) string {
	if code == 0 {
		return "unknown"
	}
	s := strconv.Itoa(code)
	if len(s) >= 1 {
		return s[0:1] + "xx"
	}
	return "unknown"
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

// SearchParams for GET /vacancies
type SearchParams struct {
	Text             string
	Area             string
	ProfessionalRole string
	SearchField      string
	DateFrom         time.Time
	DateTo           time.Time
	Page             int
	PerPage          int
	OnlyWithSalary   bool
}

type VacancySearchResponse struct {
	Found   int           `json:"found"`
	Pages   int           `json:"pages"`
	Page    int           `json:"page"`
	PerPage int           `json:"per_page"`
	Items   []VacancyItem `json:"items"`
}

type VacancyItem struct {
	ID             json.Number `json:"id"`
	Name           string      `json:"name"`
	URL            string      `json:"url"`
	AlternateURL   string      `json:"alternate_url"`
	PublishedAt    string      `json:"published_at"`
	Employer       vacEmployer `json:"employer"`
	Area           vacArea     `json:"area"`
	Salary         vacSalary   `json:"salary"`
	KeySkills      []struct {
		Name string `json:"name"`
	} `json:"key_skills"`
}

type vacEmployer struct {
	Name string `json:"name"`
	ID   string `json:"id"`
}

type vacArea struct {
	Name string `json:"name"`
	ID   string `json:"id"`
}

type vacSalary struct {
	From     *float64 `json:"from"`
	To       *float64 `json:"to"`
	Currency string   `json:"currency"`
	Gross    *bool    `json:"gross"`
}

func (v VacancyItem) IDString() string {
	return strings.Trim(v.ID.String(), `"`)
}

func (c *Client) SearchVacancies(ctx context.Context, p SearchParams) (*VacancySearchResponse, error) {
	q := url.Values{}
	if p.Text != "" {
		q.Set("text", p.Text)
	}
	if p.Area != "" {
		q.Set("area", p.Area)
	}
	if p.ProfessionalRole != "" {
		q.Set("professional_role", p.ProfessionalRole)
	}
	if p.SearchField != "" {
		q.Set("search_field", p.SearchField)
	}
	if !p.DateFrom.IsZero() {
		q.Set("date_from", p.DateFrom.Format(time.RFC3339))
	}
	if !p.DateTo.IsZero() {
		q.Set("date_to", p.DateTo.Format(time.RFC3339))
	}
	if p.Page > 0 {
		q.Set("page", strconv.Itoa(p.Page))
	}
	per := p.PerPage
	if per == 0 {
		per = 100
	}
	q.Set("per_page", strconv.Itoa(per))
	if p.OnlyWithSalary {
		q.Set("only_with_salary", "true")
	}
	raw, _, err := c.do(ctx, http.MethodGet, "/vacancies", q)
	if err != nil {
		return nil, err
	}
	var out VacancySearchResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// VacancyDetail from GET /vacancies/{id}
type VacancyDetail struct {
	ID          json.Number     `json:"id"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Archived    bool            `json:"archived"`
	PublishedAt string          `json:"published_at"`
	CreatedAt   string          `json:"created_at"`
	URL         string          `json:"alternate_url"`
	Employer    json.RawMessage `json:"employer"`
	Area        json.RawMessage `json:"area"`
	Experience     json.RawMessage `json:"experience"`
	Employment     json.RawMessage `json:"employment"`
	Schedule       json.RawMessage `json:"schedule"`
	EmploymentForm json.RawMessage `json:"employment_form"`
	WorkFormat     json.RawMessage `json:"work_format"`
	Salary         json.RawMessage `json:"salary"`
	KeySkills   []struct {
		Name string `json:"name"`
	} `json:"key_skills"`
	Raw json.RawMessage `json:"-"`
}

func (c *Client) GetVacancy(ctx context.Context, id string) (*VacancyDetail, []byte, error) {
	raw, _, err := c.do(ctx, http.MethodGet, "/vacancies/"+url.PathEscape(id), nil)
	if err != nil {
		return nil, nil, err
	}
	var d VacancyDetail
	if err := json.Unmarshal(raw, &d); err != nil {
		return nil, raw, err
	}
	d.Raw = raw
	return &d, raw, nil
}

func (d VacancyDetail) IDString() string {
	return strings.Trim(d.ID.String(), `"`)
}

func EmployerID(raw json.RawMessage) (int64, bool) {
	var m struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		return 0, false
	}
	m.ID = strings.TrimSpace(m.ID)
	if m.ID == "" {
		return 0, false
	}
	n, err := strconv.ParseInt(m.ID, 10, 64)
	if err != nil {
		return 0, false
	}
	return n, true
}

func AreaID(raw json.RawMessage) (int, bool) {
	var m struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		return 0, false
	}
	n, err := strconv.Atoi(strings.TrimSpace(m.ID))
	if err != nil {
		return 0, false
	}
	return n, true
}

func ExperienceID(raw json.RawMessage) string {
	return dictionaryID(raw)
}

func EmploymentID(raw json.RawMessage) string {
	return dictionaryID(raw)
}

func ScheduleID(raw json.RawMessage) string {
	return dictionaryID(raw)
}

// DictionaryName returns the Russian display name from hh.ru dictionary JSON (schedule, employment, etc.).
func DictionaryName(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var m struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		return ""
	}
	if n := strings.TrimSpace(m.Name); n != "" {
		return n
	}
	return strings.TrimSpace(m.ID)
}

func dictionaryID(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var m struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(raw, &m)
	return strings.TrimSpace(m.ID)
}

// VacancyMetaIDs returns experience, employment, schedule ids for storage (hh.ru detail API).
func VacancyMetaIDs(d *VacancyDetail) (experience, employment, schedule string) {
	if d == nil {
		return "", "", ""
	}
	experience = ExperienceID(d.Experience)
	employment = EmploymentID(d.Employment)
	if employment == "" {
		employment = EmploymentFormID(d.EmploymentForm)
	}
	schedule = ScheduleID(d.Schedule)
	if schedule == "" {
		schedule = WorkFormatSchedule(d.WorkFormat)
	}
	return experience, employment, schedule
}

// EmploymentFormID reads employment_form.id (new hh.ru API field).
func EmploymentFormID(raw json.RawMessage) string {
	id := dictionaryID(raw)
	if id == "" {
		return ""
	}
	switch strings.ToUpper(id) {
	case "FULL":
		return "full"
	case "PART":
		return "part"
	case "PROJECT":
		return "project"
	case "PROBATION":
		return "probation"
	default:
		return strings.ToLower(id)
	}
}

// WorkFormatSchedule maps work_format[] to legacy schedule ids used in tags.
func WorkFormatSchedule(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var items []struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(raw, &items); err != nil {
		return ""
	}
	for _, it := range items {
		switch strings.ToUpper(strings.TrimSpace(it.ID)) {
		case "REMOTE":
			return "remote"
		case "HYBRID":
			return "hybrid"
		case "ON_SITE":
			return "fullDay"
		}
	}
	return ""
}

type SalaryParsed struct {
	From     *float64
	To       *float64
	Currency string
	Gross    *bool
}

func ParseSalary(raw json.RawMessage) *SalaryParsed {
	if len(raw) == 0 {
		return nil
	}
	var m struct {
		From     *float64 `json:"from"`
		To       *float64 `json:"to"`
		Currency string   `json:"currency"`
		Gross    *bool    `json:"gross"`
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil
	}
	out := &SalaryParsed{Currency: m.Currency, Gross: m.Gross}
	if m.From != nil {
		f := *m.From
		out.From = &f
	}
	if m.To != nil {
		f := *m.To
		out.To = &f
	}
	return out
}
