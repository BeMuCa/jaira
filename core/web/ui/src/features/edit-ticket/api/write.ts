import { fetchFull, type FullTicket } from '@/entities/ticket';
import { repoApi, request } from '@/shared/api';
import type { Server } from '../model/drafts';

// What a ticket write answers beside the ticket itself.
export type Answer = FullTicket & { push_error?: string; not_queued?: string; trim_error?: string; dod_unticked?: number };

const ticketPath = (repo: string, id: string, path: string) => repoApi(repo, `/tickets/${encodeURIComponent(id)}${path}`);

export const send = (repo: string, id: string, method: string, path: string, body?: unknown) =>
  request<Answer>(ticketPath(repo, id, path), { method, body: body === undefined ? undefined : JSON.stringify(body) });

export const createTicket = (repo: string, body: unknown) =>
  request<Answer>(repoApi(repo, '/tickets'), { method: 'POST', body: JSON.stringify(body) });

// Epics of the ticket's repository (the epic API under /api/repos/{repo}/).
export const epicsOf = <T>(repo: string) => request<T>(repoApi(repo, '/epics'));
export const epicMember = (repo: string, epic: string, id: string, on: boolean) =>
  request<{ push_error?: string }>(repoApi(repo, `/epics/${encodeURIComponent(epic)}/tickets${on ? '' : `/${encodeURIComponent(id)}`}`), {
    method: on ? 'POST' : 'DELETE',
    body: on ? JSON.stringify({ id, from: '' }) : undefined,
  });

export const server: Server = {
  read: fetchFull,
  write: (repo, id, w) => send(repo, id, w.method, w.path, w.body),
};
