import { Refused, request } from '@/shared/api';
import { sign, type Open } from '../model/passkey';

// The signature a phone puts under a write: its open session, the write's
// number, and the time on the computer's clock.
export interface Signing { open: Open; id: string; at: number }

// Longer than a slow remote takes a push; a phone that lost its network may
// never hear.
const SENT_MS = 60_000;

// A write from outside the computer, in the project under this key. kind and
// body are what 'jaira web' takes there for the write itself.
export async function change<T>(project: string, kind: 'create' | 'assign' | 'message' | 'read' | 'done' | 'close' | 'away', body: unknown, { open, id, at }: Signing): Promise<T> {
  const signed = await sign(open, 'change', project, JSON.stringify({ id, kind, body, at }));
  try {
    return await request<T>(`/p/${encodeURIComponent(project)}/api/changes`, { method: 'POST', body: JSON.stringify(signed), signal: AbortSignal.timeout(SENT_MS) });
  } catch (e) {
    // It went through, and only the answer was lost: on the way, or to a browser
    // that then sent the request a second time by itself.
    if (e instanceof Refused && e.made) return e.made as T;
    throw e;
  }
}
