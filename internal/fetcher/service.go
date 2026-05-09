package fetcher

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"hhru-parser/internal/domain"
	"hhru-parser/internal/hhclient"
	"hhru-parser/internal/metrics"
	"hhru-parser/internal/queue/rabbit"

	"github.com/redis/go-redis/v9"
)

type MessageDetail struct {
	VacancyID  string `json:"vacancy_id"`
	LanguageID int32  `json:"language_id"`
}

type Service struct {
	HH       *hhclient.Client
	Rabbit   *rabbit.Client
	RDB      *redis.Client
	Areas    []string
	Role     string
	RedisTTL time.Duration
}

func (s *Service) RunDay(ctx context.Context, day time.Time, langs []domain.Language) error {
	start := day.UTC().Truncate(24 * time.Hour)
	end := start.Add(24 * time.Hour)
	for _, lang := range langs {
		for _, area := range s.Areas {
			if err := s.splitAndFetch(ctx, lang, area, s.Role, start, end); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Service) splitAndFetch(ctx context.Context, lang domain.Language, area, role string, from, to time.Time) error {
	resp, err := s.HH.SearchVacancies(ctx, hhclient.SearchParams{
		Text:             lang.SearchQuery,
		Area:             area,
		ProfessionalRole: role,
		SearchField:      "name",
		DateFrom:         from,
		DateTo:           to,
		Page:             0,
		PerPage:          100,
	})
	if err != nil {
		return err
	}
	if resp.Found > 2000 && to.Sub(from) > time.Hour {
		mid := from.Add(to.Sub(from) / 2)
		if err := s.splitAndFetch(ctx, lang, area, role, from, mid); err != nil {
			return err
		}
		return s.splitAndFetch(ctx, lang, area, role, mid, to)
	}
	pages := resp.Pages
	if pages == 0 && len(resp.Items) > 0 {
		pages = 1
	}
	if pages > 20 {
		pages = 20
	}
	for p := 0; p < pages; p++ {
		var pageResp *hhclient.VacancySearchResponse
		if p == 0 {
			pageResp = resp
		} else {
			pageResp, err = s.HH.SearchVacancies(ctx, hhclient.SearchParams{
				Text:             lang.SearchQuery,
				Area:             area,
				ProfessionalRole: role,
				SearchField:      "name",
				DateFrom:         from,
				DateTo:           to,
				Page:             p,
				PerPage:          100,
			})
			if err != nil {
				return err
			}
		}
		for _, it := range pageResp.Items {
			id := it.IDString()
			if id == "" {
				continue
			}
			metrics.VacanciesFetched.WithLabelValues(lang.Code).Inc()
			key := fmt.Sprintf("hh:queued:%s:%d", id, lang.ID)
			ok, err := s.RDB.SetNX(ctx, key, "1", s.RedisTTL).Result()
			if err != nil {
				return err
			}
			if !ok {
				continue
			}
			body, err := json.Marshal(MessageDetail{VacancyID: id, LanguageID: lang.ID})
			if err != nil {
				return err
			}
			msgID := fmt.Sprintf("%s-%d", id, lang.ID)
			if err := s.Rabbit.Publish(ctx, s.Rabbit.QueueName(), body, msgID); err != nil {
				return err
			}
			metrics.QueuePublished.WithLabelValues(s.Rabbit.ExchangeName(), s.Rabbit.QueueName()).Inc()
		}
	}
	return nil
}

// ParseAreas splits comma-separated area ids.
func ParseAreas(s string) []string {
	parts := strings.Split(s, ",")
	var out []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		return []string{"113"}
	}
	return out
}

func ParseRole(s string) string {
	if s == "" {
		return "96"
	}
	return s
}
