import type { Lane } from '@/entities/lane';
import type { Ticket } from '@/entities/ticket';

interface Column {
  id: string;
  title: string;
  tickets: Ticket[];
}

// The lanes of the board as columns, in its order, titled by their id as every
// badge and the lane filter say it. A ticket in a lane the board does not have
// is never dropped: those lanes follow by name, as '<lane> (<board>)' where the
// ticket runs on another board, else as '? <lane>'. Open tickets are never in
// the terminal lane, so it is left out while empty.
export function columns(lanes: Lane[], tickets: Ticket[]): Column[] {
  const byLane = new Map<string, Ticket[]>();
  for (const t of tickets) {
    const own = byLane.get(t.lane);
    if (own) own.push(t);
    else byLane.set(t.lane, [t]);
  }
  const known = lanes
    .map((l) => ({ id: l.id, title: l.id, tickets: byLane.get(l.id) ?? [] }))
    .filter((c, i) => c.tickets.length > 0 || lanes[i].kind !== 'terminal');
  const ids = new Set(lanes.map((l) => l.id));
  const unknown = [...byLane.keys()].filter((id) => !ids.has(id)).sort((a, b) => a.localeCompare(b));
  return [...known, ...unknown.map((id) => ({ id, title: strange(id, byLane.get(id)!), tickets: byLane.get(id)! }))];
}

function strange(id: string, tickets: Ticket[]): string {
  const boards = [...new Set(tickets.map((t) => t.board ?? ''))].sort();
  return id && boards.every((b) => b) ? `${id} (${boards.join(', ')})` : `? ${id || 'no lane'}`;
}
