const tagClass =
  'inline-flex shrink-0 items-center rounded border px-1.5 py-0.5 text-xs font-medium leading-snug';

const tagShortLabel: Record<string, string> = {
  'Удалёнка': 'Удал.',
  'Полная занятость': 'Полная',
  'Гибкий график': 'Гибкий',
  'Сменный график': 'Смена',
  'Без опыта': 'Без оп.',
  '1–3 года': '1–3',
  '3–6 лет': '3–6',
  '6+ лет': '6+',
  'Только РФ': 'Только РФ',
};

const tagStyles: Record<string, string> = {
  'Удалёнка': 'border-emerald-200 bg-emerald-50 text-emerald-800',
  Гибрид: 'border-violet-200 bg-violet-50 text-violet-800',
  'Гибкий график': 'border-violet-200 bg-violet-50 text-violet-700',
  Офис: 'border-zinc-200 bg-zinc-50 text-zinc-700',
  Вахта: 'border-amber-200 bg-amber-50 text-amber-800',
  'Сменный график': 'border-amber-200 bg-amber-50 text-amber-800',
  'Полная занятость': 'border-sky-200 bg-sky-50 text-sky-800',
  Частичная: 'border-sky-200 bg-sky-50 text-sky-700',
  Проект: 'border-sky-200 bg-sky-50 text-sky-700',
  Стажировка: 'border-sky-200 bg-sky-50 text-sky-700',
  'Без опыта': 'border-lime-200 bg-lime-50 text-lime-800',
  '1–3 года': 'border-lime-200 bg-lime-50 text-lime-800',
  '3–6 лет': 'border-lime-200 bg-lime-50 text-lime-800',
  '6+ лет': 'border-lime-200 bg-lime-50 text-lime-800',
  РФ: 'border-rose-200 bg-rose-50 text-rose-800',
  'Только РФ': 'border-rose-300 bg-rose-100 text-rose-900',
};

function tagStyle(tag: string) {
  return tagStyles[tag] ?? 'border-zinc-200 bg-zinc-50 text-zinc-700';
}

type VacancyTagsProps = {
  tags?: string[];
  /** compact: single-line ellipsis row for table cells */
  compact?: boolean;
  /** short: abbreviated labels (table) */
  short?: boolean;
  max?: number;
};

function tagLabel(tag: string, short?: boolean) {
  if (short && tagShortLabel[tag]) return tagShortLabel[tag];
  return tag;
}

export function VacancyTags({ tags, compact = false, short = false, max }: VacancyTagsProps) {
  if (!tags?.length) {
    return compact ? <span className="text-zinc-400">—</span> : null;
  }
  const shown = max && max > 0 ? tags.slice(0, max) : tags;
  const rest = max && max > 0 ? tags.length - shown.length : 0;

  if (compact) {
    return (
      <span className="flex max-w-full flex-wrap gap-0.5" title={tags.join(' · ')}>
        {shown.map((tag) => (
          <span key={tag} className={`${tagClass} ${tagStyle(tag)}`}>
            {tagLabel(tag, short)}
          </span>
        ))}
        {rest > 0 ? <span className="self-center text-xs text-zinc-500">+{rest}</span> : null}
      </span>
    );
  }

  return (
    <div className="flex flex-wrap gap-1.5">
      {tags.map((tag) => (
        <span key={tag} className={`${tagClass} ${tagStyle(tag)}`}>
          {tag}
        </span>
      ))}
    </div>
  );
}
