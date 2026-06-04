import { useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useEffect, useState } from 'react';
import {
  apiGet,
  fetchVacancyListPage,
  findLastVacancyPageNumber,
  VACANCY_LIST_TOTAL_UNKNOWN,
  VACANCY_TAG_OPTIONS,
  type Language,
  type VacancyRow,
  type VacancyTagFilter,
} from '../lib/api';
import { classifyVacancyRole, vacancyRoleLabel } from '../lib/vacancyRole';
import { VacancyTags } from '../components/VacancyTags';

const btnClass =
  'rounded-xl border border-zinc-200 bg-white px-3 py-2 text-sm font-medium text-zinc-800 shadow-sm transition hover:bg-zinc-50 disabled:cursor-not-allowed disabled:opacity-40';

/** Table cells: allow wrap for title + tags. */
const tdClass = 'px-2.5 py-2.5 align-top text-base';
const tdNowrapClass = 'whitespace-nowrap px-2.5 py-2.5 align-middle text-base';
const tdSalaryClass = 'whitespace-nowrap px-2.5 py-2.5 align-middle text-sm tabular-nums text-zinc-700';
const thClass = 'whitespace-nowrap px-2.5 py-2.5 text-left text-sm font-semibold uppercase tracking-wide text-zinc-500';

const pageNumBtn = (active: boolean) =>
  [
    'min-w-[2.5rem] rounded-xl border px-3 py-2 text-sm font-medium shadow-sm transition',
    active
      ? 'border-sky-500 bg-sky-50 text-sky-900'
      : 'border-zinc-200 bg-white text-zinc-800 hover:bg-zinc-50',
  ].join(' ');

type PageSegment = number | 'ellipsis';

/** Page buttons with ellipses: e.g. 1 … 7 8 9 … 42 */
function paginationSegments(current: number, totalPages: number): PageSegment[] {
  if (totalPages <= 1) return [1];
  // Show all page numbers when there are few pages
  const maxNumeric = 11;
  if (totalPages <= maxNumeric) {
    return Array.from({ length: totalPages }, (_, i) => i + 1);
  }
  const pages = new Set<number>();
  pages.add(1);
  pages.add(totalPages);
  for (let i = current - 2; i <= current + 2; i++) {
    if (i >= 1 && i <= totalPages) pages.add(i);
  }
  const sorted = [...pages].sort((a, b) => a - b);
  const out: PageSegment[] = [];
  let prev = 0;
  for (const p of sorted) {
    if (prev > 0 && p - prev > 1) out.push('ellipsis');
    out.push(p);
    prev = p;
  }
  return out;
}

export type VacanciesPageProps = {
  /** Archived vacancies (closed or no longer returned by the fetcher). */
  archived?: boolean;
};

