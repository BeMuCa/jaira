import { projectRequest as request } from '@/shared/api';
import type { Summary } from '../model/summary';

export const fetchSummary = (signed: unknown) => request<Summary>('/api/summary', { method: 'POST', body: JSON.stringify(signed), signal: AbortSignal.timeout(10_000) });
