import type { OpenQuestion, SeenQuestion } from '@/entities/message';
import { change, sign, type Signing } from '@/entities/phone';
import { projectKey, request } from '@/shared/api';

// closed: how many are not open any more; problems: why the others still are.
export interface Closed { closed: number; problems: string[] }

// The open questions of the chats as jaira web reads them from their records, with
// no cockpit. problem: why some may be missing, '' for none.
export const fetchQuestions = async ({ open, at }: Signing) =>
  request<{ questions: OpenQuestion[]; problem: string }>('/api/questions', { method: 'POST', body: JSON.stringify(await sign(open, 'look', projectKey(), JSON.stringify({ ids: [], last: [], at }))), signal: AbortSignal.timeout(10_000) });

// Closes them without an answer: no session hears of it. by: undefined on the
// computer itself.
export function closeQuestions(all: readonly SeenQuestion[], by?: Signing): Promise<Closed> {
  const body = { questions: all.map(({ file, text }) => ({ file, text })) };
  return by ? change<Closed>('close', body, by) : request<Closed>('/api/questions/close', { method: 'POST', body: JSON.stringify(body) });
}
