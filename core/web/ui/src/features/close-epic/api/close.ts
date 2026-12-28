import { repoApi, request } from '@/shared/api';
import type { SyncState } from '@/entities/sync';

const epicPath = (repo: string, name: string) => repoApi(repo, `/epics/${encodeURIComponent(name)}`);

// Writes "status: closed" onto refs/jaira/epics/<name> and pushes it, as
// 'jaira epic close' does. Without force an epic that still counts an
// unfinished ticket answers 409 and nothing is written.
export const closeEpic = (repo: string, name: string, force = false) =>
  request<SyncState>(`${epicPath(repo, name)}/close`, { method: 'POST', body: JSON.stringify({ force }) });

// Takes the closing back, as 'jaira epic reopen' does.
export const reopenEpic = (repo: string, name: string) =>
  request<SyncState>(`${epicPath(repo, name)}/reopen`, { method: 'POST' });
