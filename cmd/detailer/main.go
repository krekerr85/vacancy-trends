package main

import (
	"context"
	"os/signal"
	"syscall"

	"hhru-parser/internal/config"
	"hhru-parser/internal/detailer"
	"hhru-parser/internal/hhclient"
	"hhru-parser/internal/logger"
	"hhru-parser/internal/metrics"
	"hhru-parser/internal/queue/rabbit"
	"hhru-parser/internal/server"
	"hhru-parser/internal/storage/postgres"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/redis/go-redis/v9"
)

func main() {
	log := logger.New("detailer")
	cfg, err := config.Load("")
	if err != nil {
		log.Fatal().Err(err).Msg("config")
	}
	if cfg.RabbitURL == "" {
		log.Fatal().Msg("RABBITMQ_URL required")
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	store, err := postgres.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal().Err(err).Msg("postgres")
	}
	defer store.Close()

	opt, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		log.Fatal().Err(err).Msg("redis url")
	}
	rdb := redis.NewClient(opt)
	defer func() { _ = rdb.Close() }()

	hhc := hhclient.New(cfg.HHUserAgent,
		hhclient.WithRedisLimiter(rdb, "hh:rl", cfg.HHRateLimitQPS, cfg.HHRateLimitBurst),
		hhclient.WithApplicationOAuth(cfg.HHAccessToken, cfg.OAuthHHClientID(), cfg.OAuthHHClientSecret()),
	)

	rcli, err := rabbit.Connect(ctx, rabbit.Config{
		URL:      cfg.RabbitURL,
		Exchange: cfg.ExchangeDetails,
		Queue:    cfg.QueueDetails,
		QueueDLQ: cfg.QueueDetailsDLQ,
		Prefetch: 10,
	})
	if err != nil {
		log.Fatal().Err(err).Msg("rabbit")
	}
	defer rcli.Close()

	mctx, mcancel := context.WithCancel(ctx)
	defer mcancel()
	go func() {
		_ = server.Metrics(mctx, ":9093")
	}()

	svc := detailer.Service{HH: hhc, Store: store}

	err = rcli.Consume(ctx, func(c context.Context, d amqp.Delivery) error {
		metrics.QueueConsumed.WithLabelValues(cfg.QueueDetails).Inc()
		if err := svc.Handle(c, d.Body); err != nil {
			log.Error().Err(err).Str("msg_id", d.MessageId).Msg("handle")
			return err
		}
		return nil
	})
	if err != nil && err != context.Canceled {
		log.Fatal().Err(err).Msg("consume")
	}
}
