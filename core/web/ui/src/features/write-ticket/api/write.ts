import { change, type Signing } from '@/entities/phone';
import { request } from '@/shared/api';
import type { Created, NewTicket, Sending, TicketForm } from '../model/types';

// board: the one the ticket goes on, '' to leave that to the board's template.
export const fetchForm = (board: string) => request<TicketForm>(`/api/form?${new URLSearchParams({ board })}`);

// As 'jaira create' does: same file, same lane rule, sent at once.
export function createTicket(ticket: NewTicket, board: string, by?: Signing) {
  const t = { ...ticket, board };
  return by ? change<Created>('create', t, by) : request<Created>('/api/tickets', { method: 'POST', body: JSON.stringify(t) });
}

// was: who the page showed. Somebody else by now is refused.
export const setAssignee = (id: string, assignee: string, was: string, by?: Signing) =>
  by
    ? change<Sending>('assign', { ticket: id, assignee, was }, by)
    : request<Sending>(`/api/tickets/${encodeURIComponent(id)}`, { method: 'PATCH', body: JSON.stringify({ assignee, was }) });
