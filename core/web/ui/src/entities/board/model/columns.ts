import type { BoardData, BoardLane, BoardTicket } from './types';

export interface Card {
  // Unique on the board: a ticket can be on it and in the logbook at once.
  key: string;
  ticket: BoardTicket;
  // A logbook card: read-only, drawn with the day it was filed.
  filed: boolean;
}

export interface Column {
  lane: BoardLane;
  title: string;
  cards: Card[];
  // What is on the board; the logbook cards below it are history and not counted.
  count: number;
  // Empty lanes are thin strips unless the reader widened them (key z).
  thin: boolean;
}

// The lanes of the board as columns, in order. The logbook goes under the
// terminal lane; a ticket whose lane is not in the list is never dropped: it
// gets a trailing column of its own, as the terminal board draws it.
export function columns(d: Pick<BoardData, 'lanes' | 'tickets' | 'logbook'>, widen = false): Column[] {
  const lanes = [...d.lanes];
  const known = new Set(lanes.map((l) => l.id));
  for (const id of Object.keys(d.tickets ?? {}).sort()) {
    if (!known.has(id) && (d.tickets[id]?.length ?? 0) > 0) {
      lanes.push({ id, name: id, kind: 'work', unknown: true });
    }
  }
  const terminal = lanes.find((l) => l.kind === 'terminal')?.id;
  return lanes.map((lane) => {
    const own = d.tickets?.[lane.id] ?? [];
    const cards: Card[] = own.map((ticket) => ({ key: ticket.id, ticket, filed: false }));
    if (lane.id === terminal) {
      for (const ticket of d.logbook ?? []) cards.push({ key: `log:${ticket.id}`, ticket, filed: true });
    }
    return {
      lane,
      title: lane.unknown ? `? ${lane.name}` : lane.name,
      cards,
      count: own.length,
      thin: !widen && cards.length === 0,
    };
  });
}

// The board the b key goes to: the next in the list, the first after the
// last. The list leads with "default", which the address spells ''.
export function nextBoard(boards: string[], current: string): string {
  if (boards.length < 2) return current;
  const at = boards.indexOf(current === '' ? 'default' : current);
  const next = boards[(at + 1) % boards.length];
  return next === 'default' ? '' : next;
}
