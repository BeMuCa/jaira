import { request } from '@/shared/api';
import type { Settings, SettingsPatch } from '../model/types';

const url = (repo: string) => `/api/repos/${encodeURIComponent(repo)}/settings`;

export const fetchSettings = (repo: string) => request<Settings>(url(repo));

// Answers the settings as they read now, or throws with the server's message.
export const patchSettings = (repo: string, p: SettingsPatch) =>
  request<Settings>(url(repo), { method: 'PATCH', body: JSON.stringify(p) });
