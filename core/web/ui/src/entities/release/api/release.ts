import { request } from '@/shared/api';
import type { ReleaseInfo } from '../model/types';

const path = (repo: string) => `/api/repos/${encodeURIComponent(repo)}/release`;

export const fetchRelease = (repo: string) => request<ReleaseInfo>(path(repo));

// Records the running version as read, in the file the terminal board reads.
export const markReleaseSeen = (repo: string) => request<{ ok: boolean }>(`${path(repo)}/seen`, { method: 'POST', body: '{}' });
