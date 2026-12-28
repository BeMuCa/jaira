import { projectRequest as request } from '@/shared/api';
import type { Workers } from '../model/workers';

export const fetchWorkers = (signed: unknown) => request<Workers>('/api/workers', { method: 'POST', body: JSON.stringify(signed), signal: AbortSignal.timeout(30_000) });
