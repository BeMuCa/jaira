import { repoApi, request } from '@/shared/api';
import type { BoardLanes } from '../model/types';

export const fetchBoards = (repo: string) => request<BoardLanes[]>(repoApi(repo, '/boards'));
