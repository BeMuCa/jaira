import { fetchFull, type FullTicket } from '@/entities/ticket';
import { repoApi, request } from '@/shared/api';
import { noted, type Recorded } from '@/shared/lib/push';
import type { Server } from '../model/drafts';
import { wrote } from './seen';

// What a ticket write answers beside the ticket itself.
export type Answer = FullTicket & Recorded & { push_error?: string; not_queued?: string; trim_error?: string; dod_unticked?: number; fetch_error?: string; noted?: { from: string; to: string } };

const ticketPath = (repo: string, id: string, path: string) => repoApi(repo, `/tickets/${encodeURIComponent(id)}${path}`);

// The writes that change a ticket a decision can still be taken on.
const EDITS = /^\/(dod|tags)\b/;
// The writes that answer what they were applied to: on a ref they fetch first.
const NOTED = /^\/(notes|claim|release)$/;

export async function send(repo: string, id: string, method: string, path: string, body?: unknown) {
  // A note, claim or release fetches before it writes on a ref, so only its
  // answer knows what it was applied to (noted). A milestone write leaves the ticket as it is.
  // shortcut: the other writes that name no version change a current file only
  // and are preceded by a read, so another writer's change in the milliseconds
  // between passes as ours; answer them as a note is if that bites.
  const before = (body as { version?: string } | undefined)?.version
    ?? (EDITS.test(path) ? await fetchFull(repo, id).then((t) => t.version, () => undefined) : undefined);
  const t = await noted(repo, () => request<Answer>(ticketPath(repo, id, path), { method, body: body === undefined ? undefined : JSON.stringify(body) }),
    path === '/milestones' ? id : undefined);
  const step = NOTED.test(path) ? t.noted : before && t.version ? { from: before, to: t.version } : undefined;
  if (step && t.id === id) wrote(repo, id, step.from, step.to);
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
