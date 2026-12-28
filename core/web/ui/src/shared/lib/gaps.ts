// A review gap is one line that starts with its class (the review lane's
// contract): "blocker:", "note: edge:", "note: limit:" or "note: elsewhere:".
// A line without one reads as an edge, as in the terminal; "none" says the
// reviewer looked and found nothing, so it has no class at all.
export type GapClass = 'blocker' | 'edge' | 'limit' | 'elsewhere';

export interface Gap {
  cls: GapClass | '';
  text: string;
}

const HEAD = /^(?:blocker|note\s*:\s*(edge|limit|elsewhere))\b\s*:?\s*/i;

export function gapOf(line: string): Gap {
  const text = line.trim();
  if (text.toLowerCase() === 'none') return { cls: '', text };
  const m = HEAD.exec(text);
  if (!m) return { cls: 'edge', text };
  return { cls: (m[1] ?? 'blocker').toLowerCase() as GapClass, text: text.slice(m[0].length) || text };
}

// Lines are read one by one; blank ones and a CRLF's carriage returns are not gaps.
export const gapsOf = (field: string): Gap[] =>
  field.split(/\r?\n/).filter((l) => l.trim() !== '').map(gapOf);
