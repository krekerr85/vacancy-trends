// Command vacancywipe deletes all rows from vacancies (CASCADE to vacancy_languages, vacancy_skills, vacancy_snapshots).
// Daily stats tables (daily_*) are left as-is; run cmd/aggregator after a fresh fetch if you need charts aligned.
package main

import (
	"context"
	"flag"
	"os/signal"
	"syscall"

	"hhru-parser/internal/config"
	"hhru-parser/internal/logger"
	"hhru-parser/internal/storage/postgres"
)

func main() {
	confirm := flag.Bool("confirm", false, "required; refuse to run without it")
	flag.Parse()
	log := logger.New("vacancywipe")
	if !*confirm {
		log.Fatal().Msg("refusing to wipe: pass -confirm")
	}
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

	if err := store.TruncateAllVacancies(ctx); err != nil {
		log.Fatal().Err(err).Msg("truncate")
	}
	log.Info().Msg("vacancies truncated (RESTART IDENTITY CASCADE)")
}
