import { change, sign, type Signing } from '@/entities/phone';
import { READ_MS, request } from '@/shared/api';
import type { Messages, Milestone } from '../model/types';

const of = (project: string, path: string) => `/p/${encodeURIComponent(project)}/api/${path}`;
const post = (body: unknown): RequestInit => ({ method: 'POST', body: JSON.stringify(body) });

// How much is not read: the messages, and the questions nobody answered.
export const fetchUnread = (project: string) => request<{ unread: number }>(of(project, 'messages/unread'));

// person: whose conversation comes with it, '' for nobody's. by: how the reading is
// signed, undefined on the computer itself; so for each write below.
export async function fetchMessages(project: string, person: string, by?: Signing): Promise<Messages> {
  const path = of(project, `messages?${new URLSearchParams({ with: person })}`);
  if (!by) return request(path);
  const signed = await sign(by.open, 'look', project, JSON.stringify({ ids: [], last: [], at: by.at }));
  return request(path, { ...post(signed), signal: AbortSignal.timeout(READ_MS) });
}

export const sendMessage = (project: string, to: string, text: string, by?: Signing) =>
  by ? change<{ warning?: string }>(project, 'message', { to, text }, by) : request<{ warning?: string }>(of(project, 'messages/send'), post({ to, text }));

export const markNotices = (project: string, keys: string[], as: 'read' | 'done', by?: Signing) =>
  by ? change<unknown>(project, as, { keys }, by) : request<unknown>(of(project, `messages/${as}`), post({ keys }));

export const fetchMilestone = (project: string, id: string) => request<Milestone>(of(project, `milestones/${encodeURIComponent(id)}`));
