import { projectRequest as request } from '@/shared/api';
import type { SyncState } from '@/entities/sync';
import type { Answer } from '../model/waiting';

export const fetchWaiting = () => request<Answer>('/api/waiting');
export const fetchSync = () => request<SyncState>('/api/sync');
