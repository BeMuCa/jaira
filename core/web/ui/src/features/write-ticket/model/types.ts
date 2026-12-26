// What the page offers to choose from when it writes a ticket.
export interface TicketForm {
  tags: string[];
  people: string[];
  // Where a new ticket lands.
  lane: string;
  // This address writes nothing: the page came through --allow-host.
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
