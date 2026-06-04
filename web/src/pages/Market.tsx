import { useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { apiGet, type LanguageMarketRow } from '../lib/api';

const thClass =
  'whitespace-nowrap px-3 py-2.5 text-left text-sm font-semibold uppercase tracking-wide text-zinc-500';
const tdClass = 'whitespace-nowrap px-3 py-2.5 text-base text-zinc-800';
const tdNumClass = 'whitespace-nowrap px-3 py-2.5 text-right text-base tabular-nums text-zinc-800';

function fmtNum(n: number) {
  return new Intl.NumberFormat('ru-RU').format(n);
}

function fmtPct(n: number) {
  if (!Number.isFinite(n)) return '—';
  const sign = n > 0 ? '+' : '';
  return `${sign}${n.toFixed(0)}%`;
}

function fmtMoney(n: number) {
  return new Intl.NumberFormat('ru-RU', { maximumFractionDigits: 0 }).format(n);
}

export function MarketPage() {
  const marketQ = useQuery({
    queryKey: ['market-overview'],
    queryFn: () => apiGet<LanguageMarketRow[]>('/api/v1/market/overview'),
  });

  const rows = marketQ.data ?? [];

  return (
    <div className="space-y-6">
      <section className="overflow-hidden rounded-2xl border border-zinc-200 bg-white shadow-sm">
        <header className="border-b border-zinc-200 bg-zinc-50 px-4 py-4">
          <h1 className="text-2xl font-semibold tracking-tight text-zinc-900">Обзор рынка</h1>
          <p className="mt-2 text-base leading-relaxed text-zinc-600">
            Сводка по языкам: активные вакансии, динамика за 30 дней, медиана зарплаты в ₽, доля
            удалёнки (schedule remote, Remote OK/Arbeitnow или упоминание в тексте) и вакансий без опыта.
          </p>
          <p className="mt-2 text-sm text-zinc-500">
            <Link to="/compare" className="font-medium text-sky-700 no-underline hover:text-sky-900">
              Сравнение языков →
            </Link>
            {' · '}
            <Link to="/vacancies" className="font-medium text-sky-700 no-underline hover:text-sky-900">
              Список вакансий →
            </Link>
          </p>
        </header>
      </section>

      <div className="overflow-x-auto rounded-2xl border border-zinc-200 bg-white shadow-sm">
        <table className="w-full min-w-[56rem] border-collapse text-left">
          <thead className="border-b border-zinc-200 bg-zinc-50">
            <tr>
              <th className={thClass}>Язык</th>
              <th className={`${thClass} text-right`}>Сейчас</th>
              <th className={`${thClass} text-right`}>Новых 30д</th>
              <th className={`${thClass} text-right`}>Рост 30д</th>
              <th className={`${thClass} text-right`}>Медиана ₽</th>
              <th className={`${thClass} text-right`}>С зарплатой</th>
              <th className={`${thClass} text-right`}>Удалёнка</th>
              <th className={`${thClass} text-right`}>Без опыта</th>
            </tr>
          </thead>
          <tbody>
            {marketQ.isLoading && (
              <tr>
                <td colSpan={8} className="px-4 py-8 text-center text-zinc-500">
                  Загрузка…
                </td>
              </tr>
            )}
            {marketQ.isError && (
              <tr>
                <td colSpan={8} className="px-4 py-8 text-center text-amber-800">
                  {(marketQ.error as Error).message}
                </td>
              </tr>
            )}
            {!marketQ.isLoading &&
              !marketQ.isError &&
              rows.map((r) => (
                <tr key={r.code} className="border-t border-zinc-100 hover:bg-sky-50/50">
                  <td className={tdClass}>
                    <Link
                      to="/language/$code"
                      params={{ code: r.code }}
                      className="font-medium text-sky-700 no-underline hover:text-sky-900"
                    >
                      {r.display_name}
                    </Link>
                    <span className="ml-2 font-mono text-xs text-zinc-400">{r.code}</span>
                  </td>
                  <td className={tdNumClass}>{fmtNum(r.active_now)}</td>
                  <td className={tdNumClass}>{fmtNum(r.new_30d)}</td>
                  <td
                    className={`${tdNumClass} ${
                      r.growth_30d_pct > 0 ? 'text-emerald-700' : r.growth_30d_pct < 0 ? 'text-rose-700' : ''
                    }`}
                  >
                    {r.total_daily_prev_30d > 0 ? fmtPct(r.growth_30d_pct) : '—'}
                  </td>
                  <td className={tdNumClass}>
                    {r.median_salary_rub != null ? fmtMoney(r.median_salary_rub) : '—'}
                  </td>
                  <td className={`${tdNumClass} text-sm text-zinc-600`}>
                    {r.salary_coverage_pct > 0 ? `${r.salary_coverage_pct.toFixed(0)}%` : '—'}
                  </td>
                  <td className={tdNumClass}>
                    {r.active_now > 0 ? `${r.remote_pct.toFixed(0)}%` : '—'}
                  </td>
                  <td className={tdNumClass}>
                    {r.no_exp_pct > 0 ? `${r.no_exp_pct.toFixed(0)}%` : '—'}
                  </td>
                </tr>
              ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
