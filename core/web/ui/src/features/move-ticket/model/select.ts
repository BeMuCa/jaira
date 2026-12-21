import type { Pendings } from './moves.ts';

interface Draggable {
  id: string;
  'on-ref-only'?: boolean;
  'behind-ref'?: boolean;
}

// A read-only card, or one whose move is still in flight, stays where it is.
export const canDrag = (t: Draggable, filed: boolean, pending: Pendings) =>
  !filed && !t['on-ref-only'] && !t['behind-ref'] && !(pending[t.id] && pending[t.id].at === undefined);

// The cards of the board that can be moved. The logbook is not among them.
export function draggable(data: { tickets: Record<string, Draggable[]> }, pending: Pendings): Set<string> {
  return new Set(Object.values(data.tickets).flat().filter((t) => canDrag(t, false, pending)).map((t) => t.id));
}

export const toggle = (picked: string[], id: string) =>
  picked.includes(id) ? picked.filter((x) => x !== id) : [...picked, id];

// Shift-click: from the last picked card to this one, within its lane.
export function range(picked: string[], lane: string[], anchor: string, id: string): string[] {
  const a = lane.indexOf(anchor);
  const b = lane.indexOf(id);
  const add = a < 0 ? [id] : lane.slice(Math.min(a, b), Math.max(a, b) + 1);
  return [...picked.filter((x) => !add.includes(x)), ...add];
}

export const prune = (picked: string[], onScreen: Set<string>) => picked.filter((id) => onScreen.has(id));

export const dragged = (id: string, picked: string[]) => (picked.includes(id) ? picked : [id]);
