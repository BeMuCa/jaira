// The open questions of the project's chats, as the cockpit's 'Waiting for
// you' pane has them, and what the phone signs to answer one: the question as
// it stands on the page, with the answer.
import { recommendedOf, type ListedAsk } from '../../../../../../mod/builtin/jaira-cockpit/hooks/asks.ts';
import { askKey } from '../../../../../../mod/builtin/jaira-cockpit/hooks/threads.ts';

export type Question = ListedAsk;
export { recommendedOf };
export const NO_TICKET = 'no ticket';

export const questionsIn = (answer: string) => JSON.parse(answer) as Question[];
export const questionKey = (q: Question) => askKey(q.ask);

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
export const replyText = (q: Question, answer: string) => JSON.stringify({ ask: q.ask, answer });
