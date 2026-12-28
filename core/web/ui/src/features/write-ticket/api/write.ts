import { sign, type Open } from '@/entities/phone';
import { projectKey, Refused, request } from '@/shared/api';
import type { Created, NewTicket, Sending, TicketForm } from '../model/types';

// board: the one the ticket goes on, '' to leave that to the board's template.
export const fetchForm = (board: string) => request<TicketForm>(`/api/form?${new URLSearchParams({ board })}`);

// The signature a phone puts under a write: its open session, the write's
// number, and the time on the computer's clock.
export interface Signing { open: Open; id: string; at: number }

// Longer than a slow remote takes a push; a phone that lost its network may
// never hear.
const SENT_MS = 60_000;

async function change<T>(kind: 'create' | 'assign', body: unknown, { open, id, at }: Signing): Promise<T> {
  const signed = await sign(open, 'change', projectKey(), JSON.stringify({ id, kind, body, at }));
  try {
    return await request<T>('/api/changes', { method: 'POST', body: JSON.stringify(signed), signal: AbortSignal.timeout(SENT_MS) });
  } catch (e) {
    // It went through, and only the answer was lost: on the way, or to a browser
    // that then sent the request a second time by itself.
    if (e instanceof Refused && e.made) return e.made as T;
    throw e;
  }
}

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
