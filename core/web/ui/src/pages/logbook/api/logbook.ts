import { repoApi, request } from '@/shared/api';
import type { Entry } from '../model/list';

export const fetchLogbook = (repo: string) => request<{ tickets: Entry[] }>(repoApi(repo, '/logbook'));
