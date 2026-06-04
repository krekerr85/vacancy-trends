// Command hhdetails loads full vacancy text from api.hh.ru for rows already stored without description.
package main

import (
	"context"
	"flag"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"hhru-parser/internal/config"
	"hhru-parser/internal/hhclient"
	"hhru-parser/internal/logger"
	"hhru-parser/internal/sources"
	"hhru-parser/internal/storage/postgres"

	"github.com/redis/go-redis/v9"
)

func main() {
	limit := flag.Int("limit", 0, "max vacancies to process (0 = all)")
	redo := flag.Bool("redo", false, "reformat all hh vacancies (not only empty description)")
	flag.Parse()

	log := logger.New("hhdetails")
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

	opts := []hhclient.Option{
		hhclient.WithApplicationOAuth(cfg.HHAccessToken, cfg.OAuthHHClientID(), cfg.OAuthHHClientSecret()),
		hhclient.WithRedisLimiter(rdb, "hh:hhdetails:rl", cfg.HHRateLimitQPS, cfg.HHRateLimitBurst),
	}
	api := hhclient.New(cfg.HHUserAgent, opts...)

	refs, err := store.ListHHVacanciesForDetails(ctx, !*redo)
	if err != nil {
		log.Fatal().Err(err).Msg("list vacancies")
	}
	if *limit > 0 && len(refs) > *limit {
		refs = refs[:*limit]
	}
	log.Info().Int("count", len(refs)).Bool("missing_only", !*redo).Msg("hh vacancies to refresh")

	var ok, fail, skip int
	started := time.Now()
	for i, ref := range refs {
		if ctx.Err() != nil {
			break
		}
		extID := strings.TrimSpace(ref.ExternalID)
		if extID == "" {
			skip++
			continue
		}
		det, _, err := api.GetVacancy(ctx, extID)
		if err != nil {
			fail++
			log.Warn().Err(err).Str("external_id", extID).Msg("get vacancy")
			continue
		}
		desc, cond := sources.ParseHHVacancyHTML(det.Description)
		if desc == "" && cond == "" {
			skip++
			continue
		}
		exp, emp, sched := hhclient.VacancyMetaIDs(det)
		if err := store.UpdateVacancyHHDetail(ctx, ref.ID, desc, cond, exp, emp, sched); err != nil {
			fail++
			log.Warn().Err(err).Int64("id", ref.ID).Msg("update description")
			continue
		}
		ok++
		if (i+1)%50 == 0 || i+1 == len(refs) {
			log.Info().
				Int("done", i+1).
				Int("total", len(refs)).
				Int("updated", ok).
				Int("failed", fail).
				Int("skipped", skip).
				Str("elapsed", time.Since(started).Round(time.Second).String()).
				Msg("progress")
		}
	}
	log.Info().
		Int("updated", ok).
		Int("failed", fail).
		Int("skipped", skip).
		Str("elapsed", time.Since(started).Round(time.Second).String()).
		Msg("hhdetails done")
}
