import { projectRequest, request } from '@/shared/api';
import type { PhoneInfo } from '../model/types';

// project: the one asked about, where the page as a whole has chosen none.
export const fetchPhone = (project?: string) =>
  project === undefined ? projectRequest<PhoneInfo>('/api/phone') : request<PhoneInfo>(`/p/${encodeURIComponent(project)}/api/phone`);
