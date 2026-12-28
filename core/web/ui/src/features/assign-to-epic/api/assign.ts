import { repoApi, request } from '@/shared/api';
import type { SyncState } from '@/entities/sync';

const tickets = (repo: string, epic: string) => repoApi(repo, `/epics/${encodeURIComponent(epic)}/tickets`);

// Writes the epic's ref and pushes it; with from set it takes the ticket out
// of that epic too, a move. Answers with the sync record, whose push_error
// says whether the push reached the remote; a failed write throws with the
// server's message, which names the step that failed. A closed epic answers
// 409 unless force is set; the page sets it only after the person confirmed.
export const assignToEpic = (repo: string, epic: string, id: string, from = '', force = false) =>
  request<SyncState>(tickets(repo, epic), { method: 'POST', body: JSON.stringify({ id, from, force }) });

export const removeFromEpic = (repo: string, epic: string, id: string) =>
  request<SyncState>(`${tickets(repo, epic)}/${encodeURIComponent(id)}`, { method: 'DELETE' });
