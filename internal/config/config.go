package config

import (
	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	DatabaseURL string `envconfig:"DATABASE_URL" required:"true"`
	RedisURL    string `envconfig:"REDIS_URL" default:"redis://localhost:6379/0"`
	RabbitURL   string `envconfig:"RABBITMQ_URL"`
	HHUserAgent string `envconfig:"HH_USER_AGENT" required:"true"`

	HTTPAddr    string `envconfig:"HTTP_ADDR" default:":8080"`
	MetricsAddr string `envconfig:"METRICS_ADDR" default:":9091"`

	// Fetcher
	FetcherAreas            string  `envconfig:"FETCHER_AREAS" default:"113"`            // Russia default area id
	FetcherProfessionalRole string  `envconfig:"FETCHER_PROFESSIONAL_ROLE" default:"96"` // Developer
	FetcherSources          string  `envconfig:"FETCHER_SOURCES" default:"habr,remoteok,arbeitnow,superjob,jooble"`
	HHRateLimitQPS          float64 `envconfig:"HH_RATE_LIMIT_QPS" default:"5"`
	HHRateLimitBurst        int     `envconfig:"HH_RATE_LIMIT_BURST" default:"10"`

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