export function VacanciesPage({ archived = false }: VacanciesPageProps) {
  const langsQ = useQuery({
    queryKey: ['languages'],
    queryFn: () => apiGet<Language[]>('/api/v1/languages'),
  });
  const [lang, setLang] = useState('');
  const [source, setSource] = useState('');
  const [from, setFrom] = useState('');
  const [to, setTo] = useState('');
  const [tag, setTag] = useState<VacancyTagFilter>('');
  const [searchDraft, setSearchDraft] = useState('');
  const [search, setSearch] = useState('');
  const [page, setPage] = useState(1);
  const [jumpDraft, setJumpDraft] = useState('1');
  const [findingLast, setFindingLast] = useState(false);
  const pageSize = 50;

  useEffect(() => {
    const t = window.setTimeout(() => setSearch(searchDraft.trim()), 350);
    return () => window.clearTimeout(t);
  }, [searchDraft]);

  useEffect(() => {
    setPage(1);
  }, [lang, source, from, to, tag, archived, search]);

  const vacQ = useQuery({
    queryKey: ['vacancies', archived, lang, source, from, to, tag, search, page, pageSize],
    queryFn: () =>
      fetchVacancyListPage({
        language: lang || undefined,
        source: source || undefined,
        from: from || undefined,
        to: to || undefined,
        q: search || undefined,
        archived: archived || undefined,
        tag: tag || undefined,
        page,
        pageSize,
      }),
  });

  const declaredTotal = vacQ.data?.total ?? 0;
  const items = vacQ.data?.items ?? [];
  const isTotalUnknown = declaredTotal === VACANCY_LIST_TOTAL_UNKNOWN;
  const totalPages = (() => {
    if (isTotalUnknown) {
      if (items.length === 0) {
        return Math.max(1, page > 1 ? page - 1 : 1);
      }
      const maybeMore = items.length === pageSize;
      return Math.max(1, maybeMore ? page + 1 : page);
    }
    return Math.max(1, Math.ceil(declaredTotal / pageSize));
  })();

  useEffect(() => {
    setJumpDraft(String(page));
  }, [page]);

  useEffect(() => {
    if (vacQ.isLoading || vacQ.isError) return;
    if (page > 1 && items.length === 0) setPage((p) => Math.max(1, p - 1));
  }, [vacQ.isLoading, vacQ.isError, page, items.length]);

  useEffect(() => {
    if (!vacQ.data || vacQ.isLoading) return;
    if (page > totalPages) setPage(totalPages);
  }, [vacQ.data, vacQ.isLoading, page, totalPages]);

  useEffect(() => {
    if (!langsQ.data?.length) return;
    if (lang === '') return;
    if (langsQ.data.some((l) => l.code === lang)) return;
    setLang(langsQ.data[0]!.code);
  }, [langsQ.data, lang]);

  if (langsQ.isError) {
    return (
      <p className="rounded-xl border border-amber-200 bg-amber-50 px-5 py-8 text-center text-amber-900 shadow-sm">
        Не удалось загрузить список языков: {(langsQ.error as Error).message}. Проверьте, что API доступен по{' '}
        <code className="rounded bg-white px-1">VITE_API_URL</code> или прокси <code className="rounded bg-white px-1">/api</code> → :8080.
      </p>
    );
  }

  const filterLabelClass =
    'block text-sm font-semibold uppercase tracking-wide text-zinc-500';
  const inputClass =
    'w-full min-w-[10rem] rounded-lg border border-zinc-200 bg-white px-3 py-2 text-base text-zinc-900 outline-none transition focus:border-sky-400 focus:ring-2 focus:ring-sky-100';

  const pageSegments = paginationSegments(page, totalPages);

  const applyJump = () => {
    const n = parseInt(jumpDraft, 10);
    if (!Number.isFinite(n)) {
      setJumpDraft(String(page));
      return;
    }
    setPage(Math.min(totalPages, Math.max(1, n)));
  };

  const onLastPage =
    (!isTotalUnknown && page >= totalPages) || (isTotalUnknown && items.length < pageSize);

  const handleLast = async () => {
    if (findingLast || vacQ.isLoading || onLastPage) return;
    if (!isTotalUnknown) {
      setPage(totalPages);
      return;
    }
    setFindingLast(true);
    try {
      const last = await findLastVacancyPageNumber({
        language: lang || undefined,
        source: source || undefined,
        from: from || undefined,
        to: to || undefined,
        q: search || undefined,
        archived: archived || undefined,
        tag: tag || undefined,
        pageSize,
      });
      setPage(last);
    } finally {
      setFindingLast(false);
    }
  };

  return (
    <div className="space-y-6">
      <section className="overflow-hidden rounded-2xl border border-zinc-200 bg-white shadow-sm">
        <header className="border-b border-zinc-200 bg-zinc-50 px-4 py-4">
          <h1 className="text-2xl font-semibold tracking-tight text-zinc-900">
          {archived ? 'Архив вакансий' : 'Вакансии'}
        </h1>
          <p className="mt-2 text-base leading-relaxed text-zinc-600">
            {archived ? (
              <>
                Вакансии со статусом <strong className="font-medium text-zinc-800">архив</strong> в базе: сняты с
                поиска, закрыты на площадке или больше не в основном списке. Фильтры работают так же, как в активном
                списке.
              </>
            ) : (
              <>
                Фильтр по языку, источнику и дате публикации. Оставьте язык пустым — покажем все языки. Без фильтра по
                источнику список балансирует площадки (до ~2500 свежих с каждой); выберите источник (например,
                HeadHunter), чтобы смотреть только его.{' '}
                <Link to="/vacancies/archive" className="font-medium text-sky-700 no-underline hover:text-sky-900">
                  Открыть архив →
                </Link>
              </>
            )}
          </p>
          {!archived ? (
            <p className="mt-2 text-sm text-zinc-500">
              Источники задаются в <code className="rounded bg-white px-1">FETCHER_SOURCES</code>. RemoteOK и Arbeitnow
              без ключей; для SuperJob и Jooble нужны{' '}
              <code className="rounded bg-white px-1">SUPERJOB_API_KEY</code> /{' '}
              <code className="rounded bg-white px-1">JOOBLE_API_KEY</code>.
            </p>
          ) : (
            <p className="mt-2 text-sm">
              <Link to="/vacancies" className="font-medium text-sky-700 no-underline hover:text-sky-900">
                ← К активным вакансиям
              </Link>
            </p>
          )}
        </header>
        <div className="flex flex-nowrap items-end gap-3 overflow-x-auto px-4 py-4">
          <div className="min-w-[12rem] flex-[2] shrink-0 space-y-1.5">
            <label htmlFor="search" className={filterLabelClass}>
              Поиск
            </label>
            <input
              id="search"
              type="search"
              value={searchDraft}
              onChange={(e) => setSearchDraft(e.target.value)}
              placeholder="go удалёнка senior"
              title="Слова через пробел — все должны встретиться. Поиск в названии, компании, городе, описании и навыках."
              className={inputClass}
              autoComplete="off"
              spellCheck={false}
            />
          </div>
          <div className="w-[10.5rem] shrink-0 space-y-1.5">
            <label htmlFor="lang" className={filterLabelClass}>
              Язык
            </label>
            <select
              id="lang"
              value={lang}
              onChange={(e) => setLang(e.target.value)}
              className={inputClass}
              disabled={langsQ.isLoading || !langsQ.data?.length}
            >
              {langsQ.isLoading ? (
                <option value="">Загрузка…</option>
              ) : (
                <>
                  <option value="">Все языки</option>
                  {langsQ.data?.map((l) => (
                    <option key={l.code} value={l.code}>
                      {l.display_name}
                    </option>
                  ))}
                </>
              )}
            </select>
          </div>
          <div className="w-[10.5rem] shrink-0 space-y-1.5">
            <label htmlFor="source" className={filterLabelClass}>
              Источник
            </label>
            <select
              id="source"
              value={source}
              onChange={(e) => setSource(e.target.value)}
              className={inputClass}
            >
              <option value="">Все источники</option>
              <option value="habr">Habr Career</option>
              <option value="hh">HeadHunter (hh.ru)</option>
              <option value="remoteok">Remote OK</option>
              <option value="arbeitnow">Arbeitnow</option>
              <option value="superjob">SuperJob</option>
              <option value="jooble">Jooble</option>
            </select>
          </div>
          <div className="w-[9.5rem] shrink-0 space-y-1.5">
            <label htmlFor="from" className={filterLabelClass}>
              С
            </label>
            <input
              id="from"
              type="date"
              value={from}
              onChange={(e) => setFrom(e.target.value)}
              className={inputClass}
            />
          </div>
          <div className="w-[9.5rem] shrink-0 space-y-1.5">
            <label htmlFor="to" className={filterLabelClass}>
              По
            </label>
            <input
              id="to"
              type="date"
              value={to}
              onChange={(e) => setTo(e.target.value)}
              className={inputClass}
            />
          </div>
        </div>
        <div className="flex flex-wrap gap-2 border-t border-zinc-100 px-4 py-3">
          <span className="w-full text-sm font-semibold uppercase tracking-wide text-zinc-500">Тег</span>
          {VACANCY_TAG_OPTIONS.map((opt) => (
            <button
              key={opt.slug || 'all'}
              type="button"
              onClick={() => setTag(opt.slug)}
              className={`rounded-full border px-3 py-1 text-sm font-medium transition ${
                tag === opt.slug
                  ? 'border-sky-500 bg-sky-50 text-sky-900'
                  : 'border-zinc-200 bg-white text-zinc-700 hover:bg-zinc-50'
              }`}
            >
              {opt.label}
            </button>
          ))}
        </div>
      </section>
      <div className="w-full overflow-x-auto rounded-2xl border border-zinc-200 bg-white shadow-sm">
        <table className="w-full min-w-[48rem] border-collapse text-left text-base">
          <colgroup>
            <col className="w-[38%]" />
            <col className="w-[18%]" />
            <col className="w-[14%]" />
            <col className="w-[18%]" />
            <col className="w-[12%]" />
          </colgroup>
          <thead className="border-b border-zinc-200 bg-zinc-50">
            <tr>
              <th className={thClass}>Вакансия</th>
              <th className={thClass}>Компания</th>
              <th className={thClass}>Город</th>
              <th className={thClass}>Зарплата</th>
              <th className={thClass}>Дата</th>
            </tr>
          </thead>
          <tbody className="text-zinc-800">
            {vacQ.isLoading && (
              <tr>
                <td colSpan={5} className="px-3 py-6 text-center text-zinc-500">
                  Loading…
                </td>
              </tr>
            )}
            {vacQ.isError && (
              <tr>
                <td colSpan={5} className="px-3 py-6 text-center text-amber-700">
                  {(vacQ.error as Error).message}
                </td>
              </tr>
            )}
            {!vacQ.isLoading &&
              !vacQ.isError &&
              items.map((v) => {
                const langs = languageCodesForRow(v);
                const areaFull = v.area_name?.trim() || '';
                const areaShort = formatAreaShort(areaFull, v.merged_variants);
                return (
                <tr key={vacancyRowKey(v)} className="border-t border-zinc-100 hover:bg-sky-50/60">
                  <td className={tdClass}>
                    <Link
                      to="/vacancies/$source/$externalId"
                      params={{ source: v.source, externalId: v.external_id }}
                      className="line-clamp-2 text-base font-medium leading-snug text-sky-700 no-underline hover:text-sky-900"
                      title={v.name}
                    >
                      {v.name}
                    </Link>
                    {(v.tags?.length ?? 0) > 0 || classifyVacancyRole(v.name) ? (
                      <div className="mt-1.5 flex flex-wrap items-center gap-1">
                        <RoleBadge title={v.name} />
                        <VacancyTags tags={v.tags} compact short max={5} />
                      </div>
                    ) : null}
                    <p className="mt-1 text-xs leading-snug text-zinc-500">
                      <span className="uppercase">{v.source}</span>
                      {langs.length > 0 ? ` · ${langs.join(', ')}` : ''}
                    </p>
                  </td>
                  <td
                    className={`${tdNowrapClass} max-w-[12rem] truncate text-zinc-700`}
                    title={v.company_name ?? v.employer_name ?? undefined}
                  >
                    {v.company_name ?? v.employer_name ?? '—'}
                  </td>
                  <td
                    className={`${tdNowrapClass} max-w-[9rem] truncate text-zinc-700`}
                    title={areaFull || undefined}
                  >
                    {areaShort}
                  </td>
                  <td className={tdSalaryClass} title={formatSalary(v)}>
                    {formatSalary(v)}
                  </td>
                  <td className={`${tdNowrapClass} text-sm text-zinc-600`}>
                    {formatPublishedAt(v.published_at)}
                  </td>
                </tr>
              );
              })}
          </tbody>
        </table>
      </div>
      <nav
        className="flex flex-col gap-4 rounded-2xl border border-zinc-200 bg-white px-4 py-4 shadow-sm sm:flex-row sm:flex-wrap sm:items-center sm:justify-between"
        aria-label="Vacancies pagination"
      >
        <p className="text-sm text-zinc-600">
          {vacQ.isLoading ? (
            'Loading…'
          ) : items.length === 0 ? (
            page > 1 ? 'No rows on this page — try another page.' : 'No rows for these filters.'
          ) : (
            <>
              {!isTotalUnknown ? (
                <>
                  {declaredTotal} total · rows {(page - 1) * pageSize + 1}–{(page - 1) * pageSize + items.length} · page{' '}
                  {page} of {totalPages}
                </>
              ) : (
                <>
                  Rows {(page - 1) * pageSize + 1}–{(page - 1) * pageSize + items.length}
                  {items.length === pageSize ? ' · more pages likely (API total missing)' : ''} · page {page} of{' '}
                  {totalPages}
                  {items.length === pageSize ? '+' : ''}
                </>
              )}
            </>
          )}
        </p>
        <div className="flex flex-wrap items-center gap-2">
          <button
            type="button"
            disabled={page <= 1 || vacQ.isLoading}
            onClick={() => setPage(1)}
            className={btnClass}
          >
            First
          </button>
          <button
            type="button"
            disabled={page <= 1 || vacQ.isLoading}
            onClick={() => setPage((p) => Math.max(1, p - 1))}
            className={btnClass}
          >
            Previous
          </button>
          {pageSegments.map((seg, idx) =>
            seg === 'ellipsis' ? (
              <span
                key={`e-${idx}`}
                className="select-none px-1 text-sm font-medium text-zinc-400"
                aria-hidden
              >
                …
              </span>
            ) : (
              <button
                key={seg}
                type="button"
                disabled={
                  vacQ.isLoading ||
                  (items.length === 0 && !isTotalUnknown && declaredTotal === 0)
                }
                onClick={() => setPage(seg)}
                className={pageNumBtn(seg === page)}
                aria-current={seg === page ? 'page' : undefined}
              >
                {seg}
              </button>
            ),
          )}
          <button
            type="button"
            disabled={page >= totalPages || vacQ.isLoading}
            onClick={() => setPage((p) => Math.min(totalPages, p + 1))}
            className={btnClass}
          >
            Next
          </button>
          <button
            type="button"
            disabled={findingLast || vacQ.isLoading || onLastPage}
            onClick={() => void handleLast()}
            className={btnClass}
          >
            {findingLast ? '…' : 'Last'}
          </button>
        </div>
        <div className="flex flex-wrap items-center gap-2 border-t border-zinc-100 pt-3 sm:border-t-0 sm:pt-0">
          <label htmlFor="page-jump" className="text-sm text-zinc-600">
            Go to page
          </label>
          <input
            id="page-jump"
            type="number"
            min={1}
            max={totalPages}
            value={jumpDraft}
            onChange={(e) => setJumpDraft(e.target.value)}
            onBlur={() => applyJump()}
            onKeyDown={(e) => {
              if (e.key === 'Enter') applyJump();
            }}
            className={`${inputClass} w-20`}
          />
        </div>
      </nav>
    </div>
  );
}

