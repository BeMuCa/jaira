import type { Lane } from '@/entities/lane';
import type { Ticket } from '@/entities/ticket';

export interface Column {
  id: string;
  title: string;
  tickets: Ticket[];
}

// The lanes of the board as columns, in its order. A ticket in a lane the board
// does not have is never dropped: that lane follows the others as '? <lane>'.
// Open tickets are never in the terminal lane, so it is left out while empty.
export function columns(lanes: Lane[], tickets: Ticket[]): Column[] {
  const byLane = new Map<string, Ticket[]>(lanes.map((l) => [l.id, []]));
  for (const t of tickets) {
    const own = byLane.get(t.lane);
    if (own) own.push(t);
    else byLane.set(t.lane, [t]);
  }
  const known = new Map(lanes.map((l) => [l.id, l]));
  return [...byLane]
    .filter(([id, own]) => own.length > 0 || known.get(id)?.kind !== 'terminal')
    .map(([id, own]) => ({ id, title: known.get(id)?.name ?? `? ${id || 'no lane'}`, tickets: own }));
}
