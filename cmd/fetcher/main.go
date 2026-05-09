package main

import (
	"context"
	"flag"
	"os/signal"
	"syscall"
	"time"

	"hhru-parser/internal/config"
	"hhru-parser/internal/fetcher"
	"hhru-parser/internal/logger"
	"hhru-parser/internal/server"
	"hhru-parser/internal/sources"
	"hhru-parser/internal/sources/arbeitnow"
	"hhru-parser/internal/sources/habr"
	"hhru-parser/internal/sources/jooble"
	"hhru-parser/internal/sources/remoteok"
	"hhru-parser/internal/sources/superjob"
	"hhru-parser/internal/storage/postgres"

	"github.com/redis/go-redis/v9"
)

func main() {
	dayFlag := flag.String("day", "", "UTC date YYYY-MM-DD (default: yesterday)")
	todayFlag := flag.Bool("today", false, "use today's UTC calendar day (for hourly / frequent runs)")
	flag.Parse()
	log := logger.New("fetcher")
	cfg, err := config.Load("")
	if err != nil {
		log.Fatal().Err(err).Msg("config")
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	var day time.Time
	switch {
	case *todayFlag && *dayFlag != "":
		log.Fatal().Msg("use either -today or -day, not both")
	case *todayFlag:
		day = time.Now().UTC().Truncate(24 * time.Hour)
	case *dayFlag != "":
		d, err := time.Parse("2006-01-02", *dayFlag)
		if err != nil {
			log.Fatal().Err(err).Msg("parse day")
		}
		day = d.UTC()
	default:
		day = time.Now().UTC().Add(-24 * time.Hour).Truncate(24 * time.Hour)
	}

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

	mctx, mcancel := context.WithCancel(ctx)
	defer mcancel()
	go func() {
		_ = server.Metrics(mctx, ":9092")
	}()

	langs, err := store.ListLanguages(ctx)
	if err != nil {
		log.Fatal().Err(err).Msg("languages")
	}
	srcs := buildSources(cfg.FetcherSources, cfg.SuperJobAPIKey, cfg.JoobleAPIKey, cfg.HHUserAgent)
	if len(srcs) == 0 {
		log.Fatal().Msg("no enabled sources; set FETCHER_SOURCES and corresponding API keys")
	}
	area := "Москва"
	areas := fetcher.ParseAreas(cfg.FetcherAreas)
	if len(areas) > 0 && areas[0] != "113" {
		area = areas[0]
	}
	svc := fetcher.SourcesService{
		Sources:  srcs,
		Store:    store,
		RDB:      rdb,
		Area:     area,
		RedisTTL: 48 * time.Hour,
		MaxPages: 5,
	}
	log.Info().Time("day", day).Int("languages", len(langs)).Int("sources", len(srcs)).Msg("fetch start")
	if err := svc.RunDay(ctx, day, langs); err != nil {
		log.Fatal().Err(err).Msg("fetch")
	}
	log.Info().Msg("fetch done")
}

func buildSources(list, superJobKey, joobleKey, userAgent string) []sources.Source {
	var out []sources.Source
	for _, name := range fetcher.ParseSources(list) {
		switch name {
		case "habr", "habr-career", "habr_career":
			out = append(out, habr.New())
		case "remoteok":
			out = append(out, remoteok.New(userAgent))
		case "arbeitnow":
			out = append(out, arbeitnow.New(userAgent))
		case "superjob":
			if superJobKey != "" {
				out = append(out, superjob.New(superJobKey))
			}
		case "jooble":
			if joobleKey != "" {
				out = append(out, jooble.New(joobleKey))
			}
		}
	}
	return out
}
