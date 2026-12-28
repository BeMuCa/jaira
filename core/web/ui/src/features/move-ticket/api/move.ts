import { request } from '@/shared/api';
import type { Recorded } from '@/shared/lib/push';
import type { MoveInput, MoveResult } from '../model/moves';

// One endpoint for one ticket or many: its 200 carries the refusal data per
// ticket, which the single move's 409 would lose in the HTTP helper.
export const postMove = (repo: string, body: MoveInput) =>
  request<Recorded & { results: MoveResult[]; push_error?: string; not_queued?: string }>(`/api/repos/${encodeURIComponent(repo)}/tickets/move`, {
    method: 'POST',
    body: JSON.stringify(body),
  });
