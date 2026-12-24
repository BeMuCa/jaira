// What Execute on the phone will do and say: the cockpit's own rules and its
// own words, so a press here and one in the Acceptance pane mean the same.
import { executionOf, type GapItem } from '../../../../../../mod/builtin/jaira-cockpit/hooks/board.ts';
import { executeRefusal, fieldTexts, t } from '../../../../../../mod/builtin/jaira-cockpit/hooks/texts.ts';
import type { Card } from './waiting.ts';

export type Choice = GapItem['choice'];
export const CHOICES: readonly [Choice, string][] = [['accept', t.choiceOk], ['now', t.choiceFix], ['later', t.choiceTicket]];
export const SEEN_HEADING = t.checkYourself;

// The person's marks on a card: a choice per note, in the card's order, and
// the numbers of the items ticked as seen.
export interface Marks { choices: Choice[]; seen: number[] }
export const marksOf = (card: Card): Marks => ({ choices: card.notes.map((n) => n.choice), seen: [] });

export interface Plan {
  // What Execute will do, the line before the button.
  summary: string;
  // Why it will do nothing; undefined where it does something.
  refusal?: string;
  field: { label: string; placeholder: string };
}

export function planOf(card: Card, marks: Marks, typed: string): Plan {
  const items = card.notes.map((n, i) => ({ ...n, choice: marks.choices[i] ?? n.choice }));
  const unticked = card.seen.filter((s) => !marks.seen.includes(s.n)).map((s) => s.text);
  const e = executionOf(items, typed, card.acceptTo, unticked.length, card.isAsking);
  return {
    summary: t.summary(e.step, e.fix, e.followUps, card.acceptTo ?? '', card.acceptEnds),
    refusal: executeRefusal(card, e, unticked),
    field: fieldTexts(card.isAsking, e.asksWhy, items.length > 0),
  };
}

// The text the phone signs. id is this press's own random number, at the time
// on the computer's clock.
export function payloadOf(card: Card, marks: Marks, typed: string, id: string, at: number): string {
  return JSON.stringify({
    id, ticket: card.key, commit: card.commit, stand: card.stand, at,
    choices: card.notes.map((n, i) => ({ text: n.text, choice: marks.choices[i] ?? n.choice })),
    seen: marks.seen, typed,
  });
}

// GET /api/phone.
export interface Decided { ticket: string; state: 'waiting' | 'taken' | 'unclear' | 'done'; received: string; moved: boolean; text: string }
export interface PhoneInfo {
  host: string;
  now: number;
  session_seconds: number;
  enrolling: boolean;
  phones: string[];
  cockpit?: string;
  decisions: Decided[];
}

export const isOnItsWay = (d: Decided | undefined) => d?.state === 'waiting' || d?.state === 'taken';

// The cockpit asks every ten seconds, the first time within a minute.
const COCKPIT_GONE_S = 150;
export const isCockpitGone = (p: PhoneInfo) => p.cockpit === undefined || p.now - Date.parse(p.cockpit) / 1000 > COCKPIT_GONE_S;

export function decidedText(d: Decided, isGone: boolean): string {
  switch (d.state) {
    case 'waiting': return isGone ? 'Sent. No cockpit is running on the computer: the decision waits until one is opened.' : 'Sent, the cockpit takes it in a moment.';
    case 'taken': return 'The cockpit is carrying it out.';
    case 'unclear': return 'The cockpit took it and never said how it ended: look at the ticket before you decide again.';
    // Not moved is no verdict: a press may have opened the pull request, or
    // passed one of several lanes. The text says which.
    case 'done': return `${d.moved ? 'Done' : 'The ticket is not through'}: ${d.text}`;
  }
}
