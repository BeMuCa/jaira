// The one draft the page holds, the open title box, and the notice after a
// draft was taken back or could not be saved. The sequence is draft.ts's.
import { request } from '@/shared/api';
import { dirty, drafts, noState, type Api, type Made, type State } from './draft';

export const create = $state<State>(noState());

const tickets = (repo: string) => `/api/repos/${encodeURIComponent(repo)}/tickets`;
const one = (d: Draft) => `${tickets(d.repo)}/${encodeURIComponent(d.id)}`;
const send = (method: string, path: string, body: unknown) => request(path, { method, body: JSON.stringify(body) });

const api: Api = {
  dod: async (d) => (await request<{ dod_items?: { text: string }[] }>(one(d))).dod_items?.map((i) => i.text) ?? [],
  patch: (d, fields) => send('PATCH', one(d), fields),
  setDod: (d, n, text) => send('PATCH', `${one(d)}/dod/${n}`, { section: 'dod', text }),
  addDod: (d, items) => send('POST', `${one(d)}/dod`, { section: 'dod', items }),
  addTags: (d, tags) => send('POST', `${one(d)}/tags`, { add: tags }),
  remove: (d) => send('DELETE', one(d), { confirm: d.handle, version: d.version }),
};

export const { settle, submit, undo, saveDraft } = drafts(create, api, (repo, board, lane, title) =>
  send('POST', tickets(repo), { title, board, lane }) as Promise<Made>);

export function openBox(repo: string, board: string, lane: string) {
  // A title half typed is moved along, not thrown away.
  create.box = { repo, board, lane, title: create.box?.title ?? '', error: '', busy: false };
}

export const unsaved = () => !!create.draft && dirty(create.draft);
