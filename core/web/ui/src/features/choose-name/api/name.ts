import { request } from '@/shared/api';

export type NameQuestion = { ask: boolean; suggested: string };

export const fetchName = () => request<NameQuestion>('/api/name');

// Keeps the name for every board of this computer, as 'jaira whoami --set'
// does; an empty one says no, and nobody asks again. A name somebody else on
// the board has answers 409 unless join says that is the same person.
export const setName = (name: string, join = false) =>
  request('/api/name', { method: 'POST', body: JSON.stringify({ name, join }) });
