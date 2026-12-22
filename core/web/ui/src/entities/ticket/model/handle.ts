// A ticket's handle: the last six characters of its id, as the CLI prints it.
export const handleOf = (id: string) => id.slice(-6);

// Whether the card is the one the address names: by exact id or handle, or by
// whatever else the server resolved it from (lowercase, an id prefix), which
// the panel's answer for that very address says.
export const isOpen = (x: { id: string; handle: string }, ref: string, panel: { id: string; ticket: { id: string } | null }) =>
  x.id === ref || x.handle === ref || (panel.id === ref && panel.ticket?.id === x.id);
