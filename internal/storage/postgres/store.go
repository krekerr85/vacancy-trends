package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"hhru-parser/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	pool *pgxpool.Pool
}

func New(ctx context.Context, databaseURL string) (*Store, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, err
	}
	p, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	return &Store{pool: p}, nil
}

func (s *Store) Close() {
	s.pool.Close()
}

func (s *Store) ListLanguages(ctx context.Context) ([]domain.Language, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, code, display_name, search_query FROM languages WHERE code <> 'typescript' ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Language
	for rows.Next() {
		var l domain.Language
		if err := rows.Scan(&l.ID, &l.Code, &l.DisplayName, &l.SearchQuery); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func (s *Store) UpsertEmployer(ctx context.Context, id int64, name, url string, trusted bool) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO employers (id, name, url, trusted) VALUES ($1, $2, $3, $4)
		ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, url = COALESCE(EXCLUDED.url, employers.url), trusted = EXCLUDED.trusted`,
		id, name, nullStr(url), trusted)
	return err
}

func nullStr(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func (s *Store) UpsertVacancy(ctx context.Context, v domain.VacancyUpsert) error {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var raw any = v.Raw
	if len(v.Raw) == 0 {
		raw = []byte("{}")
	}
	var lastSeen any
	if v.LastSeenOpenFetchAt != nil {
		lastSeen = *v.LastSeenOpenFetchAt
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO vacancies (
			id, source, external_id, name, employer_id, area_id, experience, employment, schedule,
			salary_from, salary_to, salary_currency, salary_gross,
			published_at, created_at, archived, raw, url, company_name, location, description, conditions,
			last_seen_open_fetch_at, fetched_at, updated_at
		) VALUES (
			$1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17::jsonb,$18,$19,$20,$21,$22,$23, now(), now()
		)
		ON CONFLICT (id) DO UPDATE SET
			source = EXCLUDED.source,
			external_id = EXCLUDED.external_id,
			name = EXCLUDED.name,
			url = EXCLUDED.url,
			company_name = EXCLUDED.company_name,
			location = EXCLUDED.location,
			description = EXCLUDED.description,
			conditions = EXCLUDED.conditions,
			employer_id = EXCLUDED.employer_id,
			area_id = EXCLUDED.area_id,
			experience = EXCLUDED.experience,
			employment = EXCLUDED.employment,
			schedule = EXCLUDED.schedule,
			salary_from = EXCLUDED.salary_from,
			salary_to = EXCLUDED.salary_to,
			salary_currency = EXCLUDED.salary_currency,
			salary_gross = EXCLUDED.salary_gross,
			published_at = EXCLUDED.published_at,
			created_at = EXCLUDED.created_at,
			archived = EXCLUDED.archived,
			raw = EXCLUDED.raw,
			last_seen_open_fetch_at = COALESCE(EXCLUDED.last_seen_open_fetch_at, vacancies.last_seen_open_fetch_at),
			updated_at = now()`,
		v.ID, sourceOrDefault(v.Source), externalIDOrDefault(v.ExternalID, v.ID), v.Name, v.EmployerID, v.AreaID, nullStr(v.Experience), nullStr(v.Employment), nullStr(v.Schedule),
		v.SalaryFrom, v.SalaryTo, nullStr(v.SalaryCur), v.SalaryGross,
		v.PublishedAt, v.CreatedAt, v.Archived, raw, nullStr(v.URL), nullStr(v.CompanyName), nullStr(v.Location), nullStr(v.Description), nullStr(v.Conditions),
		lastSeen,
	)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM vacancy_skills WHERE vacancy_id = $1`, v.ID); err != nil {
		return err
	}
	for _, sk := range v.Skills {
		if sk == "" {
			continue
		}
		if _, err := tx.Exec(ctx, `INSERT INTO vacancy_skills (vacancy_id, skill) VALUES ($1,$2) ON CONFLICT DO NOTHING`, v.ID, sk); err != nil {
			return err
		}
	}
	for _, lid := range v.LanguageIDs {
		if lid == 0 {
			continue
		}
		if _, err := tx.Exec(ctx, `INSERT INTO vacancy_languages (vacancy_id, language_id) VALUES ($1,$2) ON CONFLICT DO NOTHING`, v.ID, lid); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// TouchVacancyLastSeenOpenFetch marks a vacancy as seen in the current fetcher run (un-archives if needed).
func (s *Store) TouchVacancyLastSeenOpenFetch(ctx context.Context, vacancyID int64, runStarted time.Time) error {
	t := runStarted.UTC().Truncate(time.Second)
	_, err := s.pool.Exec(ctx, `
		UPDATE vacancies SET
			last_seen_open_fetch_at = $2,
			archived = false,
			updated_at = now()
		WHERE id = $1`,
		vacancyID, t)
	return err
}

// ArchiveVacanciesNotSeenInFetcherRun marks vacancies closed when they were seen in an earlier fetcher run
// but did not appear in the current run's aggregated search results for this source.
func (s *Store) ArchiveVacanciesNotSeenInFetcherRun(ctx context.Context, source string, runStarted time.Time) (int64, error) {
	t := runStarted.UTC().Truncate(time.Second)
	cmd, err := s.pool.Exec(ctx, `
		UPDATE vacancies SET archived = true, updated_at = now()
		WHERE lower(trim(source)) = lower(trim($1::text))
		  AND NOT archived
		  AND last_seen_open_fetch_at IS NOT NULL
		  AND last_seen_open_fetch_at < $2`,
		source, t)
	if err != nil {
		return 0, err
	}
	return cmd.RowsAffected(), nil
}

// TruncateAllVacancies removes all vacancy rows and dependent rows (skills, languages, snapshots).
// Daily aggregate tables (daily_*) are not truncated; run the aggregator after reloading vacancies.
func (s *Store) TruncateAllVacancies(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `TRUNCATE vacancies RESTART IDENTITY CASCADE`)
	return err
}

func sourceOrDefault(source string) string {
	s := strings.TrimSpace(source)
	if s == "" {
		return "hh"
	}
	return strings.ToLower(s)
}

func externalIDOrDefault(externalID string, id int64) string {
	if externalID != "" {
		return externalID
	}
	return fmt.Sprintf("%d", id)
}

func (s *Store) AddVacancyLanguage(ctx context.Context, vacancyID int64, languageID int32) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO vacancy_languages (vacancy_id, language_id) VALUES ($1,$2) ON CONFLICT DO NOTHING`, vacancyID, languageID)
	return err
}

