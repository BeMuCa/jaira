import { projectRequest as request } from '@/shared/api';
import type { Answer } from '../model/waiting';

export const fetchWaiting = () => request<Answer>('/api/waiting');
