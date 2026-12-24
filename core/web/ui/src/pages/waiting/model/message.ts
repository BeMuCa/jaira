// Every message of the page in the same few parts: sign, ticket and round, at
// most three words and the time; below it one short line where there is
// something to know or do, and the whole text only where it is asked for.
import { saidOf, type HeadKind, type Outcome, type Said } from '../../../../../../mod/builtin/jaira-cockpit/hooks/phone-words.ts';

export type { HeadKind, Outcome };
export interface Message { ticket?: string; round?: number; said: Said; from?: string; to?: string; at?: string; details: string }

export const messageOf = (outcome: Outcome | { kind: string; what?: string }, details: string, more: Pick<Message, 'ticket' | 'round' | 'at'> = {}): Message => {
  const { from, to, round } = outcome as Outcome;
  return { ...(round === undefined ? {} : { round }), ...(from && to ? { from, to } : {}), ...more, said: saidOf(outcome), details };
};

// What went wrong with a request: the kind jaira web gave its refusal, else
// fallback - for a press that may have arrived all the same, 'unclear'.
export const kindOf = (e: unknown, fallback: HeadKind): string => (e as { kind?: string } | undefined)?.kind ?? fallback;
