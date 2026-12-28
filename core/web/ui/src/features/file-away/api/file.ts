import { repoApi, request } from '@/shared/api';
import { noted, type Recorded } from '@/shared/lib/push';

export type Filed = Recorded & {
  lane: string;
  filed: { id: string; handle: string; title: string }[];
  kept: string[];
  push_error?: string;
  not_queued?: string;
};

export const postFileAway = (repo: string, board: string, ids: string[]) =>
  noted(repo, () => request<Filed>(repoApi(repo, '/logbook'), { method: 'POST', body: JSON.stringify({ board, ids }) }));
