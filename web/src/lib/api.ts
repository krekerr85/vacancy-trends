const base = import.meta.env.VITE_API_URL ?? '';

export async function apiGet<T>(path: string): Promise<T> {
  const r = await fetch(`${base}${path}`);
  if (!r.ok) {
    const t = await r.text();
    throw new Error(t || r.statusText);
  }
  return r.json() as Promise<T>;
}

export type Language = {
  id: number;
  code: string;
  display_name: string;
  search_query: string;
};

export type TrendPoint = { date: string; value: number };

export type LanguageMarketRow = {
  code: string;
  display_name: string;
  active_now: number;
  total_daily: number;
  total_daily_prev_30d: number;
  new_30d: number;
  median_salary_rub?: number | null;
  with_salary: number;
  remote_count: number;
  no_exp_count: number;
  remote_pct: number;
  no_exp_pct: number;
  salary_coverage_pct: number;
  growth_30d_pct: number;
};

/** Vacancy list tag filter slugs (API query `tag`). */
export type VacancyTagFilter = '' | 'remote' | 'hybrid' | 'office' | 'full' | 'noexp' | 'rf';

export const VACANCY_TAG_OPTIONS: { slug: VacancyTagFilter; label: string }[] = [
  { slug: '', label: 'Все теги' },
  { slug: 'remote', label: 'Удалёнка' },
  { slug: 'hybrid', label: 'Гибрид' },
  { slug: 'office', label: 'Офис' },
  { slug: 'full', label: 'Полная занятость' },
  { slug: 'noexp', label: 'Без опыта' },
  { slug: 'rf', label: 'Только РФ' },
];

export type VacancyRow = {
  /** Snowflake-style int64: API uses JSON string to avoid precision loss in JS. */
  id: string | number;
  source: string;
  external_id: string;
  name: string;
  url?: string;
  company_name?: string | null;
  location?: string | null;
  salary_from?: number | null;
  salary_to?: number | null;
  salary_currency?: string | null;
  employer_name?: string | null;
  area_name?: string | null;
  published_at?: string | null;
  language_codes?: string[];
  tags?: string[];
  /** Legacy cached API rows (Redis) may only have this field. */
  language_code?: string;
  merged_variants?: number;
};

export type VacancyListResponse = {
  items: VacancyRow[];
  /** Row count from API, or `VACANCY_LIST_TOTAL_UNKNOWN` when the body has no reliable total (e.g. legacy `[]` list). */
  total: number;
};

/** Use when the API omits `total` or returns a plain array — pagination uses “maybe more” heuristics. */
export const VACANCY_LIST_TOTAL_UNKNOWN = -1;

function parseTotalField(raw: unknown): number | null {
  if (typeof raw === 'number' && Number.isFinite(raw)) return raw;
  if (typeof raw === 'string' && raw.trim() !== '') {
    const n = Number(raw);
    if (Number.isFinite(n)) return n;
  }
  return null;
}

/** Handles `{ items, total }` and legacy plain arrays (e.g. old Redis cache). */
export function parseVacancyListResponse(data: unknown): VacancyListResponse {
  if (Array.isArray(data)) {
    return { items: data as VacancyRow[], total: VACANCY_LIST_TOTAL_UNKNOWN };
  }
  if (data && typeof data === 'object' && 'items' in data) {
    const o = data as { items?: unknown; total?: unknown };
    const items = Array.isArray(o.items) ? (o.items as VacancyRow[]) : [];
    const parsed = parseTotalField(o.total);
    if (parsed !== null) {
      return { items, total: parsed };
    }
    return {
      items,
      total: items.length > 0 ? VACANCY_LIST_TOTAL_UNKNOWN : 0,
    };
  }
  return { items: [], total: 0 };
}

/** Matches `internal/api` handlers: offset above this is clamped. */
export const VACANCIES_LIST_MAX_OFFSET = 10000;

export async function fetchVacancyListPage(opts: {
  language?: string;
  source?: string;
  from?: string;
  to?: string;
  /** Free-text search (multi-word AND across title, company, location, description, skills). */
  q?: string;
  /** When true, list archived vacancies only (`archived=true` on API). */
  archived?: boolean;
  tag?: VacancyTagFilter;
  page: number;
  pageSize: number;
}): Promise<VacancyListResponse> {
  const { page, pageSize } = opts;
  const params = new URLSearchParams();
  if (opts.language) params.set('language', opts.language);
  if (opts.source) params.set('source', opts.source);
  if (opts.from) params.set('from', opts.from);
  if (opts.to) params.set('to', opts.to);
  if (opts.q?.trim()) params.set('q', opts.q.trim());
  if (opts.archived) params.set('archived', 'true');
  if (opts.tag) params.set('tag', opts.tag);
  params.set('limit', String(pageSize));
  params.set('offset', String((page - 1) * pageSize));
  const raw = await apiGet<unknown>(`/api/v1/vacancies?${params.toString()}`);
  return parseVacancyListResponse(raw);
}

/** When `total` is unknown (legacy JSON array), locate the last non-empty page via API probes. */
export async function findLastVacancyPageNumber(opts: {
  language?: string;
  source?: string;
  from?: string;
  to?: string;
  q?: string;
  archived?: boolean;
  tag?: VacancyTagFilter;
  pageSize: number;
}): Promise<number> {
  const { pageSize } = opts;
  const maxPage = Math.max(1, Math.floor(VACANCIES_LIST_MAX_OFFSET / pageSize) + 1);
  const fetch = (page: number) => fetchVacancyListPage({ ...opts, page, pageSize });

  const first = await fetch(1);
  if (first.items.length === 0) return 1;
  if (first.items.length < pageSize) return 1;

  let lo = 1;
  let hi = 2;
  let dataHi = await fetch(hi);

  while (dataHi.items.length === pageSize && hi < maxPage) {
    lo = hi;
    hi = Math.min(maxPage, hi * 2);
    dataHi = await fetch(hi);
  }

  if (dataHi.items.length === 0) {
    let left = lo + 1;
    let right = hi - 1;
    let ans = lo;
    while (left <= right) {
      const mid = Math.floor((left + right) / 2);
      const d = await fetch(mid);
      if (d.items.length === 0) {
        right = mid - 1;
      } else {
        ans = mid;
        if (d.items.length < pageSize) return ans;
        left = mid + 1;
      }
    }
    return ans;
  }

  if (dataHi.items.length < pageSize) {
    return hi;
  }

  return maxPage;
}

export type VacancyDetail = VacancyRow & {
  description?: string | null;
  conditions?: string | null;
  skills: string[];
};

export function rangeLastDays(days: number): { from: string; to: string } {
  const to = new Date();
  const from = new Date(to);
  from.setUTCDate(from.getUTCDate() - days);
  return { from: fmt(from), to: fmt(to) };
}

function fmt(d: Date): string {
  return d.toISOString().slice(0, 10);
}
