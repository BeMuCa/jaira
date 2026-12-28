import type { Pendings } from './moves.ts';

interface Draggable {
  id: string;
}

// A filed card, or one whose move is still in flight, stays where it is.
export const canDrag = (t: Draggable, filed: boolean, pending: Pendings) =>
  !filed && !(pending[t.id] && pending[t.id].at === undefined);

// The cards of the board that can be moved. The logbook is not among them.
export function draggable(data: { tickets: Record<string, Draggable[]> }, pending: Pendings): Set<string> {
  return new Set(Object.values(data.tickets).flat().filter((t) => canDrag(t, false, pending)).map((t) => t.id));
}

export const toggle = (picked: string[], id: string) =>
  picked.includes(id) ? picked.filter((x) => x !== id) : [...picked, id];

// Shift-click: from the last picked card to this one, within its lane. An
// anchor that Esc, a refresh or a second click unpicked starts nothing.
export function range(picked: string[], lane: string[], anchor: string, id: string): string[] {
  const a = picked.includes(anchor) ? lane.indexOf(anchor) : -1;
  const b = lane.indexOf(id);
  const add = a < 0 ? [id] : lane.slice(Math.min(a, b), Math.max(a, b) + 1);
  return [...picked.filter((x) => !add.includes(x)), ...add];
}

export const prune = (picked: string[], onScreen: Set<string>) => picked.filter((id) => onScreen.has(id));

export const dragged = (id: string, picked: string[]) => (picked.includes(id) ? picked : [id]);

// The lane each card is shown in: what a move names, so that the server can
// refuse a card another session moved meanwhile.
export function lanesOf(tickets: Record<string, { id: string }[]>, ids: string[]): Record<string, string> {
  return Object.fromEntries(ids.flatMap((id) => {
    const lane = Object.keys(tickets).find((l) => tickets[l].some((t) => t.id === id));
    return lane === undefined ? [] : [[id, lane]];
  }));
}

// The question each card showed, '' for none: a move empties no other. The
// open ticket is read in its panel, which may be older than the card.
export function questionsOf(tickets: Record<string, { id: string; question?: string }[]>, ids: string[], open?: { id: string; question: string }): Record<string, string> {
  const cards = Object.values(tickets).flat();
  return Object.fromEntries(ids.map((id) => [id, (open?.id === id ? open.question : cards.find((t) => t.id === id)?.question) ?? '']));
}

interface Versioned {
  id: string;
  version?: string;
  'on-ref-only'?: boolean;
  'behind-ref'?: boolean;
}

// The version each card without a current file showed: its move is written on
// the ref, and only on that state. A card with a file names none, as a refused
// move saves the typed text into the file and its retry would refuse itself.
export function versionsOf(tickets: Record<string, Versioned[]>, ids: string[], open?: { id: string; version: string }): Record<string, string> {
  const cards = Object.values(tickets).flat();
  return Object.fromEntries(ids.flatMap((id) => {
    const t = cards.find((t) => t.id === id);
    if (!t || !(t['on-ref-only'] || t['behind-ref'])) return [];
    const v = open?.id === id ? open.version : t.version;
    return v ? [[id, v]] : [];
  }));
}
