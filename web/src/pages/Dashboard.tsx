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
} from 'recharts';

const tooltipLight = {
  backgroundColor: '#ffffff',
  border: '1px solid #e4e4e7',
  borderRadius: '10px',
  boxShadow: '0 10px 15px -3px rgb(0 0 0 / 0.08)',
};

export function DashboardPage() {
  const langsQ = useQuery({
    queryKey: ['languages'],
    queryFn: () => apiGet<Language[]>('/api/v1/languages'),
  });

  const { from, to } = rangeLastDays(90);
  const goTrend = useQuery({
    queryKey: ['trend', 'go', from, to],
    queryFn: () =>
      apiGet<TrendPoint[]>(
        `/api/v1/trends/count?language=go&from=${from}&to=${to}`,
      ),
    enabled: !!langsQ.data,
  });

  const trendPoints = Array.isArray(goTrend.data) ? goTrend.data : [];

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
        Failed to load languages
      </p>
    );
  }

  return (
    <div className="space-y-12">
      <header className="space-y-2">
        <h1 className="text-3xl font-semibold tracking-tight text-zinc-900">Languages</h1>
        <p className="max-w-2xl text-sm leading-relaxed text-zinc-600">
          Daily aggregates from Postgres. Open a language for counts, salary trend, and skills.
        </p>
      </header>

      <section>
        <ul className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {langsQ.data!.map((l) => (
            <li key={l.code}>
              <Link
                to="/language/$code"
                params={{ code: l.code }}
                className="group flex flex-col rounded-2xl border border-zinc-200 bg-white p-5 no-underline shadow-sm transition hover:border-sky-300 hover:shadow-md"
              >
                <span className="text-lg font-semibold text-zinc-900 group-hover:text-sky-700">
                  {l.display_name}
                </span>
                <span className="mt-1 font-mono text-xs text-zinc-500">{l.code}</span>
              </Link>
            </li>
          ))}
        </ul>
      </section>

      <section className="space-y-3">
        <h2 className="text-xl font-semibold text-zinc-900">Example trend (Go)</h2>
        <p className="text-sm text-zinc-600">
          Диапазон {from} … {to} (последние 90 дней). Нужны строки в{' '}
          <code className="rounded-md bg-zinc-100 px-1.5 py-0.5 text-xs text-zinc-800 ring-1 ring-zinc-200">
            daily_language_counts
          </code>{' '}
          — их создаёт агрегатор после fetcher.
        </p>
        <div className="rounded-2xl border border-zinc-200 bg-white p-4 shadow-sm sm:p-6">
          <div className="flex h-[300px] w-full flex-col items-center justify-center">
            {goTrend.isPending && (
              <p className="text-center text-sm text-zinc-500">Загрузка графика…</p>
            )}
            {goTrend.isError && (
              <div className="max-w-md space-y-2 px-2 text-center text-sm">
                <p className="font-medium text-rose-700">Не удалось загрузить тренд</p>
                <p className="text-zinc-600">{(goTrend.error as Error).message}</p>
                <p className="text-zinc-500">
                  Проверьте, что API запущен (например :8080) и при dev у фронта включён proxy в{' '}
                  <code className="rounded bg-zinc-100 px-1 text-zinc-800">vite.config.ts</code>.
                </p>
              </div>
            )}
            {!goTrend.isPending && !goTrend.isError && trendPoints.length === 0 && (
              <div className="max-w-lg space-y-3 px-2 text-center text-sm text-zinc-600">
                <p>За этот период нет агрегированных точек для Go.</p>
                <p className="text-zinc-500">
                  Сначала соберите вакансии, затем пересчитайте дневную статистику (пример для сегодня UTC):
                </p>
                <pre className="overflow-x-auto rounded-lg border border-zinc-200 bg-zinc-50 p-3 text-left text-xs text-zinc-800">
                  {`go run ./cmd/fetcher -today
go run ./cmd/aggregator`}
                </pre>
              </div>
            )}
            {!goTrend.isPending && !goTrend.isError && trendPoints.length > 0 && (
              <div className="h-[280px] w-full">
                <ResponsiveContainer width="100%" height="100%">
                  <LineChart data={trendPoints} margin={{ top: 8, right: 8, left: 0, bottom: 0 }}>
                    <CartesianGrid strokeDasharray="3 3" stroke="#e4e4e7" />
                    <XAxis dataKey="date" tick={{ fill: '#71717a', fontSize: 11 }} stroke="#d4d4d8" />
                    <YAxis tick={{ fill: '#71717a', fontSize: 11 }} stroke="#d4d4d8" />
                    <Tooltip contentStyle={tooltipLight} labelStyle={{ color: '#3f3f46' }} />
                    <Line type="monotone" dataKey="value" stroke="#0284c7" strokeWidth={2} dot={false} />
                  </LineChart>
                </ResponsiveContainer>
              </div>
            )}
          </div>
        </div>
      </section>
    </div>
  );
}
