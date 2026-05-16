package config

import (
	"strings"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	DatabaseURL string `envconfig:"DATABASE_URL" required:"true"`
	RedisURL    string `envconfig:"REDIS_URL" default:"redis://localhost:6379/0"`
	RabbitURL   string `envconfig:"RABBITMQ_URL"`
	HHUserAgent string `envconfig:"HH_USER_AGENT" required:"true"`

	// hh.ru OAuth (optional). CLIENT_ID / CLIENT_SECRET are common in .env; HH_* override.
	HHAccessToken  string `envconfig:"HH_ACCESS_TOKEN"`
	HHClientID     string `envconfig:"HH_CLIENT_ID"`
	HHClientSecret string `envconfig:"HH_CLIENT_SECRET"`
	ClientID       string `envconfig:"CLIENT_ID"`
	ClientSecret   string `envconfig:"CLIENT_SECRET"`

	HTTPAddr    string `envconfig:"HTTP_ADDR" default:":8080"`
	MetricsAddr string `envconfig:"METRICS_ADDR" default:":9091"`

	// Fetcher
	FetcherAreas            string `envconfig:"FETCHER_AREAS" default:"113"`            // Russia default area id
	FetcherProfessionalRole string `envconfig:"FETCHER_PROFESSIONAL_ROLE" default:"96"` // Developer (legacy hh queue / docs)
	FetcherSources          string `envconfig:"FETCHER_SOURCES" default:"habr,remoteok,arbeitnow,superjob,jooble"`
	// FetcherMaxPages: max search pages per source per language (≤100 rows each). Raise for backfills.
	FetcherMaxPages int `envconfig:"FETCHER_MAX_PAGES" default:"5"`
	// FetcherHHSkipDetail: when true, hh list-only (no GET /vacancies/{id}); descriptions stay empty. Default false = load description.
	FetcherHHSkipDetail bool `envconfig:"FETCHER_HH_SKIP_DETAIL" default:"false"`
	// FetcherHHProfessionalRole: hh.ru vacancy search only. Empty = omit professional_role (wider). Set e.g. "96" to narrow to developer role.
	FetcherHHProfessionalRole string `envconfig:"FETCHER_HH_PROFESSIONAL_ROLE"`
	// FetcherLogFile appends JSON log lines (same events as stdout). Empty string disables file (stdout only).
	FetcherLogFile   string  `envconfig:"FETCHER_LOG_FILE" default:"logs/fetcher.log"`
	HHRateLimitQPS   float64 `envconfig:"HH_RATE_LIMIT_QPS" default:"5"`
	HHRateLimitBurst int     `envconfig:"HH_RATE_LIMIT_BURST" default:"10"`

	SuperJobAPIKey string `envconfig:"SUPERJOB_API_KEY"`
	JoobleAPIKey   string `envconfig:"JOOBLE_API_KEY"`

	// Rabbit routing
	ExchangeDetails string `envconfig:"RABBIT_EXCHANGE_DETAILS" default:"hh.details"`
	QueueDetails    string `envconfig:"RABBIT_QUEUE_DETAILS" default:"vacancy.details"`
	QueueDetailsDLQ string `envconfig:"RABBIT_QUEUE_DETAILS_DLQ" default:"vacancy.details.dlq"`
}

func Load(prefix string) (*Config, error) {
	_ = godotenv.Load()
	var c Config
	if err := envconfig.Process(prefix, &c); err != nil {
		return nil, err
	}
	return &c, nil
}

// OAuthHHClientID returns HH_CLIENT_ID if set, otherwise CLIENT_ID.
func (c *Config) OAuthHHClientID() string {
	if s := strings.TrimSpace(c.HHClientID); s != "" {
		return s
	}
	return strings.TrimSpace(c.ClientID)
}

// OAuthHHClientSecret returns HH_CLIENT_SECRET if set, otherwise CLIENT_SECRET.
func (c *Config) OAuthHHClientSecret() string {
	if s := strings.TrimSpace(c.HHClientSecret); s != "" {
		return s
	}
	return strings.TrimSpace(c.ClientSecret)
}
