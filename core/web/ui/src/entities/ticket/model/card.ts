import type { BoardData, BoardLane, BoardTicket, TicketState } from '@/entities/board';
import { isPR } from './full.ts';
import { handleOf } from './handle.ts';

export interface Badge {
  text: string;
  tone: '' | 'orange' | 'red' | 'yellow' | 'purple' | 'blue';
  title: string;
}

const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];

// "2 Jan" from '2026-01-02', as the terminal board says it; the text itself
// when it is no date.
export function filedDay(day: string | undefined): string {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(day ?? '');
  if (!m || +m[2] < 1 || +m[2] > 12) return day ?? '';
  return `${+m[3]} ${MONTHS[+m[2] - 1]}`;
}

// The second row of a goal as a card shows it: one line, whatever breaks it
// held. Empty means the row is left out.
export function goalLine(goal: string | undefined): string {
  return (goal ?? '').replace(/\s+/g, ' ').trim().slice(0, 300);
}

// The one badge of a card: why it does not move. state is ticketState's, so a
// finished card and one an agent works carry none.
export function stateBadge(t: BoardTicket, lane: BoardLane, state: TicketState): Badge | null {
  const b = (text: string, tone: Badge['tone'], title: string) => ({ text, tone, title });
  if (state === 'wait') {
    return lane.requires_human_exit && !lane.requires_question && !t.question?.trim()
      ? b('Sign off', 'orange', 'Waits for a person to accept it.')
      : b('Asks you', 'orange', t.question || 'Waits for an answer.');
  }
  if (state === 'done' || state === 'work') return null;
  if (lane.kind === 'parking') return b('Waiting', 'red', t.blocked_reason || 'Parked until something outside is done.');
  if (t.card?.blocked) {
    // With several blockers the board does not say which one is still open.
    const all = (t.blocked_by ?? []).map((e) => (isPR(e) ? `PR #${e.trim().slice(3)}` : handleOf(e)));
    return b(all.length === 1 ? `After ${all[0]}` : 'Blocked', 'red', all.length ? `Blocked by ${all.join(', ')}.` : 'Waiting on a blocker that is not finished.');
  }
  if (t.ready === false) return b('Needs spec', 'yellow', 'Not ready: goal, definition of done, context or assignee is missing.');
  if (t.card?.unworked) return b('Unworked', 'purple', "This lane's work has not been run on the ticket yet.");
  return null;
}

// Where the card stands beside its state.
export function placeBadges(t: BoardTicket, unsent: ReadonlySet<string>): Badge[] {
  const out: Badge[] = [];
  const add = (text: string, tone: Badge['tone'], title: string) => out.push({ text, tone, title });
  if (t['behind-ref']) add('Old file', 'blue', `The file here is older than its ref; this shows the ref. A move, a claim or a note is written to the ref, without 'jaira pull ${t.handle}'.`);
  if (t['on-ref-only']) add('On ref', '', `Only on its ref; a move, a claim or a note is written to the ref, without 'jaira pull ${t.handle}'.`);
  if (t.filed !== undefined) add(`Filed ${filedDay(t.filed)}`.trim(), '', "In the logbook; 'jaira restore' brings it back.");
  if (unsent.has(t.id)) add('Unsent', '', 'Written here, not yet on the remote.');
  return out;
}

// One tick per definition-of-done item; superseded is settled, as in DoD n/m.
export function ticks(t: BoardTicket): ('done' | 'doing' | '')[] {
  return (t.dod_items ?? []).map((i) => (i.state === 'done' || i.state === 'superseded' ? 'done' : i.state === 'doing' ? 'doing' : ''));
}

// The round worth naming: from the second on, while the ticket is still worked.
export function roundOf(t: BoardTicket, lane: BoardLane): number {
  return t.filed === undefined && lane.kind !== 'terminal' && (t.round ?? 0) > 1 ? t.round! : 0;
}

export interface Chips {
  shown: { name: string; colour: number | undefined }[];
  rest: string[];
}

// The first two tags, and the first milestone that holds the ticket in file
// order; the others are named behind a +n. A milestone's colour 0 is none.
export function tagChips(t: BoardTicket, tags: BoardData['tags']): Chips {
  const all = t.tags ?? [];
  return { shown: all.slice(0, 2).map((name) => ({ name, colour: Object.hasOwn(tags, name) ? tags[name] : undefined })), rest: all.slice(2) };
}

export function milestoneChips(t: BoardTicket, milestones: BoardData['milestones']): Chips {
  const all = milestones.filter((m) => m.members?.includes(t.id));
  return { shown: all.slice(0, 1).map((m) => ({ name: m.name, colour: m.colour > 0 ? m.colour : undefined })), rest: all.slice(1).map((m) => m.name) };
}
