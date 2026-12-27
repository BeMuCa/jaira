import { sign, type Open } from '@/entities/phone';
import { Refused, request } from '@/shared/api';
import { noted, type Recorded } from '@/shared/lib/push';

// Longer than a slow remote takes a push; a phone that lost its network may
// never hear.
const SENT_MS = 60_000;

export type Assigned = Recorded & { push_error?: string; not_queued?: string };

// The assignee write of a phone, signed: id is the change's number, which jaira
// carries out once, at the time on the computer's clock. repo is the key of a
// board that is its own project.
export function assignByPhone(repo: string, open: Open, body: { ticket: string; assignee: string; was: string }, id: string, at: number) {
  return noted(repo, async () => {
    const signed = await sign(open, 'change', repo, JSON.stringify({ id, kind: 'assign', body, at }));
    try {
      return await request<Assigned>(`/p/${encodeURIComponent(repo)}/api/changes`, { method: 'POST', body: JSON.stringify(signed), signal: AbortSignal.timeout(SENT_MS) });
    } catch (e) {
      // It went through, and only the answer was lost: on the way, or to a
      // browser that then sent the request a second time by itself.
      if (e instanceof Refused && e.made) return e.made as Assigned;
      throw e;
    }
  });
}
