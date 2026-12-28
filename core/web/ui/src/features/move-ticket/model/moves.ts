// What a move is, apart from the page: the wire types of POST tickets/move,
// the optimistic overlay and what a retry sends. No rule of the gate is here;
// the page asks only for what a refusal names in needs.
interface Refusal {
  refused: { message: string }[];
  force_allowed: boolean;
  needs: string[];
}

export interface MoveResult {
  id: string;
  moved: boolean;
  refusal?: Refusal;
  overrode?: { message: string }[];
  trim_error?: string;
  fetch_error?: string;
  // Tickets this move wrote that could not be queued for the remote.
  not_queued?: string;
  error?: string;
  // What the single move would have answered.
  status?: number;
  // The ticket left the lane from names.
  elsewhere?: boolean;
  // Set here: what rejected the last retry of a refusal that is kept.
  rejected?: string;
  ticket?: { updated_at?: string };
}

export type Values = Record<string, string>;

export interface MoveInput {
  ids: string[];
  to: string;
  // The lane each ticket was shown in when the person acted.
  from: Record<string, string>;
  // The question each card showed then, '' for none.
  shown: Record<string, string>;
  // The version each card without a current file showed.
  version: Record<string, string>;
  force?: boolean;
  [field: string]: unknown;
}

// A moved card the board does not show yet. at is the ticket's updated_at of
// the server's answer, absent while the move is in flight; seen counts the
// board answers since.
export interface Pending {
  to: string;
  at?: string;
  seen: number;
}

export type Pendings = Record<string, Pending>;

interface Tickets {
  tickets: Record<string, { id: string; status?: string; updated_at?: unknown }[]>;
}

export function overlay<D extends Tickets>(data: D, pending: Pendings): D {
  if (!Object.keys(pending).length) return data;
  const moved: Tickets['tickets'] = {};
  const tickets: Tickets['tickets'] = {};
  for (const [lane, list] of Object.entries(data.tickets)) {
    tickets[lane] = list.filter((t) => {
      const p = pending[t.id];
      if (!p || p.to === lane) return true;
      (moved[p.to] ??= []).push({ ...t, status: p.to });
      return false;
    });
  }
  for (const [lane, list] of Object.entries(moved)) tickets[lane] = [...list, ...(tickets[lane] ?? [])];
  return { ...data, tickets };
}

// The moves the server has answered. What the page says of a ticket's lane
// counts these only: one still out may yet be refused or fail.
export const answered = (pending: Pendings): Pendings =>
  Object.fromEntries(Object.entries(pending).filter(([, p]) => p.at !== undefined));

// Called once per new board answer. updated_at need not differ between two
// lanes, so an equal time in another lane may be the old answer; one load is in flight at most,
// so the second answer since the move is fresh whatever it says.
export function settled(pending: Pendings, data: Tickets): Pendings {
  const out: Pendings = {};
  for (const [id, p] of Object.entries(pending)) {
    if (p.at === undefined) {
      out[id] = p;
      continue;
    }
    const lane = Object.keys(data.tickets).find((l) => data.tickets[l].some((t) => t.id === id));
    if (lane === undefined || p.seen >= 1) continue;
    const at = Date.parse(String(data.tickets[lane].find((t) => t.id === id)!.updated_at));
    const then = Date.parse(p.at);
    if (at > then || (at === then && lane === p.to)) continue;
    out[id] = { ...p, seen: p.seen + 1 };
  }
  return out;
}

// One request of a retry: the tickets that share a body, and that body.
export interface Group {
  ids: string[];
  body: Record<string, string | boolean>;
}

// What a retried ticket shows now. An answer that is not a new refusal keeps
// the old one, and with it the fields, Retry and Force: typed text is only
// dropped where a retry makes no sense, a ticket that moved meanwhile or is
// gone (404). A new refusal carries its own.
export function merge(old: MoveResult, now: MoveResult): MoveResult {
  if (!old.refusal || now.refusal || !now.error || now.status === 404 || now.elsewhere) return now;
  return { ...now, refusal: old.refusal, rejected: now.error };
}

export function neededFields(results: MoveResult[], asked: Record<string, string[]>): string[] {
  return [...new Set(results.flatMap((r) => (r.refusal ? [...(asked[r.id] ?? []), ...r.refusal.needs] : [])))];
}

export const ready = (names: string[], values: Values) => names.every((n) => !!values[n]?.trim());

// The requests of a retry. One body serves all its ids, so tickets are grouped
// by the fields ever asked of them (remembered in asked, which this updates):
// a note never lands on a ticket that needed none, and a later refusal that no
// longer names it does not lose it.
export function retries(
  results: MoveResult[], asked: Record<string, string[]>, values: Values, force: boolean,
): Group[] {
  const groups = new Map<string, Group>();
  for (const r of results) {
    if (!r.refusal) continue;
    const names = (asked[r.id] = [...new Set([...(asked[r.id] ?? []), ...r.refusal.needs])].sort());
    if (force && !r.refusal.force_allowed) continue;
    let g = groups.get(names.join());
    if (!g) {
      g = { ids: [], body: { force } };
      for (const n of names) if (values[n]?.trim()) g.body[n] = values[n].trim();
      groups.set(names.join(), g);
    }
    g.ids.push(r.id);
  }
  return [...groups.values()];
}

// A refusal kept over a re-read that found another version lists the rules of a
// ticket that is gone: no override of it, the next press lists them anew.
export const reread = (r: MoveResult, before?: string, now?: string): MoveResult =>
  before === now || !r.refusal ? r : { ...r, refusal: { ...r.refusal, force_allowed: false } };

export const worthTelling = (results: MoveResult[], pushError = '') =>
  !!pushError || results.some((r) => r.refusal || r.error || r.trim_error || r.fetch_error || r.not_queued);

// Nothing to do for this card: it was in the lane when the person looked and
// still is. from is what they saw, now what the board shows.
export const there = (from: Record<string, string>, now: Record<string, string>, to: string, id: string) =>
  from[id] === to && now[id] === to;

// The cards of a move that asks for another lane: those that may go, and those
// that may not any more (gone, read-only, a move still out). A card that changed
// lanes meanwhile goes too, naming the lane seen: the server refuses it.
export function split(from: Record<string, string>, now: Record<string, string>, to: string, free: Set<string>) {
  const elsewhere = Object.keys(from).filter((id) => !there(from, now, to, id));
  return { going: elsewhere.filter((id) => free.has(id)), left: elsewhere.filter((id) => !free.has(id)) };
}

// What the toast says of an answer that needs no dialog. Only a moved ticket is
// ever counted as moved; '' when there is nothing true to say.
export function movedText(results: MoveResult[], lane: string, name: (id: string) => string): string {
  const moved = results.filter((r) => r.moved);
  const list = moved.length ? moved : results.filter((r) => !r.error && !r.refusal);
  if (!list.length) return '';
  const what = list.length === 1 ? name(list[0].id) : `${list.length} tickets`;
  if (moved.length) return `${what} moved to ${lane}`;
  return `${what} ${list.length === 1 ? 'is' : 'are'} already in ${lane}`;
}

// The refusals a newer read gets past: the ticket was written since, or lost
// its current file. A gate refusal wrote nothing and keeps the version.
export const rereads = (results: MoveResult[]) => results.filter((r) => r.status === 409 && !r.elsewhere && !r.refusal).map((r) => r.id);
