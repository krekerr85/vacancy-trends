package main

import (
	"context"
	"flag"
	"fmt"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"hhru-parser/internal/config"
	"hhru-parser/internal/fetcher"
	"hhru-parser/internal/logger"
	"hhru-parser/internal/server"
	"hhru-parser/internal/sources"
	"hhru-parser/internal/sources/arbeitnow"
	"hhru-parser/internal/sources/habr"
	"hhru-parser/internal/sources/hh"
	"hhru-parser/internal/sources/jooble"
	"hhru-parser/internal/sources/remoteok"
	"hhru-parser/internal/sources/superjob"
	"hhru-parser/internal/storage/postgres"

	"github.com/redis/go-redis/v9"
)

func main() {
	dayFlag := flag.String("day", "", "UTC date YYYY-MM-DD (default: yesterday)")
	todayFlag := flag.Bool("today", false, "use today's UTC calendar day (for hourly / frequent runs)")
	fromFlag := flag.String("from", "", "UTC first day YYYY-MM-DD (inclusive backfill; use with -to, not with -day/-today)")
	toFlag := flag.String("to", "", "UTC last day YYYY-MM-DD (inclusive backfill; use with -from)")
	daysFlag := flag.Int("days", 0, "backfill last N UTC calendar days inclusive through today (e.g. 30 for one month; not with -today/-day/-from/-to)")
	flag.Parse()

	cfg, err := config.Load("")
	if err != nil {
		l := logger.New("fetcher")
		l.Fatal().Err(err).Msg("config")
	}

	log, closeLog, err := logger.NewFetcher("fetcher", cfg.FetcherLogFile)
	if err != nil {
		l := logger.New("fetcher")
		l.Fatal().Err(err).Str("path", cfg.FetcherLogFile).Msg("open fetcher log file")
	}
	defer closeLog()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	var days []time.Time
	var rangeBackfill bool
	switch {
	case *daysFlag > 0:
		if *fromFlag != "" || *toFlag != "" || *todayFlag || *dayFlag != "" {
			log.Fatal().Msg("-days cannot be combined with -from/-to, -today, or -day")
		}
		rangeBackfill = true
		to := time.Now().UTC().Truncate(24 * time.Hour)
		from := to.AddDate(0, 0, -(*daysFlag - 1))
		for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
			days = append(days, d)
		}
	case (*fromFlag != "") != (*toFlag != ""):
		log.Fatal().Msg("-from and -to must be used together")
	case *fromFlag != "":
		if *todayFlag || *dayFlag != "" {
			log.Fatal().Msg("-from/-to cannot be combined with -today or -day")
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
		rangeBackfill = true
		for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
			days = append(days, d)
		}
	case *todayFlag && *dayFlag != "":
		log.Fatal().Msg("use either -today or -day, not both")
	case *todayFlag:
		days = []time.Time{time.Now().UTC().Truncate(24 * time.Hour)}
	case *dayFlag != "":
		d, err := time.Parse("2006-01-02", *dayFlag)
		if err != nil {
			log.Fatal().Err(err).Msg("parse day")
		}
		days = []time.Time{d.UTC()}
	default:
		days = []time.Time{time.Now().UTC().Add(-24 * time.Hour).Truncate(24 * time.Hour)}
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
	srcs := buildSources(cfg, rdb)
	if len(srcs) == 0 {
		log.Fatal().Msg("no enabled sources; set FETCHER_SOURCES and corresponding API keys")
	}
	srcNames := make([]string, len(srcs))
	for i, s := range srcs {
		srcNames[i] = s.Name()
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
		MaxPages: cfg.FetcherMaxPages,
		Log:      log,
	}
	if svc.MaxPages <= 0 {
		svc.MaxPages = 5
	}
	svc.SkipSeenDedupe = rangeBackfill
	// -today only loads today's publications; archiving would mark the whole catalog stale.
	svc.SkipArchive = rangeBackfill || *todayFlag

	var totalFetched int
	var totalArchived int64
	var lastReport *fetcher.RunReport
	for i, day := range days {
		now := time.Now().UTC()
		runID := fmt.Sprintf("%s-%09d", now.Format("20060102150405"), now.UnixNano()%1000000000)
		if len(days) > 1 {
			runID = fmt.Sprintf("%s-%s-%d", now.Format("20060102150405"), day.Format("2006-01-02"), i)
		}

		log.Info().
			Str("event", "fetcher_run_start").
			Str("run_id", runID).
			Time("day_utc", day).
			Int("day_index", i+1).
			Int("day_count", len(days)).
			Bool("range_backfill", rangeBackfill).
			Strs("sources", srcNames).
			Int("language_count", len(langs)).
			Str("area", area).
			Msg("fetch start")

		report, err := svc.RunDay(ctx, day, langs, runID)
		if err != nil {
			log.Fatal().Err(err).Str("run_id", runID).Msg("fetch failed")
		}
		lastReport = report
		for _, st := range report.Sources {
			totalFetched += st.TotalFetched()
			totalArchived += st.Archived
		}
	}

	if lastReport == nil {
		log.Fatal().Msg("internal: no fetch days")
	}

	log.Info().
		Str("event", "fetcher_run_complete").
		Str("run_id", lastReport.RunID).
		Str("day_utc", lastReport.DayUTC).
		Str("duration", lastReport.Duration).
		Int("vacancies_upserted_total", totalFetched).
		Int64("vacancies_archived_total", totalArchived).
		Interface("by_source", lastReport.Sources).
		Msg("fetch done")
}

func buildSources(cfg *config.Config, rdb *redis.Client) []sources.Source {
	var out []sources.Source
	for _, name := range fetcher.ParseSources(cfg.FetcherSources) {
		switch name {
		case "habr", "habr-career", "habr_career":
			out = append(out, habr.New())
		case "remoteok":
			out = append(out, remoteok.New(cfg.HHUserAgent))
		case "arbeitnow":
			out = append(out, arbeitnow.New(cfg.HHUserAgent))
		case "superjob":
			if cfg.SuperJobAPIKey != "" {
				out = append(out, superjob.New(cfg.SuperJobAPIKey))
			}
		case "jooble":
			if cfg.JoobleAPIKey != "" {
				out = append(out, jooble.New(cfg.JoobleAPIKey))
			}
		case "hh", "headhunter", "hh.ru":
			if cfg.HHAccessToken != "" || (cfg.OAuthHHClientID() != "" && cfg.OAuthHHClientSecret() != "") {
				out = append(out, hh.New(cfg, rdb))
			}
		}
	}
	return out
}
