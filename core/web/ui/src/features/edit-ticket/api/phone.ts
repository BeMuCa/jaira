import { change, type Open } from '@/entities/phone';
import { noted, type Recorded } from '@/shared/lib/push';

export type Assigned = Recorded & { push_error?: string; not_queued?: string };
export type Created = Assigned & { id: string; handle: string; epic_error?: string };

// A write of a phone, signed: id is the change's number, which jaira carries
// out once, at the time on the computer's clock. repo is the key of a board
// that is its own project.
const signedChange = <T>(repo: string, open: Open, kind: 'assign' | 'create', body: object, id: string, at: number) =>
  noted(repo, () => change<T>(repo, kind, body, { open, id, at }));

export const assignByPhone = (repo: string, open: Open, body: { ticket: string; assignee: string; was: string }, id: string, at: number) =>
  signedChange<Assigned>(repo, open, 'assign', body, id, at);

export const createByPhone = (repo: string, open: Open, body: object, id: string, at: number) =>
  signedChange<Created>(repo, open, 'create', body, id, at);
