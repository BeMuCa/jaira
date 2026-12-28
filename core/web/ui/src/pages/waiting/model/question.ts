// The open questions of the project's chats, as the cockpit's 'Waiting for
// you' pane has them, and what the phone signs to answer one: the question as
// it stands on the page, with the answer.
import type { OpenQuestion } from '@/entities/message';
import { isKeptIn, recommendedOf, type ListedAsk } from '../../../../../../mod/builtin/jaira-cockpit/hooks/asks.ts';
import { askKey } from '../../../../../../mod/builtin/jaira-cockpit/hooks/threads.ts';

export type Question = ListedAsk;
export { recommendedOf };
export const NO_TICKET = 'no ticket';

export const questionsIn = (answer: string) => JSON.parse(answer) as Question[];
export const questionKey = (q: Question) => askKey(q.ask);

// The record of a question the cockpit listed, among those jaira web read.
export const recordIn = (q: Question, records: readonly OpenQuestion[]) => records.find((r) => isKeptIn(q.ask, r.file));
// The list without what was closed here: the cockpit takes a moment to hear of it.
export const stillOpen = (questions: readonly Question[], closed: readonly string[]) => questions.filter((q) => !closed.some((file) => isKeptIn(q.ask, file)));

// The person's answer before it is sent. on is the question as it stood when
// they began: a list read anew may put other words under it.
export interface Draft { picked?: string; typed: string; on: string }
const standOf = (q: Question) => JSON.stringify(q.ask);
export const draftOf = (q: Question): Draft => ({ typed: '', on: standOf(q) });
// The draft with a pick or words; begun anew where there was nothing to send.
export const drafted = (q: Question, d: Draft, to: { picked?: string; typed: string }): Draft => ({ ...to, on: answerOf(q, d) === '' ? standOf(q) : d.on });
export const looked = (q: Question, d: Draft): Draft => ({ ...d, on: standOf(q) });
export const isChanged = (q: Question, d: Draft) => answerOf(q, d) !== '' && d.on !== standOf(q);

// What Send would send: the option picked, while the question still offers it,
// else the words typed; '' where there is nothing to send.
export const answerOf = (q: Question, { picked, typed }: Draft) =>
  (picked !== undefined && q.ask.options.includes(picked) ? picked : typed.trim());
// The answers begun on questions the list no longer has: answered elsewhere, or
// asked in other words. on names the question they were meant for; kept is all
// the person gave, the option picked and the words typed.
export const leftOver = (drafts: Readonly<Record<string, Draft>>, open: readonly Question[]) =>
  Object.entries(drafts).filter(([key]) => !open.some((q) => questionKey(q) === key)).map(([key, { on, picked, typed }]) =>
    ({ key, ask: JSON.parse(on) as Question['ask'], kept: [picked ?? '', typed.trim()].filter((x) => x !== '') }));
export const replyText = (q: Question, answer: string) => JSON.stringify({ ask: q.ask, answer });
