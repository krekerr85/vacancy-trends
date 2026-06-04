const sectionHeaderRE =
  /^(Требования|Обязанности|Условия|Условия работы|Задачи|Что предстоит|Мы предлагаем|Что мы предлагаем|Будет плюсом|От нас|Предлагаем)(\s*:)?\s*$/i;

/** Renders plain text with paragraph breaks, section headers, and bullet lists. */
export function StructuredText({ text, empty = '—' }: { text?: string | null; empty?: string }) {
  const trimmed = text?.trim();
  if (!trimmed) {
    return <p className="text-zinc-500">{empty}</p>;
  }
  const blocks = trimmed.split(/\n\n+/).filter((b) => b.trim() !== '');

  return (
    <div className="space-y-4 leading-relaxed text-zinc-700">
      {groupBlocks(blocks).map((group, i) => {
        if (group.type === 'list') {
          return (
            <ul key={i} className="list-disc space-y-1.5 pl-5">
              {group.items.map((item, j) => (
                <li key={j}>{item}</li>
              ))}
            </ul>
          );
        }

        if (group.type === 'header') {
          return (
            <div key={i}>
              <h3 className="mb-2 text-sm font-semibold uppercase tracking-wide text-zinc-900">
                {group.title}
              </h3>
              {group.body ? <p className="whitespace-pre-wrap">{group.body}</p> : null}
            </div>
          );
        }

        return (
          <p key={i} className="whitespace-pre-wrap">
            {group.text}
          </p>
        );
      })}
    </div>
  );
}

type BlockGroup =
  | { type: 'paragraph'; text: string }
  | { type: 'header'; title: string; body: string }
  | { type: 'list'; items: string[] };

function groupBlocks(blocks: string[]): BlockGroup[] {
  const out: BlockGroup[] = [];
  let listBuf: string[] = [];

  const flushList = () => {
    if (listBuf.length > 0) {
      out.push({ type: 'list', items: [...listBuf] });
      listBuf = [];
    }
  };

  for (const block of blocks) {
    const trimmed = block.trim();
    if (!trimmed) continue;

    if (/^[-•–—]\s/.test(trimmed)) {
      listBuf.push(trimmed.replace(/^[-•–—]\s*/, ''));
      continue;
    }
    flushList();

    const lines = trimmed.split('\n').filter((l) => l.trim() !== '');
    const first = lines[0]?.trim() ?? '';
    if (sectionHeaderRE.test(first)) {
      out.push({
        type: 'header',
        title: first.replace(/:$/, '').trim(),
        body: lines.slice(1).join('\n').trim(),
      });
      continue;
    }

    out.push({ type: 'paragraph', text: trimmed });
  }
  flushList();
  return out;
}
