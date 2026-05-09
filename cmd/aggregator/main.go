package main

import (
	"context"
	"flag"
	"os/signal"
	"syscall"
	"time"

	"hhru-parser/internal/cbr"
	"hhru-parser/internal/config"
	"hhru-parser/internal/logger"
	"hhru-parser/internal/server"
	"hhru-parser/internal/storage/postgres"
)

func main() {
	dayFlag := flag.String("day", "", "UTC date YYYY-MM-DD for aggregates (default: today)")
	flag.Parse()
	log := logger.New("aggregator")
	cfg, err := config.Load("")
	if err != nil {
		log.Fatal().Err(err).Msg("config")
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	day := time.Now().UTC().Truncate(24 * time.Hour)
	if *dayFlag != "" {
		d, err := time.Parse("2006-01-02", *dayFlag)
		if err != nil {
			log.Fatal().Err(err).Msg("parse day")
		}
		day = d.UTC()
	}

	store, err := postgres.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal().Err(err).Msg("postgres")
	}
	defer store.Close()

	mctx, mcancel := context.WithCancel(ctx)
	defer mcancel()
	go func() {
		_ = server.Metrics(mctx, ":9094")
	}()

	if err := cbr.FetchDailyRates(ctx, day, store); err != nil {
		log.Warn().Err(err).Msg("cbr rates (continuing)")
	}
	if err := store.RebuildDailyStats(ctx, day); err != nil {
		log.Fatal().Err(err).Msg("rebuild stats")
	}
	log.Info().Time("day", day).Msg("aggregator done")
}
