import { repoApi, request } from '@/shared/api';
import type { Lane } from '../model/types';

export const fetchLanes = (repo: string) => request<Lane[]>(repoApi(repo, '/lanes'));
