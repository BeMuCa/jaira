// What the page offers to choose from when it writes a ticket.
export interface TicketForm {
  tags: string[];
  people: string[];
  // Where a new ticket lands.
  lane: string;
  // The page came through --allow-host, where only what a phone signed is written.
  read_only?: boolean;
}

export interface NewTicket {
  title: string;
  goal: string;
  context: string;
  dod: string[];
  tags: string[];
  assignee: string;
}

// A form that is being filled in, as the browser keeps it. id is its number:
// jaira makes a ticket once per number, so a press repeated after a lost answer
// makes no second one.
export interface Draft {
  id: string;
  ticket: NewTicket;
}

// What became of a write. unsent: why the remote did not take it; local: there
// is no remote.
export interface Sending {
  unsent?: string;
  local?: boolean;
}

// A ticket that was made. warning: a later step that failed.
export interface Created extends Sending {
  id: string;
  handle: string;
  warning?: string;
}
