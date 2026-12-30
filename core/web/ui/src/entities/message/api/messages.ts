import { change, sign, type Signing } from '@/entities/phone';
import { projectKey, READ_MS, request } from '@/shared/api';
import type { Messages, Milestone } from '../model/types';

// How much is not read. read_only: this address shows the messages only to an
// unlocked device.
export const fetchUnread = () => request<{ unread: number; read_only?: boolean }>('/api/messages/unread');

const post = (body: unknown): RequestInit => ({ method: 'POST', body: JSON.stringify(body) });

// person: whose conversation comes with it, '' for nobody's. by: how the reading is
// signed, undefined on the computer itself; so for each write below.
export async function fetchMessages(person: string, by?: Signing): Promise<Messages> {
  const path = `/api/messages?${new URLSearchParams({ with: person })}`;
  if (!by) return request(path);
  const signed = await sign(by.open, 'look', projectKey(), JSON.stringify({ ids: [], last: [], at: by.at }));
  return request(path, { ...post(signed), signal: AbortSignal.timeout(READ_MS) });
}

export const sendMessage = (to: string, text: string, by?: Signing) =>
  by ? change<{ warning?: string }>('message', { to, text }, by) : request<{ warning?: string }>('/api/messages/send', post({ to, text }));

export const markNotices = (keys: string[], as: 'read' | 'done', by?: Signing) =>
  by ? change<unknown>(as, { keys }, by) : request<unknown>(`/api/messages/${as}`, post({ keys }));

export const fetchMilestone = (id: string) => request<Milestone>(`/api/milestones/${encodeURIComponent(id)}`);
