import type { Ticket } from '@/entities/ticket';
import { localDay } from '../../../shared/lib/time.ts';

// Where the place filter puts a ticket. A ticket only on its ref is on the
// board for everybody who fetches; a rejected one is apart from the archive
// it lies in.
export type Where = 'board' | 'logbook' | 'archive' | 'rejected';

export const WHERES: Where[] = ['board', 'logbook', 'archive', 'rejected'];

export function whereOf(t: Pick<Ticket, 'place' | 'rejected'>): Where {
  if (t.place === 'logbook') return 'logbook';
  if (t.place === 'archive') return t.rejected ? 'rejected' : 'archive';
  return 'board';
}

// Which date the from-to range reads.
export type DateField = 'created' | 'updated' | 'filed';

// One value picked in a lane, tag, person or where filter: the ticket must
// carry it, or, with not, must not.
export interface Chip {
  value: string;
  not: boolean;
}

// The filters that take chips. Each name is its key in the address; the
// values it excludes go under not-<name>.
const CHIPPED = ['lane', 'tag', 'person', 'where', 'key'] as const;

// What the page filters by. Every field set narrows the list further: the
// filters are ANDed, as 'jaira list' ANDs its flags. Within one chipped filter
// the values a ticket must carry are ORed, and every excluded one is ANDed on.
export interface Filter {
  // Substring of the title, the goal or the id, any case.
  q: string;
  lane: Chip[];
  tag: Chip[];
  // Creator, assignee or whoever changed it last.
  person: Chip[];
  // Board, logbook, archive or rejected. None picked shows what the board
  // shows: open tickets, and the filed ones only inside their epic.
  where: Chip[];
  // The key of a task in another system: the ticket counts towards an epic
  // carrying it. Keys compare in any case.
  key: Chip[];
  date: DateField;
  // yyyy-mm-dd, both ends included; empty is open.
  from: string;
  to: string;
}

export const emptyFilter = (): Filter => ({ q: '', lane: [], tag: [], person: [], where: [], key: [], date: 'created', from: '', to: '' });

const DATES: DateField[] = ['created', 'updated', 'filed'];

// The filter lives in the address, so a link shows the same list.
export function fromQuery(search: string): Filter {
  const p = new URLSearchParams(search);
  const f = emptyFilter();
  f.q = p.get('q') ?? '';
  // ?lane=x from before the chips reads as one value the ticket must carry.
  for (const k of CHIPPED) {
    for (const v of p.getAll(k)) f[k] = addChip(f[k], v);
    for (const v of p.getAll(`not-${k}`)) f[k] = addChip(f[k], v, true);
  }
  const date = p.get('date') as DateField;
  if (DATES.includes(date)) f.date = date;
  f.from = p.get('from') ?? '';
  f.to = p.get('to') ?? '';
  // ?all=1 is the switch from before the place filter: every place.
  if (p.get('all') === '1') for (const w of WHERES) f.where = addChip(f.where, w);
  return f;
}

// Only what is set goes into the address; an unfiltered page keeps a bare one.
export function toQuery(f: Filter): string {
  const p = new URLSearchParams();
  if (f.q) p.set('q', f.q);
  for (const k of CHIPPED) {
    for (const c of f[k]) p.append(c.not ? `not-${k}` : k, c.value);
  }
  for (const k of ['from', 'to'] as const) {
    if (f[k]) p.set(k, f[k]);
  }
  if ((f.from || f.to) && f.date !== 'created') p.set('date', f.date);
  const s = p.toString();
  return s ? `?${s}` : '';
}

// Whether anything narrows the list.
export const narrows = (f: Filter) =>
  !!(f.q || f.lane.length || f.tag.length || f.person.length || f.where.length || f.key.length || f.from || f.to);

// Whether the page has to ask the server for the filed tickets too: a place
// is picked that is not the board, or one is excluded, which leaves others.
export const wantsFiled = (f: Filter) => f.where.some((c) => c.not || c.value !== 'board');

// A value picked once more is not a second chip: it keeps the place it has.
export const addChip = (chips: Chip[], value: string, not = false): Chip[] =>
  chips.some((c) => c.value === value) ? chips : [...chips, { value, not }];

