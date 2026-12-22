import { repoApi, request } from '@/shared/api';
import type { Ticket } from '../model/types';

// all: every ticket in no epic that ever was, filed ones included.
export const fetchUnassigned = (repo: string, all = false) =>
  request<Ticket[]>(repoApi(repo, all ? '/unassigned?all=1' : '/unassigned'));
