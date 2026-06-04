package main

import (
	"context"
	"flag"
	"os/signal"
	"strings"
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
	fromFlag := flag.String("from", "", "UTC first day YYYY-MM-DD (inclusive; use with -to, not with -day)")
	toFlag := flag.String("to", "", "UTC last day YYYY-MM-DD (inclusive; use with -from)")
	daysFlag := flag.Int("days", 0, "rebuild daily_* for last N UTC days through today (e.g. 30 after backfill)")
	flag.Parse()
	log := logger.New("aggregator")
	cfg, err := config.Load("")
	if err != nil {
		log.Fatal().Err(err).Msg("config")
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	var statDays []time.Time
	switch {
	case *daysFlag > 0:
		if *fromFlag != "" || *toFlag != "" || *dayFlag != "" {
			log.Fatal().Msg("-days cannot be combined with -from/-to or -day")
		}
		to := time.Now().UTC().Truncate(24 * time.Hour)
		from := to.AddDate(0, 0, -(*daysFlag - 1))
		for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
			statDays = append(statDays, d)
		}
	case (*fromFlag != "") != (*toFlag != ""):
		log.Fatal().Msg("-from and -to must be used together")
	case *fromFlag != "":
		if *dayFlag != "" {
			log.Fatal().Msg("-from/-to cannot be combined with -day")
		}
		from, err := time.Parse("2006-01-02", strings.TrimSpace(*fromFlag))
		if err != nil {
			log.Fatal().Err(err).Msg("parse -from")
		}
		to, err := time.Parse("2006-01-02", strings.TrimSpace(*toFlag))
		if err != nil {
			log.Fatal().Err(err).Msg("parse -to")
		}
		from, to = from.UTC(), to.UTC()
		if to.Before(from) {
			log.Fatal().Msg("-to is before -from")
		}
		for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
			statDays = append(statDays, d)
		}
	case *dayFlag != "":
		d, err := time.Parse("2006-01-02", *dayFlag)
		if err != nil {
			log.Fatal().Err(err).Msg("parse day")
		}
		statDays = []time.Time{d.UTC()}
	default:
		statDays = []time.Time{time.Now().UTC().Truncate(24 * time.Hour)}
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

	for i, day := range statDays {
		if err := cbr.FetchDailyRates(ctx, day, store); err != nil {
			log.Warn().Err(err).Time("day", day).Msg("cbr rates (continuing)")
		}
		if err := store.RebuildDailyStats(ctx, day); err != nil {
			log.Fatal().Err(err).Time("day", day).Msg("rebuild stats")
		}
		log.Info().
			Time("day", day).
			Int("day_index", i+1).
			Int("day_count", len(statDays)).
			Msg("aggregator day done")
	}
}
