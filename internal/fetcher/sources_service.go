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
)

type SourcesService struct {
	Sources  []sources.Source
	Store    *postgres.Store
	RDB      *redis.Client
	Area     string
	RedisTTL time.Duration
	MaxPages int
}

func (s *SourcesService) RunDay(ctx context.Context, day time.Time, langs []domain.Language) error {
	if s.MaxPages <= 0 {
		s.MaxPages = 5
	}
	start := day.UTC().Truncate(24 * time.Hour)
	end := start.Add(24 * time.Hour)
	runStarted := time.Now().UTC().Truncate(time.Second)
	for _, src := range s.Sources {
		for _, lang := range langs {
			if err := s.fetchLanguage(ctx, src, lang, start, end, runStarted); err != nil {
				return err
			}
		}
		n, err := s.Store.ArchiveVacanciesNotSeenInFetcherRun(ctx, src.Name(), runStarted)
		if err != nil {
			return fmt.Errorf("%s: archive missing vacancies: %w", src.Name(), err)
		}
		if n > 0 {
			metrics.VacanciesArchivedByFetcher.WithLabelValues(src.Name()).Add(float64(n))
		}
	}
	return nil
}

func (s *SourcesService) fetchLanguage(ctx context.Context, src sources.Source, lang domain.Language, from, to time.Time, runStarted time.Time) error {
	page := 1
	if src.Name() == "superjob" {
		page = 0
	}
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
			return fmt.Errorf("%s %s: %w", src.Name(), lang.Code, err)
		}
		for _, v := range res.Vacancies {
			if strings.TrimSpace(v.ExternalID) == "" || strings.TrimSpace(v.Title) == "" {
				continue
			}
			key := fmt.Sprintf("src:seen:%s:%s:%d", v.Source, v.ExternalID, lang.ID)
			if s.RDB != nil {
				_, err := s.RDB.SetNX(ctx, key, "1", s.RedisTTL).Result()
				if err != nil {
					return err
				}
			}
			if err := s.Store.UpsertVacancy(ctx, toUpsert(v, lang.ID, runStarted)); err != nil {
				return err
			}
			_ = s.Store.InsertSnapshot(ctx, sources.StableID(v.Source, v.ExternalID), time.Now().UTC().Truncate(24*time.Hour), "active", salaryMid(v))
			metrics.VacanciesFetched.WithLabelValues(lang.Code).Inc()
		}
		if !res.HasMore {
			break
		}
		page = res.NextPage
	}
	return nil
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
