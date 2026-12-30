// What the button on a card will do and say: the cockpit's own rules and its
// own words, so a press here and one in the Acceptance pane mean the same.
import { executionOf, type GapItem } from '../../../../../../mod/builtin/jaira-cockpit/hooks/board.ts';
import { executeRefusal, type Refusal } from '../../../../../../mod/builtin/jaira-cockpit/hooks/texts.ts';
import { executeLabelOf, fieldWords, refusalText } from '../../../../../../mod/builtin/jaira-cockpit/hooks/words.ts';
import type { PageWords } from '../../../shared/lang/words.ts';
import type { Decided, PhoneInfo } from '../../../entities/phone/model/types.ts';
import { messageOf, type Message } from './message.ts';
import type { Card } from './waiting.ts';

export type Choice = GapItem['choice'];
export const choiceWords = (w: PageWords): [Choice, string][] => [['accept', w.choiceOk], ['now', w.choiceFix], ['later', w.choiceTicket]];

// The person's marks on a card: the choice pressed on a note, in the card's
// order, undefined where none was and the preselection stands; and the numbers
// of the items ticked as seen.
export interface Marks { choices: (Choice | undefined)[]; seen: number[] }
export const marksOf = (card: Card): Marks => ({ choices: card.notes.map(() => undefined), seen: [] });
export const choicesOf = (card: Card, marks: Marks): Choice[] => card.notes.map((n, i) => marks.choices[i] ?? n.choice);

// The marks with the card they were made on. isChanged: the ticket changed
// while the person had it before them, and they have not looked again; until
// they have, nothing is signed.
export interface Marked extends Marks { card: Card; isChanged: boolean }

// The marks once card was read anew: what the person pressed and ticked, for
// the notes and items that are still the same.
// isLooking: the card is open, or words are typed on it.
export function carried(old: Marked | undefined, card: Card, isLooking: boolean): Marked {
  if (old === undefined) return { ...marksOf(card), card, isChanged: false };
  if (old.card.commit === card.commit && old.card.stand === card.stand) return old;
  const isTouched = old.seen.length > 0 || old.choices.some((c) => c !== undefined);
  const before = old.card.notes.map((n, i) => ({ text: n.text, choice: old.choices[i] }));
  const choices = card.notes.map((n) => {
    const at = before.findIndex((b) => b.text === n.text);
    return at < 0 ? undefined : before.splice(at, 1)[0]!.choice;
  });
  const seen = old.seen.filter((n) => card.seen.some((s) => s.n === n && s.text === old.card.seen.find((o) => o.n === n)?.text));
  return { card, choices, seen, isChanged: old.isChanged || isLooking || isTouched };
}

export interface Plan {
  // What Execute will do, the line before the button.
  summary: string;
  // Why it will do nothing; undefined where it does something.
  refusal?: Refusal;
  field: { label: string; placeholder: string };
  // What the button says: what its press does.
  label: string;
}

export function planOf(card: Card, marks: Marks, typed: string, w: PageWords): Plan {
  const choices = choicesOf(card, marks);
  const items = card.notes.map((n, i) => ({ ...n, choice: choices[i]! }));
  const unticked = card.seen.filter((s) => !marks.seen.includes(s.n)).map((s) => s.text);
  const e = executionOf(items, typed, card.acceptTo, unticked.length, card.isAsking);
  const refusal = executeRefusal(card, e, unticked);
  return {
    summary: w.summary(e.step, e.fix, e.followUps, card.acceptTo ?? '', card.acceptEnds),
    refusal: refusal && { ...refusal, text: refusalText(w, card, e, unticked, true) ?? refusal.text },
    field: fieldWords(w, card.isAsking, e.asksWhy, items.length > 0),
    label: executeLabelOf(w, e.step, card.acceptTo ?? '', card.backTo),
  };
}

// The text the phone signs. id is this press's own random number, at the time
// on the computer's clock.
export function payloadOf(card: Card, marks: Marks, typed: string, id: string, at: number): string {
  const choices = choicesOf(card, marks);
  return JSON.stringify({
    id, ticket: card.key, commit: card.commit, stand: card.stand, at,
    choices: card.notes.map((n, i) => ({ text: n.text, choice: choices[i]! })),
    seen: marks.seen, typed,
  });
}

export const isOnItsWay = (d: Decided | undefined) => d?.state === 'waiting' || d?.state === 'taken';

// The cockpit looks at least every ten seconds, the first time within a minute.
const COCKPIT_GONE_S = 150;
export const isCockpitGone = (p: PhoneInfo) => p.cockpit === undefined || p.now - Date.parse(p.cockpit) / 1000 > COCKPIT_GONE_S;

// What Execute says from the touch on: isSending is the page's own, the rest
// what became of the decision last sent about the ticket. isOver: it moved the
// ticket, which the list on the page still shows for a moment.
export function executeText(isSending: boolean, last: Decided | undefined, isOver: boolean, label: string, w: PageWords): string {
  if (isSending) return w.sending;
  if (last?.state === 'waiting') return w.sentWaiting;
  if (last?.state === 'taken') return w.carrying;
  return isOver ? w.pressed : label;
}
// readAt: when the list was asked for, on the computer's clock. A list asked
// for while the cockpit was still at it shows the ticket where it was. That
// clock is known to a second: in doubt the button works again, and a ticket
// that changed is refused.
export const isMovedSince = (last: Decided | undefined, readAt: number) => last?.state === 'done' && last.moved && Date.parse(last.ended ?? last.received) / 1000 - 1 >= readAt;

// round is what the card on the page says, for a decision still on its way.
// One that is over may be from a round before: only its own outcome says which.
export function decidedMessage(d: Decided, isGone: boolean, project: string, round?: number): Message {
  const more = { ticket: d.ticket.slice(-6), at: d.ended ?? d.received, ...((d.state === 'waiting' || d.state === 'taken') && round !== undefined ? { round } : {}) };
  switch (d.state) {
    case 'waiting': return isGone
      ? messageOf({ kind: 'sentNoCockpit', what: project }, `Sent. No cockpit is running in ${project} on the computer: the decision waits until one is opened.`, more)
      : messageOf({ kind: 'sent' }, 'Sent, the cockpit takes it in a moment.', more);
    case 'taken': return messageOf({ kind: 'working' }, 'The cockpit is carrying it out.', more);
    case 'unclear': return messageOf({ kind: 'unclear' }, 'The cockpit took it and never said how it ended: look at the ticket before you decide again.', more);
    // A cockpit that says no more than its text: a ticket that did not move is
    // no verdict, for the press may have opened the pull request, or passed
    // one of several lanes.
    case 'done': return messageOf(d.outcome ?? { kind: d.moved ? 'moved' : 'unclear' }, d.text, more);
  }
}

// Whether the ticket went back to a computer that does not answer: the page then
// offers to go on on the one its cockpit runs on. Only the last decision on a
// ticket says where it is now, and one that waits for the person again is over.
export const isLeftSilent = (d: Decided, last: Decided | undefined, isWaitingHere: boolean) =>
  d === last && !isWaitingHere && d.state === 'done' && (d.outcome?.notes ?? []).some((n) => n.kind === 'computerSilent');

// What became of the decision sent about a ticket at that time, on the
// computer's clock: undefined until it is over, then whether the ticket moved.
// decisions are the oldest first, and no second one is filed while one is on
// its way, so the first since then is the one sent.
export function outcomeOf(decisions: readonly Decided[], ticket: string, at: number): boolean | undefined {
  const d = decisions.find((d) => d.ticket === ticket && Date.parse(d.received) / 1000 >= at);
  return d?.state === 'done' ? d.moved : undefined;
}
