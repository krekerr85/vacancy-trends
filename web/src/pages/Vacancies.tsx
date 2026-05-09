import { useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useEffect, useState } from 'react';
import { apiGet, type Language, type VacancyRow } from '../lib/api';

export function VacanciesPage() {
  const langsQ = useQuery({
    queryKey: ['languages'],
    queryFn: () => apiGet<Language[]>('/api/v1/languages'),
  });
  const [lang, setLang] = useState('go');
  const [source, setSource] = useState('');
  const [from, setFrom] = useState('');
  const [to, setTo] = useState('');

  const vacQ = useQuery({
    queryKey: ['vacancies', lang, source, from, to],
    queryFn: () => {
      const params = new URLSearchParams();
      if (lang) params.set('language', lang);
      if (source) params.set('source', source);
      if (from) params.set('from', from);
      if (to) params.set('to', to);
      return apiGet<VacancyRow[]>(`/api/v1/vacancies?${params.toString()}`);
    },
  });

  useEffect(() => {
    if (!langsQ.data?.length) return;
    if (langsQ.data.some((l) => l.code === lang)) return;
    setLang(langsQ.data[0]!.code);
  }, [langsQ.data, lang]);

  if (langsQ.isLoading) {
    return (
      <p className="rounded-xl border border-zinc-200 bg-white px-5 py-8 text-center text-zinc-500 shadow-sm">
        Loading…
      </p>
    );
  }

  const inputClass =
    'rounded-xl border border-zinc-200 bg-white px-3 py-2 text-sm text-zinc-900 shadow-sm outline-none transition placeholder:text-zinc-400 focus:border-sky-400 focus:ring-2 focus:ring-sky-100';

  return (
    <div className="space-y-8">
      <header className="space-y-2">
        <h1 className="text-3xl font-semibold tracking-tight text-zinc-900">Vacancies</h1>
        <p className="text-sm text-zinc-600">Filter by language, source, and publication window.</p>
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
          >
            {langsQ.data?.map((l) => (
              <option key={l.code} value={l.code}>
                {l.display_name}
              </option>
            ))}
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
                <td colSpan={7} className="px-3 py-6 text-center text-zinc-500">
                  Loading…
                </td>
              </tr>
            )}
            {vacQ.isError && (
              <tr>
                <td colSpan={7} className="px-3 py-6 text-center text-amber-700">
                  {(vacQ.error as Error).message}
                </td>
              </tr>
            )}
            {vacQ.data?.map((v) => (
              <tr key={`${v.source}:${v.external_id}`} className="border-t border-zinc-100 hover:bg-sky-50/60">
                <td className="px-3 py-2 text-xs uppercase text-zinc-500">{v.source}</td>
                <td className="px-3 py-2 font-mono text-xs text-zinc-600">{v.external_id || v.id}</td>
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
                <td className="px-3 py-2 text-zinc-700">{v.location ?? v.area_name ?? '—'}</td>
                <td className="px-3 py-2 text-zinc-700">{formatSalary(v)}</td>
                <td className="px-3 py-2 text-xs text-zinc-500">
                  {v.published_at?.slice(0, 10) ?? '—'}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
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
