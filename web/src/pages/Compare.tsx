import { useEffect, useMemo, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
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

  const series = useQuery({
    queryKey: ['compare', [...selected].sort().join(','), from, to],
    enabled: selected.length > 0 && !!langsQ.data,
    queryFn: async () => {
      const entries = await Promise.all(
        selected.map(async (code) => {
          try {
            const pts = await apiGet<unknown>(
              `/api/v1/trends/count?language=${encodeURIComponent(code)}&from=${from}&to=${to}`,
            );
            const arr = Array.isArray(pts) ? (pts as TrendPoint[]) : [];
            return [code, arr] as const;
          } catch {
            return [code, [] as TrendPoint[]] as const;
          }
        }),
      );
      return Object.fromEntries(entries) as Record<string, TrendPoint[]>;
    },
  });

  const displayNames = useMemo(() => {
    const m: Record<string, string> = {};
    for (const l of langsQ.data ?? []) m[l.code] = l.display_name;
    return m;
  }, [langsQ.data]);

  const chartData = useMemo(() => {
    if (!series.data) return [];
    const dates = new Set<string>();
    for (const pts of Object.values(series.data)) {
      const list = Array.isArray(pts) ? pts : [];
      for (const p of list) {
        if (p && typeof p.date === 'string') dates.add(p.date);
      }
    }
    const sorted = [...dates].sort();
    return sorted.map((d) => {
      const row: Record<string, string | number> = { date: d };
      for (const code of selected) {
        const list = Array.isArray(series.data?.[code]) ? series.data![code]! : [];
        const pt = list.find((x) => x.date === d);
        row[code] = pt?.value ?? 0;
      }
      return row;
    });
  }, [series.data, selected]);

  if (langsQ.isLoading) {
    return (
      <p className="rounded-xl border border-zinc-200 bg-white px-5 py-8 text-center text-zinc-500 shadow-sm">
        Loading…
      </p>
    );
  }

  if (langsQ.isError) {
    return (
      <p className="rounded-xl border border-rose-200 bg-rose-50 px-5 py-4 text-rose-800">
        {(langsQ.error as Error).message}
      </p>
    );
  }

  const palette = ['#0284c7', '#7c3aed', '#059669', '#db2777', '#d97706'];

  return (
    <div className="space-y-8">
      <header className="space-y-2">
        <h1 className="text-3xl font-semibold tracking-tight text-zinc-900">Compare languages</h1>
        <p className="max-w-2xl text-sm leading-relaxed text-zinc-600">
          Select up to five languages. Chart shows vacancy counts from daily aggregates ({from} … {to}).
        </p>
      </header>

      <div className="flex flex-wrap gap-2">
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
                  : 'border border-zinc-200 bg-white text-zinc-700 shadow-sm hover:border-zinc-300 hover:bg-zinc-50'
              }`}
            >
              {l.display_name}
            </button>
          );
        })}
      </div>

      <div className="rounded-2xl border border-zinc-200 bg-white p-4 shadow-sm sm:p-6">
        <div className="flex h-[380px] w-full flex-col items-center justify-center">
          {series.isPending && (
            <p className="text-center text-sm text-zinc-500">Loading chart…</p>
          )}
          {series.isError && (
            <p className="max-w-md px-2 text-center text-sm text-rose-700">
              {(series.error as Error).message}
            </p>
          )}
          {!series.isPending && !series.isError && chartData.length === 0 && (
            <div className="max-w-lg space-y-2 px-2 text-center text-sm text-zinc-600">
              <p>No data points in this range.</p>
              <p className="text-zinc-500">
                Run fetcher, then aggregator (e.g.{' '}
                <code className="rounded-md bg-zinc-100 px-1.5 py-0.5 text-zinc-800 ring-1 ring-zinc-200">
                  aggregator -day …
                </code>
                ) to fill{' '}
                <code className="rounded-md bg-zinc-100 px-1.5 py-0.5 ring-1 ring-zinc-200">
                  daily_language_counts
                </code>
                .
              </p>
            </div>
          )}
          {!series.isPending && !series.isError && chartData.length > 0 && (
            <div className="h-[360px] w-full">
              <ResponsiveContainer width="100%" height="100%">
                <LineChart data={chartData} margin={{ top: 8, right: 8, left: 0, bottom: 0 }}>
                  <CartesianGrid strokeDasharray="3 3" stroke="#e4e4e7" />
                  <XAxis dataKey="date" tick={{ fill: '#71717a', fontSize: 11 }} stroke="#d4d4d8" />
                  <YAxis tick={{ fill: '#71717a', fontSize: 11 }} stroke="#d4d4d8" />
                  <Tooltip contentStyle={tooltipLight} labelStyle={{ color: '#3f3f46' }} />
                  <Legend
                    wrapperStyle={{ paddingTop: 16, color: '#52525b' }}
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
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
