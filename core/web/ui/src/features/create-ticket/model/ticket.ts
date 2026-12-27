// The new-ticket form as the server takes it. What is missing is what the
// server would refuse: a ticket with these can leave the backlog as it is.
export interface TicketForm {
  title: string;
  goal: string;
  context: string;
  dod: string; // one item a line
  assignee: string;
  tags: string[];
}

export const items = (dod: string) => dod.split('\n').filter((l) => l.trim() !== '');

export const missing = (f: TicketForm): string[] =>
  ([
    ['title', f.title], ['goal', f.goal], ['context', f.context], ["a 'Done when' line", f.dod], ['assignee', f.assignee],
  ] as const).filter(([, v]) => v.trim() === '').map(([name]) => name);

// board is the name the page shows, 'default' too, so that no board template
// chooses another.
export const body = (f: TicketForm, board: string) => ({ ...f, dod: items(f.dod), board });
