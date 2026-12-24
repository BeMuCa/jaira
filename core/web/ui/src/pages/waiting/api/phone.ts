import { request } from '@/shared/api';
import type { PhoneInfo } from '../model/decide';

const post = (path: string, body: unknown) => request<{ ok: boolean }>(path, { method: 'POST', body: JSON.stringify(body) });

export const fetchPhone = () => request<PhoneInfo>('/api/phone');
export const checkCode = (code: string) => post('/api/phone/code', { code });
export const sendPhone = (registration: unknown) => post('/api/phone', registration);
export const sendDecision = (signed: unknown) => post('/api/decisions', signed);
