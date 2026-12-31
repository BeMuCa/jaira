// What the page asks the cockpit for and what came back. The page knows
// nothing itself: it files an ask, an open cockpit answers it with its own
// code, and the page shows the answer.
import { messageOf, kindOf, type HeadKind, type Message, type Outcome } from './message.ts';
import type { OverviewKind } from '../../../../../../mod/builtin/jaira-cockpit/hooks/phone-overview.ts';
import type { PageWords } from '../../../shared/lang/words.ts';

export type Kind = 'translate' | 'explain' | 'prepared' | 'questions' | 'answer' | 'explain-ticket' | 'discuss' | 'continue-here' | OverviewKind;
export const labelsOf = (w: PageWords) => ({ translate: w.translate, translating: w.translating, original: w.original, explain: w.whyNote, explaining: w.explaining, explainAll: w.explainAll, discuss: w.discuss, goOnHere: w.goOnHere });
// What an ask of these starts goes on whether or not the page hears of it.
const ACTS: ReadonlySet<Kind> = new Set<Kind>(['answer', 'explain-ticket', 'discuss', 'continue-here']);

// One press. at is this phone's clock, in seconds; answer is what the cockpit
// said, or why there is nothing. lostAt is since when jaira web did not answer;
// isTaken once a cockpit is at it. outcome is answer in few words, where that
// is a message.
export interface Asked { id: string; kind: Kind; at: number; lostAt?: number; isSent: boolean; isTaken?: boolean; state: 'asking' | 'done' | 'failed'; answer: string; outcome?: Outcome | { kind: string } }

// POST /api/asks/answers. With a kind it is the last answer kept of it.
export interface Answer { id: string; state: 'waiting' | 'taken' | 'done'; ok: boolean; answer: string; outcome?: Outcome; kind?: string }

// The texts the phone signs, at the time on the computer's clock.
// keep has jaira hold the answer as the last one of its kind, and last asks for
// those of these kinds.
export const askPayload = (kind: Kind, ticket: string, text: string, id: string, at: number, keep = false) => JSON.stringify({ id, kind, ticket, text, keep, at });
export const lookPayload = (ids: readonly string[], at: number, last: readonly string[] = []) => JSON.stringify({ ids, last, at });

// A cockpit takes an ask within about two seconds; jaira hands none out that
// is older than a minute.
const TAKEN_S = 20;
// So one that starts something is given up only when none can take it any more,
// the time it may have been under way included.
const ACT_TAKEN_S = 75;
// How long jaira web may be out of reach: a phone loses its network for a moment.
const LOST_S = 20;
// A translation may take the cheap model a minute and a half.
const ANSWERED_S = 120;
// Opening a chat may take spawn.sh two minutes, after the ticket was pulled.
const ACT_ANSWERED_S = 180;
// Going on here asks the other computer first, three minutes at most, and then
// takes over, five at most.
const GO_ON_ANSWERED_S = 500;
const notTaken = (project: string) => `No cockpit took it. Open a Claude Code session with the jaira cockpit in ${project}, or run jaira update there if one is open. Right after a device was registered it may need a minute. Then press again.`;

// The press without the time jaira web was out of reach: it answered, or the
// page was not looking meanwhile, behind a locked screen.
export const inReach = (a: Asked): Asked => ({ ...a, lostAt: undefined });

const againOf = (a: Asked) => (ACTS.has(a.kind) ? 'it may have been done all the same, so look at the computer before you press again.' : 'press again.');
// An act that got lost may have been done.
const lostKind = (a: Asked): HeadKind => (ACTS.has(a.kind) ? 'unclear' : 'again');
const unreached = (a: Asked, why: string): Asked => ({ ...a, state: 'failed', answer: `jaira web did not answer (${why}); ${againOf(a)}`, outcome: { kind: lostKind(a) } });

// The press once it could not be sent: isRefused when jaira web said so.
export const unsent = (a: Asked, e: Error, isRefused: boolean): Asked => (isRefused ? { ...a, state: 'failed', answer: e.message, outcome: { kind: kindOf(e, 'again') } } : unreached(a, e.message));

// What an ask that was done comes to, from a cockpit that says no more.
const DONE: Partial<Record<Kind, { kind: HeadKind }>> = { answer: { kind: 'answerSent' }, 'explain-ticket': { kind: 'chatOpened' }, discuss: { kind: 'chatOpened' } };

// The press once the page looked: answers, or why it could not. Whatever goes
// wrong ends it, so the button works again.
export function settled(a: Asked, answers: readonly Answer[] | string, now: number, project: string): Asked {
  const failed = (answer: string, outcome: Asked['outcome']): Asked => ({ ...a, state: 'failed', answer, outcome });
  const isAct = ACTS.has(a.kind);
  const again = againOf(a);
  if (typeof answers === 'string') {
    const lostAt = a.lostAt ?? now;
    return now - lostAt < LOST_S ? { ...a, lostAt } : unreached(a, answers);
  }
  const age = now - a.at;
  const going = inReach(a);
  const found = answers.find((x) => x.id === a.id);
  switch (found?.state) {
    case 'done': return found.ok
      ? { ...a, state: 'done', answer: found.answer, outcome: found.outcome ?? DONE[a.kind] }
      : failed(found.answer, found.outcome ?? { kind: lostKind(a) });
    case 'waiting': return age < (isAct ? ACT_TAKEN_S : TAKEN_S) ? going : failed(notTaken(project), { kind: 'again' });
    case 'taken': return age < (a.kind === 'continue-here' ? GO_ON_ANSWERED_S : isAct ? ACT_ANSWERED_S : ANSWERED_S) ? { ...going, isTaken: true } : failed(`The cockpit took it and gave no answer; ${again}`, { kind: lostKind(a) });
    default: return failed(`The answer is not on file any more; ${again}`, { kind: lostKind(a) });
  }
}

// What a button says while its press is on the way, from the touch on: the page
// knows each step without waiting for the next. doing is what the cockpit does.
export const stepText = (a: Asked, doing: string, w: PageWords) => (!a.isSent ? w.sending : a.isTaken ? doing : w.waitingCockpit);

// A press answered on the spot, by what the page has already.
export const answered = (kind: Kind, id: string, at: number, answer: string): Asked => ({ id, kind, at, isSent: true, state: 'done', answer });

// Where a press is kept on the page. of tells two of one kind on one ticket
// apart: the note, the question, or for a translation the ticket's stand, so
// that one that changed is offered anew.
export const keyOf = (kind: Kind, ticket: string, of: string) => `${kind}\n${ticket}\n${of}`;
export const ofKey = (key: string) => key.split('\n').slice(2).join('\n');

export type Reader = (text: string) => string;
export const asWritten: Reader = (text) => text;

// Reads a ticket's texts in the translation that came back; one it does not
// hold stays as written.
export function readerOf(a: Asked | undefined): Reader {
  if (a?.state !== 'done') return asWritten;
  const texts = JSON.parse(a.answer) as Record<string, string>;
  return (text) => (Object.hasOwn(texts, text) ? texts[text]! : text);
}

// A press as a message, on its way or over. more: what stands before its text
// in the details.
export function askedMessage(a: Asked, ticket?: string, more = ''): Message {
  const outcome = a.state === 'asking' ? { kind: a.isTaken ? 'working' : 'sent' } : a.outcome ?? { kind: 'unclear' };
  const text = a.state === 'asking' ? 'Your press is on its way.' : a.answer;
  return messageOf(outcome, more === '' ? text : `${more}\n${text}`, { ...(ticket === undefined ? {} : { ticket }), at: new Date(a.at * 1000).toISOString() });
}
