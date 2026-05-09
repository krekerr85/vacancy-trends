package main

import (
	"context"
	"errors"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"hhru-parser/internal/api"
	"hhru-parser/internal/config"
	"hhru-parser/internal/logger"
	"hhru-parser/internal/storage/postgres"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/redis/go-redis/v9"
)

func main() {
	log := logger.New("api")
	cfg, err := config.Load("")
	if err != nil {
		log.Fatal().Err(err).Msg("config")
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

	h := &api.Handler{Store: store, Redis: rdb, TTL: 5 * time.Minute}
	mux := http.NewServeMux()
	mux.Handle("/", h.Routes())
	mux.Handle("/metrics", promhttp.Handler())

	addrAPI := cfg.HTTPAddr
	srv := &http.Server{Addr: addrAPI, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		shctx, c := context.WithTimeout(context.Background(), 5*time.Second)
		defer c()
		_ = srv.Shutdown(shctx)
	}()
	log.Info().Str("addr", addrAPI).Msg("api listening")
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal().Err(err).Msg("listen")
	}
}
