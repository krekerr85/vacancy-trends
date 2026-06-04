package postgres

import (
	"context"
	"time"

	"hhru-parser/internal/domain"
)

// MarketOverview returns per-language snapshot for choosing a stack to learn.
func (s *Store) MarketOverview(ctx context.Context) ([]domain.LanguageMarketRow, error) {
	rows, err := s.pool.Query(ctx, `
		WITH latest AS (
			SELECT COALESCE(MAX(stat_date), CURRENT_DATE) AS d FROM daily_language_counts
		),
		prev AS (
			SELECT d - interval '30 days' AS d FROM latest
		),
		active AS (
			SELECT vl.language_id, COUNT(*)::bigint AS n
			FROM vacancy_languages vl
			JOIN vacancies v ON v.id = vl.vacancy_id AND NOT v.archived
			GROUP BY vl.language_id
		),
		remote_n AS (
			SELECT vl.language_id, COUNT(*)::bigint AS n
			FROM vacancy_languages vl
			JOIN vacancies v ON v.id = vl.vacancy_id AND NOT v.archived
			WHERE ` + vacancyRemoteSQL() + `
			GROUP BY vl.language_id
		),
		noexp_n AS (
			SELECT vl.language_id, COUNT(*)::bigint AS n
			FROM vacancy_languages vl
			JOIN vacancies v ON v.id = vl.vacancy_id AND NOT v.archived
			WHERE v.experience = 'noExperience'
			GROUP BY vl.language_id
		),
		salary_now AS (
			SELECT d.language_id, d.p50
			FROM daily_salary_stats d
			CROSS JOIN latest
			WHERE d.stat_date = latest.d AND d.currency IN ('RUR','RUB')
		),
		total_now AS (
			SELECT d.language_id, d.total
			FROM daily_language_counts d
			CROSS JOIN latest
			WHERE d.stat_date = latest.d
		),
		total_prev AS (
			SELECT d.language_id, d.total
			FROM daily_language_counts d
			CROSS JOIN prev
			WHERE d.stat_date = prev.d::date
		),
		new_30 AS (
			SELECT d.language_id, SUM(d.new_count)::bigint AS n
			FROM daily_language_counts d
			CROSS JOIN latest
			WHERE d.stat_date > latest.d - interval '30 days' AND d.stat_date <= latest.d
			GROUP BY d.language_id
		),
		with_salary AS (
			SELECT vl.language_id, COUNT(*)::bigint AS n
			FROM vacancy_languages vl
			JOIN vacancies v ON v.id = vl.vacancy_id AND NOT v.archived
			WHERE (v.salary_from IS NOT NULL OR v.salary_to IS NOT NULL)
				AND v.salary_currency IN ('RUR','RUB','')
			GROUP BY vl.language_id
		)
		SELECT l.code, l.display_name,
			COALESCE(a.n, 0),
			COALESCE(tn.total, 0),
			COALESCE(tp.total, 0),
			COALESCE(n30.n, 0),
			s.p50,
			COALESCE(ws.n, 0),
			COALESCE(rn.n, 0),
			COALESCE(ne.n, 0)
		FROM languages l
		LEFT JOIN active a ON a.language_id = l.id
		LEFT JOIN total_now tn ON tn.language_id = l.id
		LEFT JOIN total_prev tp ON tp.language_id = l.id
		LEFT JOIN new_30 n30 ON n30.language_id = l.id
		LEFT JOIN salary_now s ON s.language_id = l.id
		LEFT JOIN with_salary ws ON ws.language_id = l.id
		LEFT JOIN remote_n rn ON rn.language_id = l.id
		LEFT JOIN noexp_n ne ON ne.language_id = l.id
		ORDER BY COALESCE(a.n, 0) DESC, l.display_name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.LanguageMarketRow
	for rows.Next() {
		var r domain.LanguageMarketRow
		var median *float64
		if err := rows.Scan(
			&r.Code, &r.DisplayName, &r.ActiveNow, &r.TotalDaily, &r.TotalDailyPrev30,
			&r.New30d, &median, &r.WithSalary, &r.RemoteCount, &r.NoExpCount,
		); err != nil {
			return nil, err
		}
		if median != nil {
			r.MedianSalaryRUB = median
		}
		if r.ActiveNow > 0 {
			r.RemotePct = 100 * float64(r.RemoteCount) / float64(r.ActiveNow)
			r.NoExpPct = 100 * float64(r.NoExpCount) / float64(r.ActiveNow)
			r.SalaryCoveragePct = 100 * float64(r.WithSalary) / float64(r.ActiveNow)
		}
		if r.TotalDailyPrev30 > 0 {
			r.Growth30dPct = 100 * (float64(r.TotalDaily) - float64(r.TotalDailyPrev30)) / float64(r.TotalDailyPrev30)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// TrendRemotePct returns daily remote-work share (%) among active vacancies (same timeline as trend count).
func (s *Store) TrendRemotePct(ctx context.Context, languageCode string, from, to time.Time) ([]domain.TrendPoint, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT to_char(d.stat_date, 'YYYY-MM-DD'),
			100.0 * (
				SELECT COUNT(*)::float8
				FROM vacancy_languages vl
				JOIN vacancies v ON v.id = vl.vacancy_id AND NOT v.archived
				WHERE vl.language_id = d.language_id
					AND (`+vacancyRemoteSQL()+`)
			) / NULLIF(d.total::float8, 0)
		FROM daily_language_counts d
		JOIN languages l ON l.id = d.language_id
		WHERE l.code = $1
			AND d.stat_date >= $2::date
			AND d.stat_date <= $3::date
			AND d.total > 0
		ORDER BY d.stat_date`,
		languageCode, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.TrendPoint
	for rows.Next() {
		var p domain.TrendPoint
		var v *float64
		if err := rows.Scan(&p.Date, &v); err != nil {
			return nil, err
		}
		if v != nil {
			p.Value = *v
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
