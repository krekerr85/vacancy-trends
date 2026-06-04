export type VacancyRole = 'frontend' | 'backend' | 'fullstack';

/** Classify vacancy title into stack role (RU + EN keywords). */
export function classifyVacancyRole(title: string): VacancyRole | null {
  const t = title.toLowerCase();

  if (/\bfull[\s-]?stack\b|fullstack|фулстек|\bfull\s+stack\b/.test(t)) {
    return 'fullstack';
  }

  const front =
    /\bfront[\s-]?end\b|фронтенд|фронт[\s-]?end\b/.test(t) ||
    (/\b(react|vue\.?js|angular|next\.?js|nuxt|svelte)\b/.test(t) && !/\bback[\s-]?end\b/.test(t));

  const back = /\bback[\s-]?end\b|бэкенд|бекенд|\bbackend\b/.test(t);

  if (front && back) return 'fullstack';
  if (front) return 'frontend';
  if (back) return 'backend';

  return null;
}

export const vacancyRoleLabel: Record<VacancyRole, string> = {
  frontend: 'frontend',
  backend: 'backend',
  fullstack: 'fullstack',
};
