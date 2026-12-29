import { change, sign, type Signing } from '@/entities/phone';
import { projectKey, projectRequest as request } from '@/shared/api';
import type { AwayChange, AwayProjects } from '../model/types';

const post = (body: unknown): RequestInit => ({ method: 'POST', body: JSON.stringify(body) });

// by: how the reading is signed, undefined where nothing was signed yet; the answer
// then says whether it has to be.
export async function fetchAway(by?: Signing): Promise<AwayProjects> {
  if (!by) return request('/api/away');
  return request('/api/away', post(await sign(by.open, 'look', projectKey(), JSON.stringify({ ids: [], last: [], at: by.at }))));
}

// Answers with how all projects stand afterwards.
export const setAway = (to: AwayChange, by?: Signing) =>
  by ? change<AwayProjects>(projectKey(), 'away', to, by) : request<AwayProjects>('/api/away/set', post(to));
