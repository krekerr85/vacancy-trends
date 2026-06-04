import { useEffect, useMemo, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { apiGet, type Language, type TrendPoint, rangeLastDays } from '../lib/api';
import {
  LineChart,
  Line,
  XAxis,
  YAxis,
  Tooltip,
  ResponsiveContainer,
  CartesianGrid,
  Legend,
} from 'recharts';

const DEFAULT_COMPARE = ['go', 'python', 'javascript'];

const tooltipLight = {
  backgroundColor: '#ffffff',
  border: '1px solid #e4e4e7',
  borderRadius: '10px',
  boxShadow: '0 10px 15px -3px rgb(0 0 0 / 0.08)',
};

type SeriesMap = Record<string, TrendPoint[]>;

async function fetchTrendSeries(
  codes: string[],
  from: string,
  to: string,
  path: 'count' | 'salary' | 'remote',
): Promise<SeriesMap> {
  const entries = await Promise.all(
    codes.map(async (code) => {
      try {
        const pts = await apiGet<unknown>(
          `/api/v1/trends/${path}?language=${encodeURIComponent(code)}&from=${from}&to=${to}`,
        );
        return [code, Array.isArray(pts) ? (pts as TrendPoint[]) : []] as const;
      } catch {
        return [code, [] as TrendPoint[]] as const;
      }
    }),
  );
  return Object.fromEntries(entries);
}

function mergeChartData(series: SeriesMap, codes: string[]) {
  const dates = new Set<string>();
  for (const pts of Object.values(series)) {
    for (const p of pts) {
      if (p?.date) dates.add(p.date);
    }
  }
  return [...dates].sort().map((d) => {
    const row: Record<string, string | number> = { date: d };
    for (const code of codes) {
      const pt = series[code]?.find((x) => x.date === d);
      row[code] = pt?.value ?? 0;
    }
    return row;
  });
}

export function ComparePage() {
  const langsQ = useQuery({
    queryKey: ['languages'],
    queryFn: () => apiGet<Language[]>('/api/v1/languages'),
  });
  const [selected, setSelected] = useState<string[]>([]);
  const { from, to } = rangeLastDays(45);

  useEffect(() => {
    if (!langsQ.data?.length) return;
    setSelected((prev) => {
      const codes = new Set(langsQ.data!.map((l) => l.code));
      const cleaned = prev.filter((c) => codes.has(c));
      if (cleaned.length > 0) return cleaned;
      const preferred = DEFAULT_COMPARE.filter((c) => codes.has(c));
      if (preferred.length > 0) return preferred;
      return langsQ.data!.slice(0, 3).map((l) => l.code);
    });
  }, [langsQ.data]);

  const countQ = useQuery({
    queryKey: ['compare', 'count', [...selected].sort().join(','), from, to],
    enabled: selected.length > 0,
    queryFn: () => fetchTrendSeries(selected, from, to, 'count'),
  });
  const salaryQ = useQuery({
    queryKey: ['compare', 'salary', [...selected].sort().join(','), from, to],
    enabled: selected.length > 0,
    queryFn: () => fetchTrendSeries(selected, from, to, 'salary'),
  });
  const remoteQ = useQuery({
    queryKey: ['compare', 'remote', [...selected].sort().join(','), from, to],
    enabled: selected.length > 0,
    queryFn: () => fetchTrendSeries(selected, from, to, 'remote'),
  });

  const displayNames = useMemo(() => {
    const m: Record<string, string> = {};
    for (const l of langsQ.data ?? []) m[l.code] = l.display_name;
    return m;
  }, [langsQ.data]);

  const countData = useMemo(
    () => (countQ.data ? mergeChartData(countQ.data, selected) : []),
    [countQ.data, selected],
  );
  const salaryData = useMemo(
    () => (salaryQ.data ? mergeChartData(salaryQ.data, selected) : []),
    [salaryQ.data, selected],
  );
  const remoteData = useMemo(
    () => (remoteQ.data ? mergeChartData(remoteQ.data, selected) : []),
    [remoteQ.data, selected],
  );

  const palette = ['#0284c7', '#7c3aed', '#059669', '#db2777', '#d97706'];

  if (langsQ.isLoading) {
    return <p className="rounded-2xl border border-zinc-200 bg-white px-5 py-8 text-center text-zinc-500">Загрузка…</p>;
  }
  if (langsQ.isError) {
    return (
      <p className="rounded-2xl border border-rose-200 bg-rose-50 px-5 py-4 text-rose-800">
        {(langsQ.error as Error).message}
      </p>
    );
  }

  return (
    <div className="space-y-6">
      <section className="overflow-hidden rounded-2xl border border-zinc-200 bg-white shadow-sm">
        <header className="border-b border-zinc-200 bg-zinc-50 px-4 py-4">
          <h1 className="text-2xl font-semibold tracking-tight text-zinc-900">Сравнение языков</h1>
          <p className="mt-2 text-base leading-relaxed text-zinc-600">
            До пяти языков: число вакансий, медиана зарплаты (₽) и доля удалёнки по дням ({from} … {to}).{' '}
            <Link to="/market" className="font-medium text-sky-700 no-underline hover:text-sky-900">
              Обзор рынка →
            </Link>
          </p>
        </header>
        <div className="flex flex-wrap gap-2 px-4 py-4">
          {langsQ.data?.map((l) => {
            const on = selected.includes(l.code);
            return (
              <button
                key={l.code}
                type="button"
                onClick={() =>
                  setSelected((prev) =>
                    on
                      ? prev.filter((c) => c !== l.code)
                      : prev.length >= 5
                        ? [...prev.slice(1), l.code]
                        : [...prev, l.code],
                  )
                }
                className={`rounded-full px-4 py-1.5 text-sm font-medium transition ${
                  on
                    ? 'bg-sky-600 text-white shadow-md shadow-sky-600/25'
                    : 'border border-zinc-200 bg-white text-zinc-700 hover:border-zinc-300 hover:bg-zinc-50'
                }`}
              >
                {l.display_name}
              </button>
            );
          })}
        </div>
      </section>

      <CompareChart
        title="Число вакансий"
        hint="Активные вакансии по дням (daily_language_counts)"
        data={countData}
        loading={countQ.isPending}
        error={countQ.isError ? (countQ.error as Error) : null}
        selected={selected}
        displayNames={displayNames}
        palette={palette}
      />
      <CompareChart
        title="Медиана зарплаты, ₽"
        hint="По строкам с зарплатой в RUR/RUB (daily_salary_stats)"
        data={salaryData}
        loading={salaryQ.isPending}
        error={salaryQ.isError ? (salaryQ.error as Error) : null}
        selected={selected}
        displayNames={displayNames}
        palette={palette}
        valueFormatter={(v) => `${Math.round(v / 1000)}k`}
      />
      <CompareChart
        title="Доля удалёнки, %"
        hint="Доля активных вакансий с удалённым форматом (schedule, текст, Remote OK/Arbeitnow)"
        data={remoteData}
        loading={remoteQ.isPending}
        error={remoteQ.isError ? (remoteQ.error as Error) : null}
        selected={selected}
        displayNames={displayNames}
        palette={palette}
        valueFormatter={(v) => `${v.toFixed(0)}%`}
      />
    </div>
  );
}

function CompareChart({
  title,
  hint,
  data,
  loading,
  error,
  selected,
  displayNames,
  palette,
  valueFormatter,
}: {
  title: string;
  hint: string;
  data: Record<string, string | number>[];
  loading: boolean;
  error: Error | null;
  selected: string[];
  displayNames: Record<string, string>;
  palette: string[];
  valueFormatter?: (v: number) => string;
}) {
  return (
    <section className="rounded-2xl border border-zinc-200 bg-white shadow-sm">
      <header className="border-b border-zinc-200 bg-zinc-50 px-4 py-3">
        <h2 className="text-sm font-semibold uppercase tracking-wide text-zinc-500">{title}</h2>
        <p className="mt-0.5 text-sm text-zinc-600">{hint}</p>
      </header>
      <div className="flex h-[320px] w-full flex-col items-center justify-center p-4">
        {loading && <p className="text-sm text-zinc-500">Загрузка…</p>}
        {error && <p className="text-sm text-rose-700">{error.message}</p>}
        {!loading && !error && data.length === 0 && (
          <p className="max-w-md text-center text-sm text-zinc-600">
            Нет данных за период. Запустите fetcher и aggregator.
          </p>
        )}
        {!loading && !error && data.length > 0 && (
          <ResponsiveContainer width="100%" height="100%">
            <LineChart data={data} margin={{ top: 8, right: 8, left: 0, bottom: 0 }}>
              <CartesianGrid strokeDasharray="3 3" stroke="#e4e4e7" />
              <XAxis dataKey="date" tick={{ fill: '#71717a', fontSize: 11 }} stroke="#d4d4d8" />
              <YAxis
                tick={{ fill: '#71717a', fontSize: 11 }}
                stroke="#d4d4d8"
                tickFormatter={valueFormatter}
              />
              <Tooltip
                contentStyle={tooltipLight}
                labelStyle={{ color: '#3f3f46' }}
                formatter={(v) =>
                  valueFormatter && typeof v === 'number' ? valueFormatter(v) : String(v ?? '')
                }
              />
              <Legend
                wrapperStyle={{ paddingTop: 8, color: '#52525b' }}
                formatter={(value) => displayNames[value as string] ?? value}
              />
              {selected.map((code, i) => (
                <Line
                  key={code}
                  type="monotone"
                  name={code}
                  dataKey={code}
                  stroke={palette[i % palette.length]}
                  strokeWidth={2}
                  dot={false}
                />
              ))}
            </LineChart>
          </ResponsiveContainer>
        )}
      </div>
    </section>
  );
}
