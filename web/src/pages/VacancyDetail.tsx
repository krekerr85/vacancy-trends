import { useQuery } from '@tanstack/react-query';
import { Link, useParams } from '@tanstack/react-router';
import { apiGet, type VacancyDetail } from '../lib/api';
import { StructuredText } from '../components/StructuredText';
import { VacancyTags } from '../components/VacancyTags';
import { classifyVacancyRole, vacancyRoleLabel } from '../lib/vacancyRole';

export function VacancyDetailPage() {
  const { source, externalId } = useParams({ from: '/vacancies/$source/$externalId' });
  const vacancyQ = useQuery({
    queryKey: ['vacancy', source, externalId],
    queryFn: () =>
      apiGet<VacancyDetail>(
        `/api/v1/vacancies/${encodeURIComponent(source)}/${encodeURIComponent(externalId)}`,
      ),
  });

  if (vacancyQ.isLoading) {
    return <p className="text-zinc-500">Loading…</p>;
  }
  if (vacancyQ.isError) {
    return <p className="text-amber-800">{(vacancyQ.error as Error).message}</p>;
  }

  const v = vacancyQ.data;
  if (!v) return null;

  const role = classifyVacancyRole(v.name);

  return (
    <div className="space-y-5">
      <Link to="/vacancies" className="text-sm font-medium text-sky-700 no-underline hover:text-sky-900">
        ← Back to vacancies
      </Link>

      <section className="rounded-2xl border border-zinc-200 bg-white p-6 shadow-sm">
        <div className="mb-3 flex flex-wrap items-center gap-2 text-xs font-medium uppercase tracking-wide text-zinc-500">
          <span>{v.source}</span>
          {role ? (
            <span className="normal-case text-sky-700">{vacancyRoleLabel[role]}</span>
          ) : null}
          <span>#{v.external_id || v.id}</span>
          <span>{v.published_at?.slice(0, 10) ?? 'date unknown'}</span>
        </div>
        <h1 className="text-2xl font-bold text-zinc-900">{v.name}</h1>
        {v.tags && v.tags.length > 0 ? (
          <div className="mt-3">
            <VacancyTags tags={v.tags} />
          </div>
        ) : null}
        <div className="mt-4 grid gap-3 text-sm text-zinc-700 sm:grid-cols-2">
          <Info label="Company" value={v.company_name ?? v.employer_name} />
          <Info label="Location" value={v.location ?? v.area_name} />
          <Info
            label="Languages"
            value={(v.language_codes?.length ?? 0) === 0 ? undefined : (v.language_codes ?? []).join(', ')}
          />
          <Info label="Salary" value={formatSalary(v)} />
        </div>
        {v.url && (
          <a
            href={v.url}
            target="_blank"
            rel="noreferrer"
            className="mt-5 inline-flex rounded-lg bg-sky-600 px-4 py-2.5 text-sm font-semibold text-white shadow-sm transition hover:bg-sky-700"
          >
            Open original vacancy
          </a>
        )}
      </section>

      {v.skills.length > 0 && (
        <section className="rounded-2xl border border-zinc-200 bg-white p-6 shadow-sm">
          <h2 className="mb-3 text-lg font-semibold text-zinc-900">Skills</h2>
          <div className="flex flex-wrap gap-2">
            {v.skills.map((skill) => (
              <span
                key={skill}
                className="rounded-full border border-sky-100 bg-sky-50 px-3 py-1 text-sm font-medium text-sky-900"
              >
                {skill}
              </span>
            ))}
          </div>
        </section>
      )}

      <section className="rounded-2xl border border-zinc-200 bg-white p-6 shadow-sm">
        <h2 className="mb-3 text-lg font-semibold text-zinc-900">Description</h2>
        <StructuredText text={v.description} empty="No description" />
      </section>

      {(v.conditions?.trim() ?? '') !== '' && (
        <section className="rounded-2xl border border-zinc-200 bg-white p-6 shadow-sm">
          <h2 className="mb-3 text-lg font-semibold text-zinc-900">Conditions & benefits</h2>
          <StructuredText text={v.conditions} />
        </section>
      )}
    </div>
  );
}

function Info({ label, value }: { label: string; value?: string | null }) {
  return (
    <div>
      <div className="text-xs font-semibold uppercase tracking-wide text-zinc-400">{label}</div>
      <div className="mt-0.5 text-zinc-900">{value || '—'}</div>
    </div>
  );
}

function formatSalary(v: VacancyDetail) {
  const cur = v.salary_currency ?? '';
  if (v.salary_from && v.salary_to) return `${fmtMoney(v.salary_from)}-${fmtMoney(v.salary_to)} ${cur}`;
  if (v.salary_from) return `from ${fmtMoney(v.salary_from)} ${cur}`;
  if (v.salary_to) return `to ${fmtMoney(v.salary_to)} ${cur}`;
  return '—';
}

function fmtMoney(v: number) {
  return new Intl.NumberFormat('ru-RU', { maximumFractionDigits: 0 }).format(v);
}
