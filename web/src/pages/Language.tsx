import { useQuery } from '@tanstack/react-query';
import { Navigate, useParams } from '@tanstack/react-router';
import {
  apiGet,
  type Language,
  type TrendPoint,
  rangeLastDays,
} from '../lib/api';
import {
  LineChart,
  Line,
  XAxis,
  YAxis,
  Tooltip,
  ResponsiveContainer,
  CartesianGrid,
  BarChart,
  Bar,
} from 'recharts';

const tooltipLight = {
  backgroundColor: '#ffffff',
  border: '1px solid #e4e4e7',
  borderRadius: '10px',
  boxShadow: '0 10px 15px -3px rgb(0 0 0 / 0.08)',
};

export function LanguagePage() {
  const { code } = useParams({ from: '/language/$code' });
  if (code === 'typescript') {
    return <Navigate to="/language/$code" params={{ code: 'javascript' }} />;
  }
  const { from, to } = rangeLastDays(60);

  const langsQ = useQuery({
    queryKey: ['languages'],
    queryFn: () => apiGet<Language[]>('/api/v1/languages'),
  });
  const title =
    langsQ.data?.find((l) => l.code === code)?.display_name ?? code;

  const counts = useQuery({
    queryKey: ['trend', 'count', code, from, to],
    queryFn: () =>
      apiGet<TrendPoint[]>(
        `/api/v1/trends/count?language=${encodeURIComponent(code)}&from=${from}&to=${to}`
      ),
  });
  const salary = useQuery({
    queryKey: ['trend', 'salary', code, from, to],
    queryFn: () =>
      apiGet<TrendPoint[]>(
        `/api/v1/trends/salary?language=${encodeURIComponent(code)}&from=${from}&to=${to}`
      ),
  });
  const skills = useQuery({
    queryKey: ['skills', code, to],
    queryFn: () =>
      apiGet<{ skill: string; count: number }[]>(
        `/api/v1/skills/top?language=${encodeURIComponent(code)}&date=${to}`
      ),
  });

  return (
    <div className="space-y-10">
      <header className="space-y-1">
        <h1 className="text-3xl font-semibold tracking-tight text-zinc-900">{title}</h1>
        <p className="font-mono text-xs text-zinc-500">{code}</p>
        <p className="text-sm text-zinc-600">
          Trends over {from} … {to}
        </p>
      </header>

      <section>
        <h2 className="text-lg font-semibold text-zinc-900">Vacancy counts</h2>
        <div className="mt-3 h-64 rounded-2xl border border-zinc-200 bg-white p-3 shadow-sm">
          {counts.data && counts.data.length > 0 ? (
            <ResponsiveContainer width="100%" height="100%">
              <LineChart data={counts.data}>
                <CartesianGrid strokeDasharray="3 3" stroke="#e4e4e7" />
                <XAxis dataKey="date" tick={{ fill: '#71717a', fontSize: 11 }} stroke="#d4d4d8" />
                <YAxis tick={{ fill: '#71717a', fontSize: 11 }} stroke="#d4d4d8" />
                <Tooltip contentStyle={tooltipLight} labelStyle={{ color: '#3f3f46' }} />
                <Line type="monotone" dataKey="value" stroke="#7c3aed" strokeWidth={2} dot={false} />
              </LineChart>
            </ResponsiveContainer>
          ) : (
            <EmptyHint />
          )}
        </div>
      </section>

      <section>
        <h2 className="text-lg font-semibold text-zinc-900">Median salary (RUB rows)</h2>
        <div className="mt-3 h-64 rounded-2xl border border-zinc-200 bg-white p-3 shadow-sm">
          {salary.data && salary.data.length > 0 ? (
            <ResponsiveContainer width="100%" height="100%">
              <LineChart data={salary.data}>
                <CartesianGrid strokeDasharray="3 3" stroke="#e4e4e7" />
                <XAxis dataKey="date" tick={{ fill: '#71717a', fontSize: 11 }} stroke="#d4d4d8" />
                <YAxis tick={{ fill: '#71717a', fontSize: 11 }} stroke="#d4d4d8" />
                <Tooltip contentStyle={tooltipLight} labelStyle={{ color: '#3f3f46' }} />
                <Line type="monotone" dataKey="value" stroke="#059669" strokeWidth={2} dot={false} />
              </LineChart>
            </ResponsiveContainer>
          ) : (
            <EmptyHint />
          )}
        </div>
      </section>

      <section>
        <h2 className="text-lg font-semibold text-zinc-900">Top skills ({to})</h2>
        <div className="mt-3 h-72 rounded-2xl border border-zinc-200 bg-white p-3 shadow-sm">
          {skills.data && skills.data.length > 0 ? (
            <ResponsiveContainer width="100%" height="100%">
              <BarChart data={skills.data.slice(0, 15)}>
                <CartesianGrid strokeDasharray="3 3" stroke="#e4e4e7" />
                <XAxis dataKey="skill" tick={{ fill: '#71717a', fontSize: 10 }} stroke="#d4d4d8" />
                <YAxis tick={{ fill: '#71717a', fontSize: 11 }} stroke="#d4d4d8" />
                <Tooltip contentStyle={tooltipLight} labelStyle={{ color: '#3f3f46' }} />
                <Bar dataKey="count" fill="#db2777" radius={[4, 4, 0, 0]} />
              </BarChart>
            </ResponsiveContainer>
          ) : (
            <EmptyHint />
          )}
        </div>
      </section>
    </div>
  );
}

function EmptyHint() {
  return (
    <p className="p-4 text-sm text-zinc-500">
      No data for this range. Run pipeline: <code className="text-zinc-800">fetcher</code> →{' '}
      <code className="text-zinc-800">detailer</code> → <code className="text-zinc-800">aggregator</code>.
    </p>
  );
}
