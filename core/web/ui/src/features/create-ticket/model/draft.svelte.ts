// The one draft the page holds, the open title box, and the notice after a
// draft was taken back or could not be saved. The sequence is draft.ts's.
import { request } from '@/shared/api';
import { dirty, drafts, noState, type Api, type Ticket, type Made, type State } from './draft';

export const create = $state<State>(noState());

// Whether a ticket holds text typed into its own fields; the app, which may
// see both features, says how to tell.
let typedIn = (_repo: string, _id: string) => false;
export const watchTyped = (f: typeof typedIn) => (typedIn = f);

const tickets = (repo: string) => `/api/repos/${encodeURIComponent(repo)}/tickets`;
const one = (d: Draft) => `${tickets(d.repo)}/${encodeURIComponent(d.id)}`;
const send = (method: string, path: string, body: unknown) => request(path, { method, body: JSON.stringify(body) });

const api: Api = {
  read: (d) => request<Ticket>(one(d)),
  patch: (d, fields, version) => send('PATCH', one(d), { ...fields, version }),
  setDod: (d, n, edit, version) => send('PATCH', `${one(d)}/dod/${n}`, { section: 'dod', ...edit, version }),
  addDod: (d, items) => send('POST', `${one(d)}/dod`, { section: 'dod', items }),
  tags: (d, add, remove) => send('POST', `${one(d)}/tags`, { add, remove }),
  remove: (d) => send('DELETE', one(d), { confirm: d.handle, version: d.version }),
  typedElsewhere: (d) => typedIn(d.repo, d.id),
};

export const { openBox, settle, submit, undo, saveDraft } = drafts(create, api, (repo, board, lane, title) =>
  send('POST', tickets(repo), { title, board, lane }) as Promise<Made>);

export const unsaved = () => !!create.draft && dirty(create.draft);
