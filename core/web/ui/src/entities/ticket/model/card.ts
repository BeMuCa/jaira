import type { BoardData, BoardLane, BoardTicket } from '@/entities/board';

export type Tone = 'warn' | 'err' | 'asks' | 'review' | 'agentic' | 'meta' | 'ok';

export interface Flag {
  id: string;
  text: string;
  tone: Tone;
  title: string;
}

// Cut to n characters, the ellipsis counted, by code point.
export function cut(s: string, n: number): string {
  const chars = Array.from(s);
  return chars.length <= n ? s : chars.slice(0, n - 1).join('') + '…';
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

// The flags of a card, in the order of the terminal board's card and with its
// wording. State is a glyph and a word, never colour alone. Every rule that
// needs more than the ticket and its lane arrives from the server in t.card.
export function cardFlags(t: BoardTicket, lane: BoardLane | undefined, unsent: ReadonlySet<string>): Flag[] {
  const out: Flag[] = [];
  const add = (id: string, text: string, tone: Tone, title: string) => out.push({ id, text, tone, title });
  const c = t.card;
  if (t['behind-ref']) add('behind', '⇣ pull', 'asks', `The file here is older than its ref; this shows the ref. 'jaira pull ${t.handle}' brings the file up to it.`);
  if (t.filed !== undefined) add('filed', `⎙ filed ${filedDay(t.filed)}`, 'ok', `In the logbook; 'jaira restore' brings it back.`);
  if (t.ready === false) add('spec', '○ spec', 'warn', 'Not ready: goal, definition of done, context or assignee is missing.');
  if (c?.blocked) add('blocked', '■ blocked', 'err', 'Waiting on a blocker that is not finished.');
  if (lane?.requires_question) add('asks', '▲ asks', 'asks', 'Waits for an answer.');
  else if (lane?.requires_human_exit) add('signoff', '◆ sign off', 'review', 'Waits for a person to accept it.');
  if (c?.unworked) add('unworked', '◇ unworked', 'agentic', "This lane's work has not been run on the ticket yet.");
  if (t.updated_by && c && !c.updated_by_me) add('by', `✎ ${cut(t.updated_by, 10)}`, 'asks', `Last changed by ${t.updated_by}.`);
  if (t['on-ref-only']) add('ref', '⇢ pull', 'asks', `Only on its ref; 'jaira pull ${t.handle}' brings it here.`);
  if (unsent.has(t.id)) add('unsent', '⇅ unsent', 'meta', 'Written here, not yet on the remote.');
  if (c && c.plan_total > 0) add('plan', `Plan ${c.plan_done}/${c.plan_total}`, 'meta', 'Plan steps settled.');
  if (c && c.dod_total > 0) add('dod', `DoD ${c.dod_done}/${c.dod_total}`, 'meta', 'Definition of done items settled.');
  if (t.epics?.length) add('epic', `◈ ${cut(t.epics[0], 14)}${t.epics.length > 1 ? ` +${t.epics.length - 1}` : ''}`, 'meta', `In epic ${t.epics.join(', ')}. Filter by it with epic:${t.epics[0]}.`);
  const commits = t.commits?.length ?? 0;
  if (commits > 0) add('commits', `✓ ${commits}`, 'ok', 'Commits recorded.');
  if (t.executed_by) add('model', cut(t.executed_by, 8), 'agentic', `Last run by ${t.executed_by}.`);
  return out;
}

// The colours of a ticket's tags in order, and of the first milestones that
// hold it in file order. 0 is "no colour" for a milestone.
export function tagColours(t: BoardTicket, tags: BoardData['tags']): (number | undefined)[] {
  return (t.tags ?? []).slice(0, 3).map((n) => (Object.hasOwn(tags, n) ? tags[n] : undefined));
}

export function milestoneColours(t: BoardTicket, milestones: BoardData['milestones']): (number | undefined)[] {
  return milestones
    .filter((m) => m.members?.includes(t.id))
    .slice(0, 3)
    .map((m) => (m.colour > 0 ? m.colour : undefined));
}
