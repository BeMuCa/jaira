// The Overview's Summary: where the project stands for somebody who was away,
// in four parts of short sentences. jaira web reads the facts from files, so
// they are there without a session on the computer.
import { ageOf } from './overview.ts';
import type { Seen } from './visit.ts';

interface Entry { at: string; kind: string; tickets: string[]; text: string; ref?: string }
export interface Event extends Entry { line: number; lane_kind?: string }
interface Question { ticket?: string; question: string; asked?: string }
export interface Written { state: string; line: string; needed: string[]; next: string; if_yes: string; if_no: string; written_at: string }

// POST /api/summary.
export interface Summary {
  at: string;
  written: Written | null;
  now: Entry | null;
  next: Entry | null;
  working: { handle: string; title: string; lane: string }[];
  // null where the journal could not be read.
  lines: number | null;
  events: Event[];
  is_cut: boolean;
  questions: Question[];
  problems: string[];
}

// How many lines the second part has: it is read in one glance. Older ones
// fill it up to LEAST when little is new.
const MOST = 7;
const LEAST = 3;

interface Line { key: string; at: string; tickets: string; text: string; isNew: boolean }
interface Happened { lines: Line[]; more: string }

const STATES: Record<string, string> = { working: 'Working', waiting: 'Waiting for you', stuck: 'Stuck' };

// A sentence and how old it is; the newest one counts, whoever wrote it.
export interface Said { text: string; tickets: string; age: string }
const said = (text: string, at: string, now: number, tickets: readonly string[] = []): Said => ({ text, tickets: tickets.join(', '), age: ageOf(Date.parse(at), now) });
const isLater = (e: Entry | null, w: Written | null): e is Entry => e !== null && (w === null || Date.parse(e.at) > Date.parse(w.written_at));

export function nowOf({ written: w, now: e }: Summary, now: number): Said | undefined {
  if (isLater(e, w)) return said(e.text, e.at, now, e.tickets);
  return w === null ? undefined : said(`${STATES[w.state] ?? w.state}: ${w.line}`, w.written_at, now);
}

export function nextOf({ written: w, next: e }: Summary, now: number): Said | undefined {
  if (isLater(e, w)) return said(e.text, e.at, now, e.tickets);
  return w === null ? undefined : said(w.next, w.written_at, now);
}

export function sentenceOf(e: Event): string {
  switch (e.kind) {
    case 'decided': return `Decided: ${e.text}`;
    case 'accepted': return `Accepted by the teamlead, you were away: ${e.text}`;
    case 'stuck': return `Stuck: ${e.text}`;
    case 'merged': return `Merged ${e.ref}: ${e.text}`;
    case 'release': return e.text === '' || e.text === e.ref ? `Released ${e.ref}` : `Released ${e.ref}: ${e.text}`;
    case 'lane': switch (e.lane_kind) {
      case 'terminal': return `Finished: ${e.text}`;
      case 'human': return `Waits for a person: ${e.text}`;
      case 'parking': return `Blocked: ${e.text}`;
      default: return `Left the board: ${e.text}`;
    }
    default: return e.text;
  }
}

// What happened, the newest first: everything new up to MOST lines, and older
// ones where fewer than LEAST are new. before: what was seen the last time,
// undefined on a first visit, when nothing is marked.
export function happened({ events, lines, is_cut }: Summary, before: Seen | undefined): Happened {
  // Fewer lines than were seen: the journal was started over.
  const seen = before === undefined ? Infinity : lines !== null && before.lines > lines ? 0 : before.lines;
  const isNew = (e: Event) => e.line > seen;
  const news = events.filter(isNew);
  const shown = new Set([...news, ...events.filter((e) => !isNew(e))].slice(0, before === undefined ? MOST : Math.min(MOST, Math.max(LEAST, news.length))));
  const left = news.length - MOST;
  return {
    lines: events.filter((e) => shown.has(e)).map((e) => ({ key: `${e.line}`, at: e.at, tickets: e.tickets.join(', '), text: sentenceOf(e), isNew: isNew(e) })),
    more: left > 0 ? `and ${left}${is_cut && news.length === events.length ? '+' : ''} more` : '',
  };
}

// New since the last visit, by the time something came to the person.
export const isSince = (at: string | undefined, before: Seen | undefined) => before !== undefined && at !== undefined && Date.parse(at) > before.at;

// The first few of a list, and how many it has beyond them.
const FEW = 3;
export const few = <T>(list: readonly T[]) => ({ first: list.slice(0, FEW), more: Math.max(0, list.length - FEW) });
