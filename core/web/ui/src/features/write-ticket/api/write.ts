import { request } from '@/shared/api';
import type { SyncState } from '@/entities/sync';
import type { Created, NewTicket, TicketForm } from '../model/types';

export const fetchForm = () => request<TicketForm>('/api/form');

// As 'jaira create' does: same file, same lane rule, sent at once.
export const createTicket = (t: NewTicket) => request<Created>('/api/tickets', { method: 'POST', body: JSON.stringify(t) });

// was: who the page showed. Somebody else by now is refused.
export const setAssignee = (id: string, assignee: string, was: string) =>
  request<SyncState>(`/api/tickets/${encodeURIComponent(id)}`, { method: 'PATCH', body: JSON.stringify({ assignee, was }) });
