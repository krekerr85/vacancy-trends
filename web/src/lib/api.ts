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

export type VacancyRow = {
  id: number;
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
  language_code: string;
};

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
