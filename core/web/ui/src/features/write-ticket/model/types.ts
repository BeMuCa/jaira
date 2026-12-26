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

// A ticket that was made. unsent: why the remote did not take it; local: there
// is no remote; warning: a later step that failed.
export interface Created {
  id: string;
  handle: string;
  unsent?: string;
  local?: boolean;
  warning?: string;
}
