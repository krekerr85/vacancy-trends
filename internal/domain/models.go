package domain

import "time"

type Language struct {
	ID          int32  `json:"id"`
	Code        string `json:"code"`
	DisplayName string `json:"display_name"`
	SearchQuery string `json:"search_query"`
}

type VacancyUpsert struct {
	ID          int64
	Source      string
	ExternalID  string
	Name        string
	URL         string
	CompanyName string
	Location    string
	Description string
	Conditions  string
	EmployerID  *int64
	AreaID      *int
	Experience  string
	Employment  string
	Schedule    string
	SalaryFrom  *float64
	SalaryTo    *float64
	SalaryCur   string
	SalaryGross *bool
	PublishedAt *time.Time
	CreatedAt   *time.Time
	Archived    bool
	// LastSeenOpenFetchAt set by fetcher when vacancy appears in search results; nil = leave DB column unchanged on upsert.
	LastSeenOpenFetchAt *time.Time
	Raw                 []byte
	Skills              []string
	LanguageIDs         []int32
}

type TrendPoint struct {
	Date  string  `json:"date"`
	Value float64 `json:"value"`
}

// LanguageMarketRow is a snapshot for the market overview dashboard.
type LanguageMarketRow struct {
	Code              string   `json:"code"`
	DisplayName       string   `json:"display_name"`
	ActiveNow         int64    `json:"active_now"`
	TotalDaily        int64    `json:"total_daily"`
	TotalDailyPrev30  int64    `json:"total_daily_prev_30d"`
	New30d            int64    `json:"new_30d"`
	MedianSalaryRUB   *float64 `json:"median_salary_rub,omitempty"`
	WithSalary        int64    `json:"with_salary"`
	RemoteCount       int64    `json:"remote_count"`
	NoExpCount        int64    `json:"no_exp_count"`
	RemotePct         float64  `json:"remote_pct"`
	NoExpPct          float64  `json:"no_exp_pct"`
	SalaryCoveragePct float64  `json:"salary_coverage_pct"`
	Growth30dPct      float64  `json:"growth_30d_pct"`
}

type VacancyRow struct {
	ID             int64      `json:"id,string"`
	Source         string     `json:"source"`
	ExternalID     string     `json:"external_id"`
	Name           string     `json:"name"`
	URL            string     `json:"url,omitempty"`
	CompanyName    *string    `json:"company_name,omitempty"`
	Location       *string    `json:"location,omitempty"`
	SalaryFrom     *float64   `json:"salary_from,omitempty"`
	SalaryTo       *float64   `json:"salary_to,omitempty"`
	SalaryCurrency *string    `json:"salary_currency,omitempty"`
	Employer       *string    `json:"employer_name,omitempty"`
	Area           *string    `json:"area_name,omitempty"`
	PublishedAt    *time.Time `json:"published_at,omitempty"`
	LanguageCodes  []string   `json:"language_codes,omitempty"`
	Tags           []string   `json:"tags,omitempty"`
	// MergedVariants is set when this list row combines several DB rows (same title + employer, different cities).
	MergedVariants *int `json:"merged_variants,omitempty"`
}

type VacancyDetail struct {
	ID             int64      `json:"id,string"`
	Source         string     `json:"source"`
	ExternalID     string     `json:"external_id"`
	Name           string     `json:"name"`
	URL            string     `json:"url,omitempty"`
	CompanyName    *string    `json:"company_name,omitempty"`
	Location       *string    `json:"location,omitempty"`
	Description    *string    `json:"description,omitempty"`
	Conditions     *string    `json:"conditions,omitempty"`
	SalaryFrom     *float64   `json:"salary_from,omitempty"`
	SalaryTo       *float64   `json:"salary_to,omitempty"`
	SalaryCurrency *string    `json:"salary_currency,omitempty"`
	PublishedAt    *time.Time `json:"published_at,omitempty"`
	LanguageCodes  []string   `json:"language_codes"`
	Skills         []string   `json:"skills"`
	Tags           []string   `json:"tags,omitempty"`
}
