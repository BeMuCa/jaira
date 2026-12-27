import type { Created, NewTicket } from './types';

export const emptyTicket = (): NewTicket => ({ title: '', goal: '', context: '', dod: [''], tags: [], assignee: '' });

// What became of a new ticket. isProblem where somebody has to do something
// about it; reason is what the remote or the failed step said, word for word.
export function outcome(c: Created): { text: string; reason: string; isProblem: boolean } {
  const text = c.unsent
    ? `${c.handle} is saved on this computer, but the remote did not take it, so nobody else sees it yet. It is sent again with the next change. If you may only read the repository, ask for the right to write.`
    : c.local
      ? `${c.handle} is created as a file on this computer: this board has no remote to send it to.`
      : `${c.handle} is created and sent.`;
  return {
    text: c.warning ? `${text} A step after that failed; look at the ticket.` : text,
    reason: [c.unsent, c.warning].filter(Boolean).join('\n'),
    isProblem: !!(c.unsent || c.warning),
  };
}

// The names a choice of assignee lists: whoever holds the ticket is among
// them, whether or not the board still knows the name.
export const choicesFor = (people: string[], now: string): string[] => (now === '' || people.includes(now) ? people : [now, ...people]);
