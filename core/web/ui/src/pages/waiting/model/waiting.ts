// What the cockpit's Acceptance pane says about a ticket, for the page. The
// rules are the cockpit's own functions, imported and not rewritten: a light
// that is green here and yellow in the terminal would be worse than none. A
// change to them makes the committed build stale, which CI reports.
import {
  decisionsOf, explanationNotes, explanationOf, gapItems, huntOf, lightOf, NOTE_MARK, seenItemsOf, snapshotOf, storyOf, turnOf, waitsForAnswer,
  type GapItem, type Light, type NoteClass, type SeenItem,
} from '../../../../../../mod/builtin/jaira-cockpit/hooks/board.ts';
import { t } from '../../../../../../mod/builtin/jaira-cockpit/hooks/texts.ts';

export { NOTE_MARK };
export type { GapItem, NoteClass };

// GET /api/waiting: lanes and tickets as 'jaira lanes --json' and 'jaira show
// --json' print them, the longest waiting ticket first.
export interface Answer {
  me: string;
  lanes: Record<string, unknown[]>;
  tickets: { board: string; commit?: string; stand?: string; ticket: { id: string; handle: string; updated_at?: string | null } & Record<string, unknown> }[];
  problems: string[];
}

export interface Card {
  // The ticket's whole id: two tickets may end in the same six characters.
  key: string;
  id: string;
  board: string;
  lane: string;
  title: string;
  // How often it lay here for acceptance, and why it last went back.
  round: number;
  lastBack: string;
  since?: string;
  light: Light;
  goal: string;
  what: string;
  why: string;
  // The question it waits on; isAsking when that comes before any acceptance.
  question: string;
  isAsking: boolean;
  dod: { done: number; superseded: number; total: number };
  hunt: string;
  // What nobody checked, and why, for a ticket on the short path; else null.
  shortPath: { left: string; why: string } | null;
  verdict: string;
  notes: GapItem[];
  // The review's notes were rewritten by a later lane and not kept.
  notesLost: boolean;
  recommendation: string;
  // Where an accept takes it, null where nowhere, and whether that ends it.
  acceptTo: string | null;
  acceptEnds: boolean;
  // The definition-of-done items only a person ticks; none while it asks.
  seen: SeenItem[];
  // The ticket as shown, which a decision is about.
  commit: string;
  stand: string;
}

// The order the Acceptance pane lists its notes in: what stops the ticket first.
export const CLASS_ORDER: readonly NoteClass[] = ['blocker', 'edge', 'limit', 'elsewhere'];

export function cardsOf(answer: Answer): Card[] {
  return answer.tickets.flatMap(({ board, commit = '', stand = '', ticket }) => {
    const show = JSON.stringify(ticket);
    const lanes = JSON.stringify({ lanes: answer.lanes[board] ?? [] });
    const w = snapshotOf(lanes, JSON.stringify({ tickets: [ticket] }), [], [], [answer.me], board || undefined).waiting[0];
    const story = storyOf(show);
    if (w === undefined || story === undefined) return [];
    const explain = explanationNotes(show)?.text;
    const notes = w.gaps.trim() === '' ? [] : gapItems(w.gaps, explain, decisionsOf(show));
    notes.sort((a, b) => CLASS_ORDER.indexOf(a.cls) - CLASS_ORDER.indexOf(b.cls));
    const hunt = huntOf(show);
    return [{
      key: ticket.id, id: w.id, board, lane: w.lane, title: w.title, ...turnOf(show, w.questionLanes), since: ticket.updated_at ?? undefined,
      light: lightOf(w, hunt, notes.map((n) => n.cls)),
      goal: story.goal, what: story.what, why: story.why,
      question: w.question, isAsking: waitsForAnswer(w),
      dod: story.dod, hunt: t.huntOnHead(hunt?.state ?? ''), verdict: w.verdict,
      shortPath: w.shortPath === undefined ? null : { left: t.notChecked(w.shortPath.name, w.shortPath.notChecked), why: w.shortPath.why },
      notes, notesLost: !w.findingsKnown, recommendation: recommendationOf(explain),
      acceptTo: w.acceptTo, acceptEnds: w.acceptEnds, seen: waitsForAnswer(w) ? [] : seenItemsOf(show), commit, stand,
    }];
  });
}

// The recommendation an explain: note ends in, "Recommendation: 2 - why", with
// the option its number names written out.
export function recommendationOf(explain: string | undefined): string {
  if (explain === undefined) return '';
  const line = explain.split('\n').map((l) => l.trim()).find((l) => /^(?:empfehlung|recommendation)\s*:/i.test(l));
  if (line === undefined) return '';
  const said = line.slice(line.indexOf(':') + 1).trim();
  const { options, recommended } = explanationOf(explain);
  const option = options.find((o) => o.key === recommended);
  if (option === undefined) return said;
  const why = said.replace(/^\(?\w\)?\s*[-–—:.,]*\s*/, '');
  return why === '' ? option.text : `${option.text} — ${why}`;
}

export type Show = 'all' | 'acceptance' | 'questions';
export const passes = (c: Card, show: Show) => show === 'all' || (show === 'questions') === (c.question !== '');

// The light and its first reason, as the Acceptance pane writes them.
export function lightText({ color, reasons }: Light, tr = (text: string) => text): string {
  const first = reasons[0];
  return `${t.light[color]}: ${first === undefined ? t.lightAccept : tr(t.lightReason(first))}${reasons.length > 1 ? t.lightMore(reasons.length - 1) : ''}`;
}

export const roundText = (round: number) => t.round(round);
export const LAST_BACK = t.lastBack;
export const dodText = ({ done, superseded, total }: Card['dod']) => (total === 0 ? 'no DoD checklist' : t.dodCount(done, total, superseded));

// How long ago, to the minute below an hour: a phone is looked at often.
export function waited(iso: string | undefined, now: number): string {
  if (iso === undefined) return '';
  const min = Math.max(0, Math.floor((now - Date.parse(iso)) / 60_000));
  if (min < 60) return `${min} min`;
  return min < 60 * 24 ? `${Math.floor(min / 60)} h` : `${Math.floor(min / 60 / 24)} d`;
}
