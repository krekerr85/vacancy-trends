package detailer

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"hhru-parser/internal/domain"
	"hhru-parser/internal/hhclient"
	"hhru-parser/internal/metrics"
	"hhru-parser/internal/parse/timeparse"
	"hhru-parser/internal/storage/postgres"
)

type MessageDetail struct {
	VacancyID  string `json:"vacancy_id"`
	LanguageID int32  `json:"language_id"`
}

type Service struct {
	HH    *hhclient.Client
	Store *postgres.Store
}

func (s *Service) Handle(ctx context.Context, body []byte) error {
	var m MessageDetail
	if err := json.Unmarshal(body, &m); err != nil {
		return err
	}
	idStr := strings.TrimSpace(m.VacancyID)
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return err
	}
	detail, raw, err := s.HH.GetVacancy(ctx, idStr)
	if err != nil {
		return err
	}
	var employerName, employerURL string
	if len(detail.Employer) > 0 {
		var em struct {
			Name string `json:"name"`
			URL  string `json:"alternate_url"`
		}
		_ = json.Unmarshal(detail.Employer, &em)
		employerName = em.Name
		employerURL = em.URL
	}
	if eid, ok := hhclient.EmployerID(detail.Employer); ok && employerName != "" {
		_ = s.Store.UpsertEmployer(ctx, eid, employerName, employerURL, false)
	}
	var eidPtr *int64
	if eid, ok := hhclient.EmployerID(detail.Employer); ok {
		eidPtr = &eid
	}
	var areaPtr *int
	if aid, ok := hhclient.AreaID(detail.Area); ok {
		areaPtr = &aid
	}
	sal := hhclient.ParseSalary(detail.Salary)
	var sf, st *float64
	var scur string
	var sg *bool
	if sal != nil {
		sf, st, scur, sg = sal.From, sal.To, sal.Currency, sal.Gross
	}
	var pub, created *time.Time
	if t, ok := timeparse.ParseHH(detail.PublishedAt); ok {
		pub = t
	}
	if t, ok := timeparse.ParseHH(detail.CreatedAt); ok {
		created = t
	}
	skills := make([]string, 0, len(detail.KeySkills))
	for _, ks := range detail.KeySkills {
		if ks.Name != "" {
			skills = append(skills, ks.Name)
		}
	}
	upsert := domain.VacancyUpsert{
		ID:          id,
		Name:        detail.Name,
		EmployerID:  eidPtr,
		AreaID:      areaPtr,
		Experience:  hhclient.ExperienceID(detail.Experience),
		Employment:  hhclient.EmploymentID(detail.Employment),
		Schedule:    hhclient.ScheduleID(detail.Schedule),
		SalaryFrom:  sf,
		SalaryTo:    st,
		SalaryCur:   scur,
		SalaryGross: sg,
		PublishedAt: pub,
		CreatedAt:   created,
		Archived:    detail.Archived,
		Raw:         raw,
		Skills:      skills,
		LanguageIDs: []int32{m.LanguageID},
	}
	if err := s.Store.UpsertVacancy(ctx, upsert); err != nil {
		return err
	}
	// snapshot salary in RUB if possible
	var rub *float64
	if sal != nil && (sf != nil || st != nil) {
		mid := 0.0
		if sf != nil && st != nil {
			mid = (*sf + *st) / 2
		} else if sf != nil {
			mid = *sf
		} else {
			mid = *st
		}
		cur := strings.ToUpper(sal.Currency)
		if cur == "RUR" || cur == "RUB" {
			rub = &mid
		} else if cur != "" {
			if rate, err := s.Store.GetCurrencyRate(ctx, time.Now().UTC(), cur); err == nil && rate > 0 {
				v := mid * rate
				rub = &v
			}
		}
	}
	snapDay := time.Now().UTC().Truncate(24 * time.Hour)
	status := "active"
	if detail.Archived {
		status = "archived"
	}
	_ = s.Store.InsertSnapshot(ctx, id, snapDay, status, rub)
	langCode := strconv.FormatInt(int64(m.LanguageID), 10)
	metrics.VacanciesDetailed.WithLabelValues(langCode).Inc()
	return nil
}
