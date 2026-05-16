import { useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useEffect, useState } from 'react';
import {
  apiGet,
  fetchVacancyListPage,
  findLastVacancyPageNumber,
  VACANCY_LIST_TOTAL_UNKNOWN,
  type Language,
  type VacancyRow,
} from '../lib/api';

const btnClass =
  'rounded-xl border border-zinc-200 bg-white px-3 py-2 text-sm font-medium text-zinc-800 shadow-sm transition hover:bg-zinc-50 disabled:cursor-not-allowed disabled:opacity-40';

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
  const [page, setPage] = useState(1);
  const [jumpDraft, setJumpDraft] = useState('1');
  const [findingLast, setFindingLast] = useState(false);
  const pageSize = 50;

  const vacQ = useQuery({
    queryKey: ['vacancies', archived, lang, source, from, to, page, pageSize],
    queryFn: () =>
      fetchVacancyListPage({
        language: lang || undefined,
        source: source || undefined,
        from: from || undefined,
        to: to || undefined,
        archived: archived || undefined,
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
    setPage(1);
  }, [lang, source, from, to, archived]);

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

  const inputClass =
    'rounded-xl border border-zinc-200 bg-white px-3 py-2 text-sm text-zinc-900 shadow-sm outline-none transition placeholder:text-zinc-400 focus:border-sky-400 focus:ring-2 focus:ring-sky-100';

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
        archived: archived || undefined,
        pageSize,
      });
      setPage(last);
    } finally {
      setFindingLast(false);
    }
  };

  return (
    <div className="space-y-8">
      <header className="space-y-2">
        <h1 className="text-3xl font-semibold tracking-tight text-zinc-900">
          {archived ? 'Vacancies archive' : 'Vacancies'}
        </h1>
        <p className="text-sm text-zinc-600">
          {archived ? (
            <>
              Vacancies marked <strong className="font-medium">archived</strong> in the database: removed from search
              results, closed on the board, or otherwise no longer active in the main list. Filters work the same as on
              the live list.
            </>
          ) : (
            <>
              Filter by language, source, and publication window. Leave language empty for all languages. When no
              source filter is selected, the API mixes boards so Habr does not crowd out Remote OK / Arbeitnow (their
              posted dates are often a bit older).{' '}
              <Link to="/vacancies/archive" className="font-medium text-sky-700 no-underline hover:text-sky-900">
                Open archive →
              </Link>
            </>
          )}
        </p>
        {!archived ? (
          <p className="text-xs text-zinc-500">
            Sources depend on the fetcher config (<code className="rounded bg-zinc-100 px-1">FETCHER_SOURCES</code>
            ). RemoteOK and Arbeitnow need no keys; SuperJob and Jooble require{' '}
            <code className="rounded bg-zinc-100 px-1">SUPERJOB_API_KEY</code> /{' '}
            <code className="rounded bg-zinc-100 px-1">JOOBLE_API_KEY</code>.
          </p>
        ) : (
          <p className="text-xs text-zinc-500">
            <Link to="/vacancies" className="font-medium text-sky-700 no-underline hover:text-sky-900">
              ← Back to active vacancies
            </Link>
          </p>
        )}
      </header>
      <div className="flex flex-wrap items-end gap-4">
        <div className="space-y-1">
          <label htmlFor="lang" className="block text-sm font-medium text-zinc-600">
            Language
          </label>
          <select
            id="lang"
            value={lang}
            onChange={(e) => setLang(e.target.value)}
            className={inputClass}
            disabled={langsQ.isLoading || !langsQ.data?.length}
          >
            {langsQ.isLoading ? (
              <option value="">Загрузка языков…</option>
            ) : (
              <>
                <option value="">All languages</option>
                {langsQ.data?.map((l) => (
                  <option key={l.code} value={l.code}>
                    {l.display_name}
                  </option>
                ))}
              </>
            )}
          </select>
        </div>
        <div className="space-y-1">
          <label htmlFor="source" className="block text-sm font-medium text-zinc-600">
            Source
          </label>
          <select
            id="source"
            value={source}
            onChange={(e) => setSource(e.target.value)}
            className={inputClass}
          >
            <option value="">All sources</option>
            <option value="habr">Habr Career</option>
            <option value="hh">HeadHunter (hh.ru)</option>
            <option value="remoteok">Remote OK</option>
            <option value="arbeitnow">Arbeitnow</option>
            <option value="superjob">SuperJob</option>
            <option value="jooble">Jooble</option>
          </select>
        </div>
        <div className="space-y-1">
          <label htmlFor="from" className="block text-sm font-medium text-zinc-600">
            From
          </label>
          <input
            id="from"
            type="date"
            value={from}
            onChange={(e) => setFrom(e.target.value)}
            className={inputClass}
          />
        </div>
        <div className="space-y-1">
          <label htmlFor="to" className="block text-sm font-medium text-zinc-600">
            To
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
      <div className="overflow-x-auto rounded-2xl border border-zinc-200 bg-white shadow-sm">
        <table className="min-w-full text-left text-sm">
          <thead className="border-b border-zinc-200 bg-zinc-50 text-zinc-600">
            <tr>
              <th className="px-3 py-2 font-semibold">Source</th>
              <th className="px-3 py-2 font-semibold">Lang</th>
              <th className="px-3 py-2 font-semibold">ID</th>
              <th className="px-3 py-2 font-semibold">Title</th>
              <th className="px-3 py-2 font-semibold">Employer</th>
              <th className="px-3 py-2 font-semibold">Area</th>
              <th className="px-3 py-2 font-semibold">Salary</th>
              <th className="px-3 py-2 font-semibold">Published</th>
            </tr>
          </thead>
          <tbody className="text-zinc-800">
            {vacQ.isLoading && (
              <tr>
                <td colSpan={8} className="px-3 py-6 text-center text-zinc-500">
                  Loading…
                </td>
              </tr>
            )}
            {vacQ.isError && (
              <tr>
                <td colSpan={8} className="px-3 py-6 text-center text-amber-700">
                  {(vacQ.error as Error).message}
                </td>
              </tr>
            )}
            {!vacQ.isLoading &&
              !vacQ.isError &&
              items.map((v) => {
                const langs = languageCodesForRow(v);
                return (
                <tr key={vacancyRowKey(v)} className="border-t border-zinc-100 hover:bg-sky-50/60">
                  <td className="px-3 py-2 text-xs uppercase text-zinc-500">{v.source}</td>
                  <td className="px-3 py-2 text-xs text-zinc-600">
                    {langs.length === 0 ? (
                      '—'
                    ) : (
                      <ul className="m-0 list-none space-y-0.5 p-0">
                        {langs.map((code) => (
                          <li key={code}>{code}</li>
                        ))}
                      </ul>
                    )}
                  </td>
                  <td className="px-3 py-2 font-mono text-xs text-zinc-600">
                    {v.external_id || v.id}
                    {v.merged_variants != null && v.merged_variants > 1 ? (
                      <span className="ml-1 block font-sans text-[10px] font-normal normal-case text-zinc-400">
                        ({v.merged_variants} городов)
                      </span>
                    ) : null}
                  </td>
                  <td className="px-3 py-2">
                    <Link
                      to="/vacancies/$source/$externalId"
                      params={{ source: v.source, externalId: v.external_id }}
                      className="font-medium text-sky-700 no-underline hover:text-sky-900"
                    >
                      {v.name}
                    </Link>
                  </td>
                  <td className="px-3 py-2 text-zinc-700">{v.company_name ?? v.employer_name ?? '—'}</td>
                  <td className="max-w-[14rem] whitespace-pre-wrap break-words px-3 py-2 text-zinc-700">
                    {v.area_name ?? '—'}
                  </td>
                  <td className="px-3 py-2 text-zinc-700">{formatSalary(v)}</td>
                  <td className="px-3 py-2 text-xs text-zinc-500">
                    {v.published_at?.slice(0, 10) ?? '—'}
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