func (s *Store) InsertSnapshot(ctx context.Context, vacancyID int64, snapshotDate time.Time, status string, salaryRubAvg *float64) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO vacancy_snapshots (vacancy_id, snapshot_date, status, salary_rub_avg)
		VALUES ($1,$2,$3,$4)
		ON CONFLICT (vacancy_id, snapshot_date) DO UPDATE SET
			status = EXCLUDED.status,
			salary_rub_avg = EXCLUDED.salary_rub_avg`,
		vacancyID, snapshotDate, status, salaryRubAvg)
	return err
}

func (s *Store) UpsertCurrencyRate(ctx context.Context, date time.Time, currency string, rate float64) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO currency_rates (rate_date, currency, rate_to_rub) VALUES ($1,$2,$3)
		ON CONFLICT (rate_date, currency) DO UPDATE SET rate_to_rub = EXCLUDED.rate_to_rub`,
		date.UTC().Truncate(24*time.Hour), currency, rate)
	return err
}

func (s *Store) GetCurrencyRate(ctx context.Context, date time.Time, currency string) (float64, error) {
	var r float64
	d := date.UTC().Truncate(24 * time.Hour)
	err := s.pool.QueryRow(ctx, `SELECT rate_to_rub FROM currency_rates WHERE rate_date = $1 AND currency = $2`, d, currency).Scan(&r)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, err
	}
	return r, err
}

