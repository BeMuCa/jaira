import { request } from '@/shared/api';
import type { FullTicket } from '../model/full';

export const fetchFull = (repo: string, id: string) =>
  request<FullTicket>(`/api/repos/${encodeURIComponent(repo)}/tickets/${encodeURIComponent(id)}`);