function languageCodesForRow(v: VacancyRow): string[] {
  if (v.language_codes && v.language_codes.length > 0) return v.language_codes;
  if (v.language_code) return [v.language_code];
  return [];
}

function vacancyRowKey(v: VacancyRow): string {
  if (v.external_id) return `${v.source}:${v.external_id}`;
  return `${v.source}:id:${String(v.id)}`;
}

function formatSalary(v: VacancyRow) {
  const cur = v.salary_currency ?? '';
  if (v.salary_from && v.salary_to) return `${fmtMoney(v.salary_from)}-${fmtMoney(v.salary_to)} ${cur}`;
  if (v.salary_from) return `from ${fmtMoney(v.salary_from)} ${cur}`;
  if (v.salary_to) return `to ${fmtMoney(v.salary_to)} ${cur}`;
  return '—';
}

function fmtMoney(v: number) {
  return new Intl.NumberFormat('ru-RU', { maximumFractionDigits: 0 }).format(v);
}

/** First city; if more — "Москва +31" (full list in `title` on hover). */
function formatAreaShort(area: string, mergedVariants?: number): string {
  if (!area) return '—';
  const cities = area
    .split(',')
    .map((s) => s.trim())
    .filter(Boolean);
  if (cities.length === 0) return '—';
  if (cities.length === 1) return cities[0]!;
  const extra = (mergedVariants ?? cities.length) - 1;
  return extra > 0 ? `${cities[0]} +${extra}` : cities[0]!;
}

function formatPublishedAt(iso?: string | null): string {
  if (!iso) return '—';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return '—';
  return d.toLocaleDateString('ru-RU', { day: '2-digit', month: '2-digit', year: 'numeric' });
}

const roleBadgeClass: Record<string, string> = {
  frontend: 'border-violet-200 bg-violet-50 text-violet-800',
  backend: 'border-emerald-200 bg-emerald-50 text-emerald-800',
  fullstack: 'border-sky-200 bg-sky-50 text-sky-800',
};

function RoleBadge({ title }: { title: string }) {
  const role = classifyVacancyRole(title);
  if (!role) {
    return null;
  }
  return (
    <span
      className={`inline-block rounded-md border px-2 py-0.5 text-sm font-medium ${roleBadgeClass[role] ?? ''}`}
    >
      {vacancyRoleLabel[role]}
    </span>
  );
}
