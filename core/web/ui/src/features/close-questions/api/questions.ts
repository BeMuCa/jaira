import type { OpenQuestion, SeenQuestion } from '@/entities/message';
import { change, sign, type Signing } from '@/entities/phone';
import { request } from '@/shared/api';

const of = (project: string, path: string) => `/p/${encodeURIComponent(project)}/api/questions${path}`;

// closed: how many are not open any more; problems: why the others still are.
interface Closed { closed: number; problems: string[] }

// The open questions of the chats as jaira web reads them from their records, with
// no cockpit. problem: why some may be missing, '' for none.
export const fetchQuestions = async (project: string, { open, at }: Signing) =>
  request<{ questions: OpenQuestion[]; problem: string }>(of(project, ''), { method: 'POST', body: JSON.stringify(await sign(open, 'look', project, JSON.stringify({ ids: [], last: [], at }))), signal: AbortSignal.timeout(10_000) });

// Closes them without an answer: no session hears of it. by: undefined on the
// computer itself.
export function closeQuestions(project: string, all: readonly SeenQuestion[], by?: Signing): Promise<Closed> {
  const body = { questions: all.map(({ file, text }) => ({ file, text })) };
  return by ? change<Closed>(project, 'close', body, by) : request<Closed>(of(project, '/close'), { method: 'POST', body: JSON.stringify(body) });
}
