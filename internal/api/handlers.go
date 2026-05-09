package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"time"

	"hhru-parser/internal/storage/postgres"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"
)

type Handler struct {
	Store *postgres.Store
	Redis *redis.Client
	TTL   time.Duration
}

func (h *Handler) Routes() http.Handler {
	r := chi.NewRouter()
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: false,
		MaxAge:           300,
	}))
	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/languages", h.withCache(h.languages))
		r.Get("/trends/count", h.withCache(h.trendCount))
		r.Get("/trends/salary", h.withCache(h.trendSalary))
		r.Get("/skills/top", h.withCache(h.topSkills))
		r.Get("/vacancies", h.withCache(h.vacancies))
		r.Get("/vacancies/{id}", h.withCache(h.vacancy))
		r.Get("/vacancies/{source}/{externalID}", h.withCache(h.vacancyBySource))
	})
	return r
}

func (h *Handler) languages(w http.ResponseWriter, r *http.Request) {
	langs, err := h.Store.ListLanguages(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, langs)
}

func (h *Handler) trendCount(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	code := q.Get("language")
	from, to, ok := parseRange(q)
	if !ok || code == "" {
		http.Error(w, "language, from, to (YYYY-MM-DD) required", http.StatusBadRequest)
		return
	}
	pts, err := h.Store.TrendLanguageCounts(r.Context(), code, from, to)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, pts)
}

func (h *Handler) trendSalary(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	code := q.Get("language")
	from, to, ok := parseRange(q)
	if !ok || code == "" {
		http.Error(w, "language, from, to (YYYY-MM-DD) required", http.StatusBadRequest)
		return
	}
	pts, err := h.Store.TrendSalaryMedian(r.Context(), code, from, to)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, pts)
}

func (h *Handler) topSkills(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	code := q.Get("language")
	dateStr := q.Get("date")
	if code == "" || dateStr == "" {
		http.Error(w, "language and date required", http.StatusBadRequest)
		return
	}
	d, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		http.Error(w, "bad date", http.StatusBadRequest)
		return
	}
	items, err := h.Store.TopSkills(r.Context(), code, d, 30)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, items)
}

func (h *Handler) vacancies(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	lang := q.Get("language")
	from, to, ok := parseOptionalRange(q)
	if !ok {
		http.Error(w, "bad date, use YYYY-MM-DD", http.StatusBadRequest)
		return
	}
	rows, err := h.Store.ListVacancies(r.Context(), postgres.VacancyListFilter{
		Language: lang,
		Source:   q.Get("source"),
		From:     from,
		To:       to,
		Limit:    50,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, rows)
}

func (h *Handler) vacancy(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "bad vacancy id", http.StatusBadRequest)
		return
	}
	v, err := h.Store.GetVacancy(r.Context(), id)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "vacancy not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, v)
}

func (h *Handler) vacancyBySource(w http.ResponseWriter, r *http.Request) {
	source := chi.URLParam(r, "source")
	externalID := chi.URLParam(r, "externalID")
	if source == "" || externalID == "" {
		http.Error(w, "source and external id required", http.StatusBadRequest)
		return
	}
	v, err := h.Store.GetVacancyBySourceExternalID(r.Context(), source, externalID)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "vacancy not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, v)
}

func (h *Handler) withCache(next http.HandlerFunc) http.HandlerFunc {
	if h.Redis == nil || h.TTL <= 0 {
		return next
	}
	return func(w http.ResponseWriter, r *http.Request) {
		key := "cache:http:" + r.URL.Path + "?" + r.URL.RawQuery
		ctx := r.Context()
		val, err := h.Redis.Get(ctx, key).Bytes()
		if err == nil && len(val) > 0 {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(val)
			return
		}
		rec := httptest.NewRecorder()
		next(rec, r)
		for k, vv := range rec.Header() {
			w.Header()[k] = vv
		}
		w.WriteHeader(rec.Code)
		_, _ = w.Write(rec.Body.Bytes())
		if rec.Code == http.StatusOK && rec.Body.Len() > 0 {
			_ = h.Redis.Set(ctx, key, rec.Body.Bytes(), h.TTL).Err()
		}
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(true)
	_ = enc.Encode(v)
}

func parseRange(q interface{ Get(string) string }) (time.Time, time.Time, bool) {
	fromS := q.Get("from")
	toS := q.Get("to")
	if fromS == "" || toS == "" {
		return time.Time{}, time.Time{}, false
	}
	from, err1 := time.Parse("2006-01-02", fromS)
	to, err2 := time.Parse("2006-01-02", toS)
	if err1 != nil || err2 != nil {
		return time.Time{}, time.Time{}, false
	}
	return from.UTC(), to.UTC(), true
}

func parseOptionalRange(q interface{ Get(string) string }) (*time.Time, *time.Time, bool) {
	var from *time.Time
	var to *time.Time
	if fromS := q.Get("from"); fromS != "" {
		d, err := time.Parse("2006-01-02", fromS)
		if err != nil {
			return nil, nil, false
		}
		dd := d.UTC()
		from = &dd
	}
	if toS := q.Get("to"); toS != "" {
		d, err := time.Parse("2006-01-02", toS)
		if err != nil {
			return nil, nil, false
		}
		dd := d.UTC()
		to = &dd
	}
	return from, to, true
}
