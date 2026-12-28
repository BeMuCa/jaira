import { repoApi, request } from '@/shared/api';
import type { SyncState } from '../model/types';

export const fetchSync = (repo: string) => request<SyncState>(repoApi(repo, '/sync'));
