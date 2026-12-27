// What the ticket panel decides without a screen: its tabs, a checklist box's
// steps, and where Give back and Answer may send a ticket.
import type { BoardLane } from '@/entities/board';
import { itemsOf, norm, type Slot } from './drafts.ts';
import { placeOf, type FullTicket } from '../../../entities/ticket/model/full.ts';

export const TABS = ['overview', 'review', 'notes', 'links'] as const;
export type Tab = (typeof TABS)[number];

export const firstTab = (waiting: 'answer' | 'sign-off' | ''): Tab => (waiting === 'sign-off' ? 'review' : 'overview');

// The tab whose box holds a draft; '' for text typed above the tabs or in a dialog.
export function tabOf(s: Slot): Tab | '' {
  if (s.kind === 'item') return 'overview';
  if (s.kind === 'field') return s.name === 'title' ? '' : 'overview';
  if (s.name === 'note') return 'notes';
  return s.name.startsWith('item/') ? 'overview' : '';
}

export const nextState = (state: string) => (state === 'doing' ? 'done' : state === 'done' || state === 'superseded' ? 'todo' : 'doing');

// The lane an agent's line is judged by, as the card's: none for a ticket off
// the board or rejected. A lane the board has no file for is a work lane there.
export function agentLane(t: FullTicket): BoardLane | undefined {
  if (placeOf(t) !== 'board' || t.rejected?.kind) return undefined;
  return t.panel.lanes.find((l) => l.id === t.status)
    ?? (t.panel.unknown_lane ? { id: t.status, name: t.status, kind: 'work' } : undefined);
}

// lanes are the ticket's own board's, in board order.
// The parking lane the ticket is in stays offered: an answer alone does not unpark.
export const answerLanes = (lanes: BoardLane[], status = '') =>
  lanes.filter((l) => l.kind !== 'terminal' && (l.kind !== 'parking' || l.id === status) && !l.requires_question);

// Back to an earlier lane. One that waits for a question is out: Give back asks none.
export const giveBackLanes = (lanes: BoardLane[], status: string) =>
  answerLanes(lanes.slice(0, Math.max(0, lanes.findIndex((l) => l.id === status))));

// Kinan 2026-12-23: in-progress is only preselected; boards name lanes differently.
// A picked lane counts only while it is still offered.
export const startLane = (lanes: BoardLane[], picked?: string) =>
  [picked, lanes.find((l) => l.kind === 'parking')?.id, 'in-progress']
    .find((id) => lanes.some((l) => l.id === id)) ?? '';

// The criteria Accept asks the person about: still open, where the lane it
// moves to demands them.
export const confirms = (t: FullTicket) =>
  t.panel.accept_confirms ? itemsOf(t, 'dod').filter((i) => i.state === 'todo' || i.state === 'doing') : [];

// A tick belongs to what it was set on: a criterion reworded or renumbered
// meanwhile loses it.
export const tickKey = (i: { n: number; text: string }) => `${i.n} ${i.text}`;

// The question on one line: the server refuses a note whose later line reads
// like a heading or a checklist item.
export function answerNote(answer: string, question: string): string {
  const asked = question.replace(/\s+/g, ' ').trim();
  const said = norm(answer).split('\n').map((l) => l.trimEnd()).join('\n').trim();
  return asked ? `${said}\n\nQuestion was: ${asked}` : said;
}
