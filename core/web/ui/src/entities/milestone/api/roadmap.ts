import { request } from '@/shared/api';
import type { Connectable, MilestoneFields, Roadmap, Slot, Written } from '../model/types';

const enc = encodeURIComponent;
const base = (repo: string) => `/api/repos/${enc(repo)}`;
const ms = (repo: string, id: string) => `${base(repo)}/milestones/${enc(id)}`;
const send = (method: string, path: string, body?: unknown) =>
  request<Written>(path, { method, body: body === undefined ? undefined : JSON.stringify(body) });

export const fetchRoadmap = (repo: string) => request<Roadmap>(`${base(repo)}/roadmap`);

// What the [+] of this kind on this milestone ('' for the far one) writes and may connect.
export const fetchConnectable = (repo: string, kind: Slot, id: string) =>
  request<Connectable>(`${base(repo)}/roadmap/connectable?kind=${kind}&id=${enc(id)}`);

// Each write answers the fresh roadmap, or throws with the server's message
// (the status says 400, 404 or 409).
export const createMilestone = (repo: string, f: MilestoneFields) => send('POST', `${base(repo)}/milestones`, f);
export const editMilestone = (repo: string, id: string, f: MilestoneFields) => send('PATCH', ms(repo, id), f);
export const connectMilestone = (repo: string, id: string, after: string[]) =>
  send('POST', `${ms(repo, id)}/connect`, { after });
export const nextColour = (repo: string, id: string) => send('POST', `${ms(repo, id)}/colour`);
export const unplaceMilestone = (repo: string, id: string) => send('POST', `${ms(repo, id)}/unplace`);
