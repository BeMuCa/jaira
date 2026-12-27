import type { BoardData, BoardLane, BoardTicket } from './types';

export interface Card {
  // Unique on the board: a ticket can be on it and in the logbook at once.
  key: string;
  ticket: BoardTicket;
  // A logbook card: read-only, drawn with the day it was filed.
  filed: boolean;
}

interface Column {
  lane: BoardLane;
  title: string;
  cards: Card[];
  // What is on the board; the logbook cards below it are history and not counted.
  count: number;
  // Empty lanes are thin strips unless the reader widened them (key z).
  thin: boolean;
}

// What is shown of the board: the filter's answer (card.hidden), and with
// needsMe only what waits for a person - a person's lane or an open question.
export interface Shown {
  needsMe?: boolean;
  open?: string; // the ticket in the panel, for stepping from it
  made?: string; // the ticket just created here
}

// The rule of the h key and the count beside Board: the card's own.
const waitsForPerson = (lane: BoardLane, t: BoardTicket) => ticketState(t, lane, false) === 'wait';

export type TicketState = '' | 'wait' | 'done' | 'work' | 'stop';

// What card and flow map say about a ticket, the first that applies: finished, a
// person is waited for, an agent at work, stopped. A person is waited for by a
// person's lane or an open question: the move that answers one empties the field.
// A session that still names a ticket never hides one of the first two, and
// nothing but a work lane has an agent at work.
export function ticketState(t: BoardTicket, lane: BoardLane, session: boolean): TicketState {
  if (t.filed !== undefined || lane.kind === 'terminal') return 'done';
  if (lane.kind === 'human' || t.question?.trim()) return 'wait';
  if (lane.kind === 'work' && (session || t.card?.band === 'agent' || t.card?.band === 'review')) return 'work';
  return lane.kind === 'parking' || t.card?.blocked ? 'stop' : '';
}

// The count ignores the text filter and the logbook. Nothing while the board
// loads (no data yet); the caller passes null for a broken repository.
export const needsMe = (d: Pick<BoardData, 'lanes' | 'tickets'> | null): number =>
  !d ? 0 : d.lanes.reduce((n, lane) => n + (d.tickets?.[lane.id] ?? []).filter((t) => waitsForPerson(lane, t)).length, 0);

// Whether a ticket of lane is on the board under show.
export const isShown = (lane: BoardLane, t: BoardTicket, show: Shown): boolean =>
  t.id === show.open || t.id === show.made || (!t.card?.hidden && (!show.needsMe || waitsForPerson(lane, t)));

// The lanes of the board as columns, in order. The logbook goes under the
// terminal lane; a ticket whose lane the board lacks is never dropped: the
// server adds a trailing unknown lane for it, drawn as '? <lane>'.
export function columns(d: Pick<BoardData, 'lanes' | 'tickets' | 'logbook'>, widen = false, show: Shown = {}): Column[] {
  const terminal = d.lanes.find((l) => l.kind === 'terminal')?.id;
  return d.lanes.map((lane) => {
    const shown = (t: BoardTicket) => isShown(lane, t, show);
    const own = (d.tickets?.[lane.id] ?? []).filter(shown);
    const cards: Card[] = own.map((ticket) => ({ key: ticket.id, ticket, filed: false }));
    if (lane.id === terminal) {
      for (const ticket of (d.logbook ?? []).filter(shown)) cards.push({ key: `log:${ticket.id}`, ticket, filed: true });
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
  if (boards.length < 2) return current === 'default' ? '' : current;
  const at = boards.indexOf(current === '' ? 'default' : current);
  const next = boards[(at + 1) % boards.length];
  return next === 'default' ? '' : next;
}
