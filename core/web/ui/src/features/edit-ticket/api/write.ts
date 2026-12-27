import { fetchFull, type FullTicket } from '@/entities/ticket';
import { repoApi, request } from '@/shared/api';
import { noted, type Recorded } from '@/shared/lib/push';
import type { Server } from '../model/drafts';
import { wrote } from './seen';

// What a ticket write answers beside the ticket itself.
export type Answer = FullTicket & Recorded & { push_error?: string; not_queued?: string; trim_error?: string; dod_unticked?: number };

const ticketPath = (repo: string, id: string, path: string) => repoApi(repo, `/tickets/${encodeURIComponent(id)}${path}`);

// The writes that change a ticket a decision can still be taken on.
const EDITS = /^\/(dod|notes|tags|milestones|claim|release)\b/;

export async function send(repo: string, id: string, method: string, path: string, body?: unknown) {
  // shortcut: a write that names no version is preceded by a read, so another
  // writer's change in the milliseconds between passes as ours; have the server
  // answer the version it wrote over if that bites.
  const before = (body as { version?: string } | undefined)?.version
    ?? (EDITS.test(path) ? await fetchFull(repo, id).then((t) => t.version, () => undefined) : undefined);
  const t = await noted(repo, () => request<Answer>(ticketPath(repo, id, path), { method, body: body === undefined ? undefined : JSON.stringify(body) }),
    path === '/milestones' ? id : undefined);
  if (before && t.version && t.id === id) wrote(repo, id, before, t.version);
  return t;
}

export const createTicket = (repo: string, body: unknown) =>
  noted(repo, () => request<Answer>(repoApi(repo, '/tickets'), { method: 'POST', body: JSON.stringify(body) }));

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