// RebuildDailyStats clears and recomputes aggregates for statDate (UTC date).
func (s *Store) RebuildDailyStats(ctx context.Context, statDate time.Time) error {
	d := statDate.UTC().Truncate(24 * time.Hour)
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	for _, tbl := range []string{
		"daily_language_counts",
		"daily_salary_stats",
		"daily_geo_stats",
		"daily_skills_stats",
		"daily_employment_stats",
		"daily_employer_stats",
	} {
		if _, err := tx.Exec(ctx, fmt.Sprintf(`DELETE FROM %s WHERE stat_date = $1`, tbl), d); err != nil {
			return err
		}
	}

	// language counts: active vacancies linked to language (by vacancy_languages), seen on stat day via snapshot not needed - use current state filtered by published_at <= end of day
	dayEnd := d.Add(24 * time.Hour)
	if _, err := tx.Exec(ctx, `
		INSERT INTO daily_language_counts (stat_date, language_id, total, new_count, closed_count)
		SELECT $1::date, vl.language_id,
			COUNT(*) FILTER (WHERE NOT v.archived),
			COUNT(*) FILTER (WHERE v.published_at IS NOT NULL AND v.published_at >= $1 AND v.published_at < $2),
			COUNT(*) FILTER (WHERE v.archived)
		FROM vacancy_languages vl
		JOIN vacancies v ON v.id = vl.vacancy_id
		GROUP BY vl.language_id`, d, dayEnd); err != nil {
		return err
	}

	// salary stats per language and currency (only non-archived with salary)
	if _, err := tx.Exec(ctx, `
		WITH base AS (
			SELECT vl.language_id, v.salary_currency AS currency,
				CASE
					WHEN v.salary_from IS NOT NULL AND v.salary_to IS NOT NULL THEN (v.salary_from + v.salary_to) / 2
					WHEN v.salary_from IS NOT NULL THEN v.salary_from
					WHEN v.salary_to IS NOT NULL THEN v.salary_to
					ELSE NULL
				END AS mid
			FROM vacancy_languages vl
			JOIN vacancies v ON v.id = vl.vacancy_id
			WHERE NOT v.archived AND v.salary_currency IS NOT NULL AND v.salary_currency <> ''
				AND (v.salary_from IS NOT NULL OR v.salary_to IS NOT NULL)
		), agg AS (
			SELECT language_id, currency,
				percentile_cont(0.25) WITHIN GROUP (ORDER BY mid) AS p25,
				percentile_cont(0.5) WITHIN GROUP (ORDER BY mid) AS p50,
				percentile_cont(0.75) WITHIN GROUP (ORDER BY mid) AS p75,
				AVG(mid) AS avg_salary,
				COUNT(*)::int AS cnt
			FROM base WHERE mid IS NOT NULL
			GROUP BY language_id, currency
		)
		INSERT INTO daily_salary_stats (stat_date, language_id, currency, p25, p50, p75, avg_salary, count_with_salary)
		SELECT $1::date, language_id, currency, p25, p50, p75, avg_salary, cnt FROM agg`, d); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO daily_geo_stats (stat_date, language_id, area_id, count)
		SELECT $1::date, vl.language_id, v.area_id, COUNT(*)
		FROM vacancy_languages vl
		JOIN vacancies v ON v.id = vl.vacancy_id
		WHERE NOT v.archived AND v.area_id IS NOT NULL
		GROUP BY vl.language_id, v.area_id`, d); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO daily_skills_stats (stat_date, language_id, skill, count)
		SELECT $1::date, vl.language_id, vs.skill, COUNT(*)
		FROM vacancy_languages vl
		JOIN vacancy_skills vs ON vs.vacancy_id = vl.vacancy_id
		JOIN vacancies v ON v.id = vl.vacancy_id
		WHERE NOT v.archived
		GROUP BY vl.language_id, vs.skill`, d); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO daily_employment_stats (stat_date, language_id, experience, employment, schedule, count)
		SELECT $1::date, vl.language_id,
			COALESCE(v.experience,''),
			COALESCE(v.employment,''),
			COALESCE(v.schedule,''),
			COUNT(*)
		FROM vacancy_languages vl
		JOIN vacancies v ON v.id = vl.vacancy_id
		WHERE NOT v.archived
		GROUP BY vl.language_id, v.experience, v.employment, v.schedule`, d); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO daily_employer_stats (stat_date, language_id, employer_id, count)
		SELECT $1::date, vl.language_id, v.employer_id, COUNT(*)
		FROM vacancy_languages vl
		JOIN vacancies v ON v.id = vl.vacancy_id
		WHERE NOT v.archived AND v.employer_id IS NOT NULL
		GROUP BY vl.language_id, v.employer_id`, d); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (s *Store) TrendLanguageCounts(ctx context.Context, languageCode string, from, to time.Time) ([]domain.TrendPoint, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT d.stat_date::text, d.total::float8
		FROM daily_language_counts d
		JOIN languages l ON l.id = d.language_id
		WHERE l.code = $1 AND d.stat_date >= $2::date AND d.stat_date <= $3::date
		ORDER BY d.stat_date`,
		languageCode, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.TrendPoint
	for rows.Next() {
		var p domain.TrendPoint
		if err := rows.Scan(&p.Date, &p.Value); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) TrendSalaryMedian(ctx context.Context, languageCode string, from, to time.Time) ([]domain.TrendPoint, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT d.stat_date::text, d.p50::float8
		FROM daily_salary_stats d
		JOIN languages l ON l.id = d.language_id
		WHERE l.code = $1 AND d.currency IN ('RUR','RUB') AND d.stat_date >= $2::date AND d.stat_date <= $3::date
		ORDER BY d.stat_date`,
		languageCode, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.TrendPoint
	for rows.Next() {
		var p domain.TrendPoint
		if err := rows.Scan(&p.Date, &p.Value); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) TopSkills(ctx context.Context, languageCode string, statDate time.Time, limit int) ([]map[string]any, error) {
	d := statDate.UTC().Truncate(24 * time.Hour)
	rows, err := s.pool.Query(ctx, `
		SELECT s.skill, s.count::int
		FROM daily_skills_stats s
		JOIN languages l ON l.id = s.language_id
		WHERE l.code = $1 AND s.stat_date = $2
		ORDER BY s.count DESC
		LIMIT $3`, languageCode, d, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []map[string]any
	for rows.Next() {
		var skill string
		var cnt int
		if err := rows.Scan(&skill, &cnt); err != nil {
			return nil, err
		}
		out = append(out, map[string]any{"skill": skill, "count": cnt})
	}
	return out, rows.Err()
}

// fairMixPerSourceCap limits how many newest rows per source enter the merged "all sources" list
// (prevents one board from filling every page). Must be high enough for month backfills; list total uses full dedup count.
const fairMixPerSourceCap = 2500

type VacancyListFilter struct {
	Language string
	Source   string
	From     *time.Time
	To       *time.Time
	Limit    int
	Offset   int
	// ArchivedOnly: when true, list only archived vacancies (closed / no longer in search); default is active only.
	ArchivedOnly bool
	// FairMix: when true with Source empty, cap rows per source so one board cannot fill the whole page
	// (Habr dates are often newer than Remote OK / Arbeitnow, which previously hid foreign boards in LIMIT n).
	FairMix bool
	// Tag filters vacancies by work format / experience slug (remote, hybrid, office, full, noexp, rf).
	Tag string
	// Search is a free-text query (multi-word AND across title, company, location, description, skills).
	Search string
}

func (s *Store) ListVacancies(ctx context.Context, f VacancyListFilter) ([]domain.VacancyRow, error) {
	if f.Limit <= 0 {
		f.Limit = 100
	}
	if f.Limit > 200 {
		f.Limit = 200
	}
	if f.Offset < 0 {
		f.Offset = 0
	}

	if f.FairMix && f.Source == "" && !f.ArchivedOnly && f.Tag == "" && strings.TrimSpace(f.Search) == "" {
		return s.listVacanciesFairMix(ctx, f)
	}

	archived := f.ArchivedOnly
	tagClause := vacancyTagSQLFilter(f.Tag)
	words := ParseSearchWords(f.Search)
	searchClause, searchArgs := searchFilterSQL(words, 6)
	rankExpr := searchRankSQL(words, 6, "p.")
	args := []any{f.Language, f.Source, f.From, f.To, archived}
	args = append(args, searchArgs...)
	args = append(args, f.Limit, f.Offset)
	rows, err := s.pool.Query(ctx, fmt.Sprintf(`
		WITH base AS (
			SELECT v.id, v.source, v.external_id, v.name, COALESCE(v.url, '') AS url,
				COALESCE(v.company_name, e.name) AS disp_company,
				COALESCE(v.location, a.name) AS disp_loc,
				v.salary_from, v.salary_to, v.salary_currency, e.name AS ename, a.name AS aname,
				COALESCE(v.experience, '') AS experience,
				COALESCE(v.employment, '') AS employment,
				COALESCE(v.schedule, '') AS schedule,
				COALESCE(v.published_at, v.created_at, v.updated_at) AS published_at,
				v.updated_at, v.employer_id,
				COALESCE((
					SELECT string_agg(l2.code, ',' ORDER BY l2.code)
					FROM vacancy_languages vl2
					JOIN languages l2 ON l2.id = vl2.language_id
					WHERE vl2.vacancy_id = v.id
				), '') AS lang_codes_joined,
				lower(trim(v.name)) AS dedupe_title,
				COALESCE(v.employer_id, 0)::bigint AS dedupe_eid,
				lower(trim(COALESCE(v.company_name, e.name, ''))) AS dedupe_co
			FROM vacancies v
			LEFT JOIN employers e ON e.id = v.employer_id
			LEFT JOIN areas a ON a.id = v.area_id
			WHERE v.archived = $5::bool
				AND EXISTS (
					SELECT 1 FROM vacancy_languages vl
					JOIN languages l ON l.id = vl.language_id
					WHERE vl.vacancy_id = v.id AND ($1 = '' OR l.code = $1)
				)
				AND ($2 = '' OR lower(trim(v.source)) = lower(trim($2::text)))
				AND ($3::date IS NULL OR v.published_at >= $3::date)
				AND ($4::date IS NULL OR v.published_at < ($4::date + interval '1 day'))%s%s
		),
		ranked AS (
			SELECT b.*,
				ROW_NUMBER() OVER (
					PARTITION BY b.source, b.dedupe_title, b.dedupe_eid, b.dedupe_co
					ORDER BY COALESCE(b.published_at, b.updated_at) DESC NULLS LAST, b.id DESC
				) AS grp_rn,
				COUNT(*) OVER (PARTITION BY b.source, b.dedupe_title, b.dedupe_eid, b.dedupe_co)::int AS grp_n
			FROM base b
		),
		pick AS (SELECT * FROM ranked WHERE grp_rn = 1),
		areas AS (
			SELECT q.source, q.dedupe_title, q.dedupe_eid, q.dedupe_co,
				string_agg(q.loc, ', ' ORDER BY q.loc) AS merged_areas
			FROM (
				SELECT DISTINCT bb.source, bb.dedupe_title, bb.dedupe_eid, bb.dedupe_co,
					NULLIF(trim(COALESCE(bb.aname, bb.disp_loc, '')), '') AS loc
				FROM base bb
				WHERE NULLIF(trim(COALESCE(bb.aname, bb.disp_loc, '')), '') IS NOT NULL
			) q
			GROUP BY q.source, q.dedupe_title, q.dedupe_eid, q.dedupe_co
		)
		SELECT p.id, p.source, p.external_id, p.name, p.url,
			p.disp_company, p.disp_loc, p.salary_from, p.salary_to, p.salary_currency, p.ename,
			COALESCE(NULLIF(a.merged_areas, ''), NULLIF(trim(COALESCE(p.aname, p.disp_loc, '')), '')) AS area_out,
			p.experience, p.employment, p.schedule,
			p.published_at, p.lang_codes_joined, p.grp_n
		FROM pick p
		LEFT JOIN areas a ON a.source = p.source AND a.dedupe_title = p.dedupe_title
			AND a.dedupe_eid = p.dedupe_eid AND a.dedupe_co = p.dedupe_co
		ORDER BY (%s) DESC, COALESCE(p.published_at, p.updated_at) DESC NULLS LAST
		LIMIT $7 OFFSET $8`, tagClause, searchClause, rankExpr), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanVacancyRows(rows)
}

func (s *Store) CountVacancies(ctx context.Context, f VacancyListFilter) (int64, error) {
	// FairMix caps only the list window per source; total is always the full deduplicated set.
	archived := f.ArchivedOnly
	tagClause := vacancyTagSQLFilter(f.Tag)
	words := ParseSearchWords(f.Search)
	searchClause, searchArgs := searchFilterSQL(words, 6)
	var n int64
	countArgs := []any{f.Language, f.Source, f.From, f.To, archived}
	countArgs = append(countArgs, searchArgs...)
	err := s.pool.QueryRow(ctx, fmt.Sprintf(`
		WITH base AS (
			SELECT v.id, v.source,
				lower(trim(v.name)) AS dedupe_title,
				COALESCE(v.employer_id, 0)::bigint AS dedupe_eid,
				lower(trim(COALESCE(v.company_name, e.name, ''))) AS dedupe_co
			FROM vacancies v
			LEFT JOIN employers e ON e.id = v.employer_id
			LEFT JOIN areas a ON a.id = v.area_id
			WHERE v.archived = $5::bool
				AND EXISTS (
					SELECT 1 FROM vacancy_languages vl
					JOIN languages l ON l.id = vl.language_id
					WHERE vl.vacancy_id = v.id AND ($1 = '' OR l.code = $1)
				)
				AND ($2 = '' OR lower(trim(v.source)) = lower(trim($2::text)))
				AND ($3::date IS NULL OR v.published_at >= $3::date)
				AND ($4::date IS NULL OR v.published_at < ($4::date + interval '1 day'))%s%s
		),
		dedup AS (SELECT DISTINCT source, dedupe_title, dedupe_eid, dedupe_co FROM base)
		SELECT COUNT(*) FROM dedup`, tagClause, searchClause), countArgs...).Scan(&n)
	return n, err
}

// listVacanciesFairMix takes up to fairMixPerSourceCap merged rows per source, merges by date, then paginates.
func (s *Store) listVacanciesFairMix(ctx context.Context, f VacancyListFilter) ([]domain.VacancyRow, error) {
	tagClause := vacancyTagSQLFilter(f.Tag)
	rows, err := s.pool.Query(ctx, fmt.Sprintf(`
		WITH raw AS (
			SELECT v.id, v.source, v.external_id, v.name, COALESCE(v.url, '') AS url,
				COALESCE(v.company_name, e.name) AS disp_company,
				COALESCE(v.location, a.name) AS disp_loc,
				v.salary_from, v.salary_to, v.salary_currency, e.name AS ename, a.name AS aname,
				COALESCE(v.experience, '') AS experience,
				COALESCE(v.employment, '') AS employment,
				COALESCE(v.schedule, '') AS schedule,
				COALESCE(v.published_at, v.created_at, v.updated_at) AS published_at,
				COALESCE(v.published_at, v.created_at, v.updated_at) AS sort_ts,
				v.employer_id,
				COALESCE((
					SELECT string_agg(l2.code, ',' ORDER BY l2.code)
					FROM vacancy_languages vl2
					JOIN languages l2 ON l2.id = vl2.language_id
					WHERE vl2.vacancy_id = v.id
				), '') AS lang_codes_joined,
				lower(trim(v.name)) AS dedupe_title,
				COALESCE(v.employer_id, 0)::bigint AS dedupe_eid,
				lower(trim(COALESCE(v.company_name, e.name, ''))) AS dedupe_co
			FROM vacancies v
			LEFT JOIN employers e ON e.id = v.employer_id
			LEFT JOIN areas a ON a.id = v.area_id
			WHERE NOT v.archived
				AND EXISTS (
					SELECT 1 FROM vacancy_languages vl
					JOIN languages l ON l.id = vl.language_id
					WHERE vl.vacancy_id = v.id AND ($1 = '' OR l.code = $1)
				)
				AND ($2::date IS NULL OR v.published_at >= $2::date)
				AND ($3::date IS NULL OR v.published_at < ($3::date + interval '1 day'))%s
		),
		dedup_ranked AS (
			SELECT r.*,
				ROW_NUMBER() OVER (
					PARTITION BY r.source, r.dedupe_title, r.dedupe_eid, r.dedupe_co
					ORDER BY r.sort_ts DESC NULLS LAST, r.id DESC
				) AS grp_rn,
				COUNT(*) OVER (PARTITION BY r.source, r.dedupe_title, r.dedupe_eid, r.dedupe_co)::int AS grp_n
			FROM raw r
		),
		pick AS (SELECT * FROM dedup_ranked WHERE grp_rn = 1),
		areas AS (
			SELECT q.source, q.dedupe_title, q.dedupe_eid, q.dedupe_co,
				string_agg(q.loc, ', ' ORDER BY q.loc) AS merged_areas
			FROM (
				SELECT DISTINCT bb.source, bb.dedupe_title, bb.dedupe_eid, bb.dedupe_co,
					NULLIF(trim(COALESCE(bb.aname, bb.disp_loc, '')), '') AS loc
				FROM raw bb
				WHERE NULLIF(trim(COALESCE(bb.aname, bb.disp_loc, '')), '') IS NOT NULL
			) q
			GROUP BY q.source, q.dedupe_title, q.dedupe_eid, q.dedupe_co
		),
		merged AS (
			SELECT p.id, p.source, p.external_id, p.name, p.url, p.disp_company, p.disp_loc,
				p.salary_from, p.salary_to, p.salary_currency, p.ename,
				COALESCE(NULLIF(a.merged_areas, ''), NULLIF(trim(COALESCE(p.aname, p.disp_loc, '')), '')) AS area_out,
				p.experience, p.employment, p.schedule,
				p.published_at, p.sort_ts, p.lang_codes_joined, p.grp_n
			FROM pick p
			LEFT JOIN areas a ON a.source = p.source AND a.dedupe_title = p.dedupe_title
				AND a.dedupe_eid = p.dedupe_eid AND a.dedupe_co = p.dedupe_co
		),
		ranked AS (
			SELECT m.*,
				ROW_NUMBER() OVER (
					PARTITION BY m.source ORDER BY m.sort_ts DESC NULLS LAST
				) AS src_rn
			FROM merged m
		)
		SELECT id, source, external_id, name, url, disp_company, disp_loc,
			salary_from, salary_to, salary_currency, ename, area_out, experience, employment, schedule,
			published_at, lang_codes_joined, grp_n
		FROM ranked
		WHERE src_rn <= $4::int
		ORDER BY sort_ts DESC NULLS LAST
		LIMIT $5 OFFSET $6`, tagClause),
		f.Language, f.From, f.To, fairMixPerSourceCap, f.Limit, f.Offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanVacancyRows(rows)
}

func scanVacancyRows(rows pgx.Rows) ([]domain.VacancyRow, error) {
	var out []domain.VacancyRow
	for rows.Next() {
		var r domain.VacancyRow
		var langJoined string
		var areaOut string
		var grpN int32
		var experience, employment, schedule string
		var dispCompany, dispLoc sql.NullString
		if err := rows.Scan(&r.ID, &r.Source, &r.ExternalID, &r.Name, &r.URL, &dispCompany, &dispLoc, &r.SalaryFrom, &r.SalaryTo, &r.SalaryCurrency, &r.Employer, &areaOut, &experience, &employment, &schedule, &r.PublishedAt, &langJoined, &grpN); err != nil {
			return nil, err
		}
		if dispCompany.Valid && strings.TrimSpace(dispCompany.String) != "" {
			s := dispCompany.String
			r.CompanyName = &s
		}
		loc := ""
		if dispLoc.Valid && strings.TrimSpace(dispLoc.String) != "" {
			s := dispLoc.String
			r.Location = &s
			loc = s
		}
		r.LanguageCodes = splitLanguageCodes(langJoined)
		if areaOut != "" {
			s := areaOut
			r.Area = &s
			if grpN > 1 {
				r.Location = &s
				loc = s
			} else if loc == "" {
				loc = s
			}
		}
		if grpN > 1 {
			n := int(grpN)
			r.MergedVariants = &n
		}
		r.Tags = domain.VacancyTags(domain.VacancyTagInput{
			Source:     r.Source,
			Schedule:   schedule,
			Employment: employment,
			Experience: experience,
			Location:   loc,
		})
		out = append(out, r)
	}
	return out, rows.Err()
}

func splitLanguageCodes(joined string) []string {
	if joined == "" {
		return nil
	}
	parts := strings.Split(joined, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func (s *Store) GetVacancy(ctx context.Context, id int64) (*domain.VacancyDetail, error) {
	return s.getVacancy(ctx, "v.id = $1", id)
}

func (s *Store) GetVacancyBySourceExternalID(ctx context.Context, source, externalID string) (*domain.VacancyDetail, error) {
	return s.getVacancy(ctx, "lower(trim(v.source)) = lower(trim($1::text)) AND v.external_id = $2", source, externalID)
}

func (s *Store) getVacancy(ctx context.Context, where string, args ...any) (*domain.VacancyDetail, error) {
	var v domain.VacancyDetail
	query := fmt.Sprintf(`
		SELECT v.id, v.source, v.external_id, v.name, COALESCE(v.url, ''), COALESCE(v.company_name, e.name), COALESCE(v.location, a.name),
			v.description, v.conditions, v.salary_from, v.salary_to, v.salary_currency,
			COALESCE(v.experience, ''), COALESCE(v.employment, ''), COALESCE(v.schedule, ''),
			COALESCE(v.published_at, v.created_at, v.updated_at) AS published_at,
			COALESCE((
				SELECT string_agg(l2.code, ',' ORDER BY l2.code)
				FROM vacancy_languages vl2
				JOIN languages l2 ON l2.id = vl2.language_id
				WHERE vl2.vacancy_id = v.id
			), '')
		FROM vacancies v
		LEFT JOIN employers e ON e.id = v.employer_id
		LEFT JOIN areas a ON a.id = v.area_id
		WHERE %s
		ORDER BY v.updated_at DESC NULLS LAST
		LIMIT 1`, where)
	var langJoined string
	var experience, employment, schedule string
	err := s.pool.QueryRow(ctx, query, args...).Scan(
		&v.ID, &v.Source, &v.ExternalID, &v.Name, &v.URL, &v.CompanyName, &v.Location,
		&v.Description, &v.Conditions, &v.SalaryFrom, &v.SalaryTo, &v.SalaryCurrency,
		&experience, &employment, &schedule, &v.PublishedAt, &langJoined,
	)
	if err != nil {
		return nil, err
	}
	v.LanguageCodes = splitLanguageCodes(langJoined)
	rows, err := s.pool.Query(ctx, `SELECT skill FROM vacancy_skills WHERE vacancy_id = $1 ORDER BY skill`, v.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var skill string
		if err := rows.Scan(&skill); err != nil {
			return nil, err
		}
		v.Skills = append(v.Skills, skill)
	}
	if v.Skills == nil {
		v.Skills = []string{}
	}
	loc := ""
	if v.Location != nil {
		loc = *v.Location
	}
	desc := ""
	if v.Description != nil {
		desc = *v.Description
	}
	cond := ""
	if v.Conditions != nil {
		cond = *v.Conditions
	}
	v.Tags = domain.VacancyTags(domain.VacancyTagInput{
		Source:      v.Source,
		Schedule:    schedule,
		Employment:  employment,
		Experience:  experience,
		Location:    loc,
		Description: desc,
		Conditions:  cond,
	})
	return &v, rows.Err()
}

// HHVacancyRef is a row needing GET /vacancies/{id} for description backfill.
type HHVacancyRef struct {
	ID         int64
	ExternalID string
}

// ListHHVacanciesForDetails returns hh.ru rows to refresh description/conditions.
// When missingOnly is false, all active hh rows are returned (reformat).
func (s *Store) ListHHVacanciesForDetails(ctx context.Context, missingOnly bool) ([]HHVacancyRef, error) {
	q := `
		SELECT id, external_id
		FROM vacancies
		WHERE lower(trim(source)) = 'hh' AND NOT archived`
	if missingOnly {
		q += ` AND (description IS NULL OR trim(description) = '')`
	}
	q += ` ORDER BY updated_at DESC`
	rows, err := s.pool.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []HHVacancyRef
	for rows.Next() {
		var r HHVacancyRef
		if err := rows.Scan(&r.ID, &r.ExternalID); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// UpdateVacancyHHDetail sets description, conditions, and hh.ru meta fields for an existing vacancy row.
func (s *Store) UpdateVacancyHHDetail(ctx context.Context, vacancyID int64, description, conditions, experience, employment, schedule string) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE vacancies SET description = $2, conditions = $3,
			experience = $4, employment = $5, schedule = $6, updated_at = now()
		WHERE id = $1`,
		vacancyID, nullStr(description), nullStr(conditions), nullStr(experience), nullStr(employment), nullStr(schedule))
	return err
}

// UpdateVacancyDescription sets description and conditions for an existing vacancy row.
func (s *Store) UpdateVacancyDescription(ctx context.Context, vacancyID int64, description, conditions string) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE vacancies SET description = $2, conditions = $3, updated_at = now()
		WHERE id = $1`, vacancyID, nullStr(description), nullStr(conditions))
	return err
}

// DebugJSON stores arbitrary debug blob - not used; keep JSON helper
func MustJSON(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		return []byte("{}")
	}
	return b
}
