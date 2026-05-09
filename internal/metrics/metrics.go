package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	HHRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "hh_requests_total",
			Help: "Total HTTP requests to hh.ru API by status class",
		},
		[]string{"method", "path", "status"},
	)
	HHRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "hh_request_duration_seconds",
			Help:    "Duration of hh.ru API requests",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path"},
	)
	VacanciesFetched = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "vacancies_fetched_total",
			Help: "Vacancy IDs discovered by fetcher",
		},
		[]string{"language"},
	)
	VacanciesArchivedByFetcher = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "vacancies_archived_by_fetcher_total",
			Help: "Vacancies marked archived after disappearing from fetcher search results",
		},
		[]string{"source"},
	)
	VacanciesDetailed = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "vacancies_detailed_total",
			Help: "Vacancies stored by detailer",
		},
		[]string{"language"},
	)
	QueuePublished = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "rabbit_messages_published_total",
			Help: "Messages published to RabbitMQ",
		},
		[]string{"exchange", "routing_key"},
	)
	QueueConsumed = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "rabbit_messages_consumed_total",
			Help: "Messages consumed from RabbitMQ",
		},
		[]string{"queue"},
	)
)