export const toggleChip = (chips: Chip[], value: string): Chip[] =>
  chips.map((c) => (c.value === value ? { ...c, not: !c.not } : c));

export const removeChip = (chips: Chip[], value: string): Chip[] => chips.filter((c) => c.value !== value);

// Whether a ticket carrying these values passes the chips: one of the wanted
// ones, when any are wanted, and none of the excluded.
function passes(chips: Chip[], carried: (string | undefined)[]): boolean {
  const wanted = chips.filter((c) => !c.not);
  if (wanted.length && !wanted.some((c) => carried.includes(c.value))) return false;
  return !chips.some((c) => c.not && carried.includes(c.value));
}

// The local day of an RFC 3339 time, comparable as a string with the
// range's yyyy-mm-dd.
function day(iso: string | undefined): string {
  if (!iso) return '';
  const d = new Date(iso);
  return isNaN(d.getTime()) ? '' : localDay(d);
}

const dateOf = (t: Ticket, f: DateField) => day(f === 'created' ? t.created_at : f === 'updated' ? t.updated_at : t.filed_at);

// The key chips against keys carried, both in one case.
const passesKeys = (f: Filter, keys: string[]) =>
  passes(
    f.key.map((c) => ({ ...c, value: c.value.toUpperCase() })),
    keys.map((k) => k.toUpperCase()),
  );

// Whether an epic carrying these keys stays in the list: a key filter shows
// the epics of that key, not every epic that shares a ticket with one.
export const epicPasses = (keys: string[], f: Filter) => passesKeys(f, keys);

// keys are those of every epic the ticket counts towards; the page knows
// them, the ticket does not carry them.
export function matches(t: Ticket, f: Filter, keys: string[] = []): boolean {
  if (!passesKeys(f, keys)) return false;
  if (f.q) {
    const q = f.q.toLowerCase();
    if (![t.title, t.goal ?? '', t.handle, t.id].some((s) => s.toLowerCase().includes(q))) return false;
  }
  if (!passes(f.lane, [t.lane])) return false;
  if (!passes(f.tag, t.tags ?? [])) return false;
  if (!passes(f.person, [t.creator, t.assignee, t.updated_by])) return false;
  if (!passes(f.where, [whereOf(t)])) return false;
  if (f.from || f.to) {
    // A ticket with no such date (never filed, or filed before it was
    // recorded) is outside every range.
    const d = dateOf(t, f.date);
    if (!d || (f.from && d < f.from) || (f.to && d > f.to)) return false;
  }
  return true;
}

// The values the dropdowns offer: what the tickets on the page carry.
export function choices(tickets: Ticket[]) {
  const lanes = new Set<string>();
  const tags = new Set<string>();
  const people = new Set<string>();
  for (const t of tickets) {
    if (t.lane) lanes.add(t.lane);
    for (const g of t.tags ?? []) tags.add(g);
    for (const p of [t.creator, t.assignee, t.updated_by]) if (p) people.add(p);
  }
  const sorted = (s: Set<string>) => [...s].sort((a, b) => a.localeCompare(b));
  return { lanes: sorted(lanes), tags: sorted(tags), people: sorted(people) };
}

export const DATE_WORDS: Record<DateField, string> = { created: 'created', updated: 'last changed', filed: 'filed away' };

// One thing that narrows the page, and the filter without it: what the chips
// beside the closed Filters menu show and take away.
export interface Condition {
  id: string;
  text: string;
  without: Filter;
}

export function conditions(f: Filter): Condition[] {
  const out: Condition[] = [];
  if (f.q) out.push({ id: 'q', text: `search: ${f.q}`, without: { ...f, q: '' } });
  for (const k of CHIPPED) {
    for (const c of f[k]) {
      out.push({ id: `${k}=${c.value}`, text: `${c.not ? 'not ' : ''}${k}: ${c.value}`, without: { ...f, [k]: removeChip(f[k], c.value) } });
    }
  }
  if (f.from || f.to) {
    const range = [f.from && `from ${f.from}`, f.to && `to ${f.to}`].filter(Boolean).join(' ');
    out.push({ id: 'date', text: `${DATE_WORDS[f.date]}: ${range}`, without: { ...f, date: 'created', from: '', to: '' } });
  }
  return out;
}
