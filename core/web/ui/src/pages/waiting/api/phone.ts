import { request } from '@/shared/api';
import type { Answer } from '../model/ask';
import type { PhoneInfo } from '../model/decide';

const post = (path: string, body: unknown) => request<{ ok: boolean }>(path, { method: 'POST', body: JSON.stringify(body) });

export const fetchPhone = () => request<PhoneInfo>('/api/phone');
export const checkCode = (code: string) => post('/api/phone/code', { code });
export const sendPhone = (registration: unknown) => post('/api/phone', registration);
export const sendDecision = (signed: unknown) => post('/api/decisions', signed);

// Given up after a while: a phone that lost its network may never hear.
const ask = <T>(path: string, signed: unknown) => request<T>(path, { method: 'POST', body: JSON.stringify(signed), signal: AbortSignal.timeout(10_000) });
export const sendAsk = (signed: unknown) => ask<{ ok: boolean }>('/api/asks', signed);
export const fetchAnswers = (signed: unknown) => ask<{ answers: Answer[] }>('/api/asks/answers', signed);
