// The board's cursor: which card j, k and the arrows are on. Pure; the board
// focuses that card's button, so Enter is the button's own press.
export interface CursorColumn {
  cards: { ticket: { id: string } }[];
}

export type CursorKey = 'up' | 'down' | 'left' | 'right' | 'first' | 'last';

export const isCursorKey = (k: string | null): k is CursorKey =>
  k === 'up' || k === 'down' || k === 'left' || k === 'right' || k === 'first' || k === 'last';

// The card the key leads to from id; null when nothing is shown. A cursor on a
// card that is gone, or none yet, starts at the first card.
export function move(columns: CursorColumn[], id: string, key: CursorKey): string | null {
  const full = columns.map((c) => c.cards.map((x) => x.ticket.id)).filter((c) => c.length > 0);
  if (full.length === 0) return null;
  const col = full.findIndex((c) => c.includes(id));
  if (col < 0) return full[0][0];
  const list = full[col];
  const at = list.indexOf(id);
  if (key === 'left' || key === 'right') {
    const next = full[Math.min(full.length - 1, Math.max(0, col + (key === 'left' ? -1 : 1)))];
    return next[Math.min(at, next.length - 1)];
  }
  if (key === 'first') return list[0];
  if (key === 'last') return list[list.length - 1];
  return list[Math.min(list.length - 1, Math.max(0, at + (key === 'up' ? -1 : 1)))];
}
