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

// What Send would send: the option picked, while the question still offers it,
// else the words typed; '' where there is nothing to send.
export const answerOf = (q: Question, picked: string | undefined, typed: string) =>
  (picked !== undefined && q.ask.options.includes(picked) ? picked : typed.trim());
export const replyText = (q: Question, answer: string) => JSON.stringify({ ask: q.ask, answer });
