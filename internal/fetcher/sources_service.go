package fetcher

import (
	"context"
	"fmt"
	"strings"
	"time"

	"hhru-parser/internal/domain"
	"hhru-parser/internal/metrics"
	"hhru-parser/internal/sources"
	"hhru-parser/internal/storage/postgres"

	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
)

type SourcesService struct {
	Sources  []sources.Source
	Store    *postgres.Store
	RDB      *redis.Client
	Area     string
	RedisTTL time.Duration
	MaxPages int
	// SkipSeenDedupe disables Redis SetNX dedupe for (source,external_id,lang); required for multi-day -from/-to runs.
	SkipSeenDedupe bool
	// SkipArchive skips ArchiveVacanciesNotSeenInFetcherRun (use for -from/-to backfill; run a normal day job after to close stale rows).
	SkipArchive bool
	Log         zerolog.Logger
}

func (s *SourcesService) RunDay(ctx context.Context, day time.Time, langs []domain.Language, runID string) (*RunReport, error) {
	started := time.Now().UTC()
	report := &RunReport{
		RunID:     runID,
		DayUTC:    day.UTC().Format("2006-01-02"),
		StartedAt: started,
	}
	if s.MaxPages <= 0 {
		s.MaxPages = 5
	}
	start := day.UTC().Truncate(24 * time.Hour)
	end := start.Add(24 * time.Hour)
	runStarted := started.Truncate(time.Second)

	for _, src := range s.Sources {
		stats := SourceRunStats{Name: src.Name(), FetchedByLang: make(map[string]int)}
		for _, lang := range langs {
			n, err := s.fetchLanguage(ctx, src, lang, start, end, runStarted)
			if err != nil {
				return report, err
			}
			stats.FetchedByLang[lang.Code] = n
		}
		if !s.SkipArchive {
			n, err := s.Store.ArchiveVacanciesNotSeenInFetcherRun(ctx, src.Name(), runStarted)
			if err != nil {
				return report, fmt.Errorf("%s: archive missing vacancies: %w", src.Name(), err)
			}
			stats.Archived = n
			if n > 0 {
				metrics.VacanciesArchivedByFetcher.WithLabelValues(src.Name()).Add(float64(n))
			}
		}
		report.Sources = append(report.Sources, stats)

		s.Log.Info().
			Str("event", "fetcher_source_complete").
			Str("run_id", runID).
			Str("source", src.Name()).
			Interface("fetched_by_language", stats.FetchedByLang).
			Int("total_fetched", sumFetched(stats.FetchedByLang)).
			Int64("archived", stats.Archived).
			Msg("fetcher source finished")
	}

	finished := time.Now().UTC()
	report.FinishedAt = finished
	report.Duration = finished.Sub(started).Round(time.Millisecond).String()
	return report, nil
}

func (s *SourcesService) fetchLanguage(ctx context.Context, src sources.Source, lang domain.Language, from, to time.Time, runStarted time.Time) (int, error) {
	page := 1
	if src.Name() == "superjob" {
		page = 0
	}
	var total int
	for i := 0; i < s.MaxPages; i++ {
		res, err := src.Search(ctx, sources.SearchQuery{
			Language: lang,
			Area:     s.Area,
			From:     from,
			To:       to,
			Page:     page,
			PerPage:  100,
		})
		if err != nil {
			return total, fmt.Errorf("%s %s: %w", src.Name(), lang.Code, err)
		}
		for _, v := range res.Vacancies {
			if strings.TrimSpace(v.ExternalID) == "" || strings.TrimSpace(v.Title) == "" {
				continue
			}
			key := fmt.Sprintf("src:seen:%s:%s:%d", v.Source, v.ExternalID, lang.ID)
			if s.RDB != nil && !s.SkipSeenDedupe {
				ok, err := s.RDB.SetNX(ctx, key, "1", s.RedisTTL).Result()
				if err != nil {
					return total, err
				}
				if !ok {
					// Still in search results — bump last_seen so archive pass does not close it.
					_ = s.Store.TouchVacancyLastSeenOpenFetch(ctx, sources.StableID(v.Source, v.ExternalID), runStarted)
					continue
				}
			}
			if err := s.Store.UpsertVacancy(ctx, toUpsert(v, lang.ID, runStarted)); err != nil {
				return total, err
			}
			total++
			_ = s.Store.InsertSnapshot(ctx, sources.StableID(v.Source, v.ExternalID), time.Now().UTC().Truncate(24*time.Hour), "active", salaryMid(v))
			metrics.VacanciesFetched.WithLabelValues(lang.Code).Inc()
		}
		if !res.HasMore {
			break
		}
		page = res.NextPage
	}
	return total, nil
}

func toUpsert(v sources.Vacancy, languageID int32, runStarted time.Time) domain.VacancyUpsert {
	raw := sources.RawOrObject(v.Raw)
	rs := runStarted.UTC().Truncate(time.Second)
	return domain.VacancyUpsert{
		ID:                  sources.StableID(v.Source, v.ExternalID),
		Source:              v.Source,
		ExternalID:          v.ExternalID,
		Name:                v.Title,
		URL:                 v.URL,
		CompanyName:         v.Company,
		Location:            v.Location,
		Description:         v.Description,
		Conditions:          v.Conditions,
		Experience:          v.Experience,
		Employment:          v.Employment,
		Schedule:            v.Schedule,
		SalaryFrom:          v.SalaryFrom,
		SalaryTo:            v.SalaryTo,
		SalaryCur:           strings.ToUpper(v.Currency),
		PublishedAt:         v.PublishedAt,
		Archived:            false,
		LastSeenOpenFetchAt: &rs,
		Raw:                 raw,
		Skills:              v.Skills,
		LanguageIDs:         []int32{languageID},
	}
}

func salaryMid(v sources.Vacancy) *float64 {
	if v.SalaryFrom == nil && v.SalaryTo == nil {
		return nil
	}
	var mid float64
	if v.SalaryFrom != nil && v.SalaryTo != nil {
		mid = (*v.SalaryFrom + *v.SalaryTo) / 2
	} else if v.SalaryFrom != nil {
		mid = *v.SalaryFrom
	} else {
		mid = *v.SalaryTo
	}
	return &mid
}

func ParseSources(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		p = strings.ToLower(strings.TrimSpace(p))
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
