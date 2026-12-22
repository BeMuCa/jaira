// The one draft the page holds, the open title box, and the notice after a
// draft was taken back or could not be saved. The sequence is draft.ts's.
import { request } from '@/shared/api';
import { noted } from '@/shared/lib/push';
import { message } from '@/shared/lib/message';
import { dirty, drafts, noState, type Api, type Draft, type Ticket, type Made, type State } from './draft';

export const create = $state<State>(noState());

// Whether a ticket holds text typed into its own fields; the app, which may
// see both features, says how to tell.
let typedIn = (_repo: string, _id: string) => false;
export const watchTyped = (f: typeof typedIn) => (typedIn = f);

const tickets = (repo: string) => `/api/repos/${encodeURIComponent(repo)}/tickets`;
const one = (d: Draft) => `${tickets(d.repo)}/${encodeURIComponent(d.id)}`;
const send = (repo: string, method: string, path: string, body: unknown) =>
  noted(repo, () => request(path, { method, body: JSON.stringify(body) }));
const write = (d: Draft, method: string, path: string, body: unknown) => send(d.repo, method, path, body);

const api: Api = {
  // A file that is there but cannot be read answers 404 too, and so does a
  // repository the server does not know. The board tells them apart: it is a
  // 404 for the repository, and its warnings name an unreadable file. Only a
  // deletion is passed on with the status.
  read: (d) =>
    request<Ticket>(one(d)).catch(async (e: { status?: number }) => {
      if (e.status !== 404) throw e;
      const board = await request<{ warnings: string[] }>(`/api/repos/${encodeURIComponent(d.repo)}/board`).catch(
        (x: unknown) => {
          throw new Error(message(x));
        },
      );
      const why = board.warnings.find((w) => w.startsWith(`${d.id}-`));
      if (why) throw new Error(why);
      throw e;
    }),
  patch: (d, fields, version) => write(d, 'PATCH', one(d), { ...fields, version }),
  setDod: (d, n, edit, version) => write(d, 'PATCH', `${one(d)}/dod/${n}`, { section: 'dod', ...edit, version }),
  addDod: (d, items) => write(d, 'POST', `${one(d)}/dod`, { section: 'dod', items }),
  tags: (d, add, remove) => write(d, 'POST', `${one(d)}/tags`, { add, remove }),
  remove: (d) => write(d, 'DELETE', one(d), { confirm: d.handle, version: d.version }),
  typedElsewhere: (d) => typedIn(d.repo, d.id),
};

export const { openBox, settle, submit, undo, saveDraft, discard } = drafts(create, api, (repo, board, lane, title) =>
  send(repo, 'POST', tickets(repo), { title, board, lane }) as Promise<Made>);

export const unsaved = () => !!create.draft && dirty(create.draft);
