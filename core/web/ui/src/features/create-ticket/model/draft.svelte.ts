// The one draft the page holds, the open title box, and the notice after a
// draft was taken back or could not be saved.
import { request } from '@/shared/api';
import { dirty, leave, noValues, oneLine, save, type Api, type Draft } from './draft';

interface Made {
  id: string;
  handle: string;
  title: string;
  version: string;
}

export interface Box {
  repo: string;
  board: string;
  lane: string;
  title: string;
  error: string;
  busy: boolean;
}

export const create = $state({
  draft: null as Draft | null,
  box: null as Box | null,
  // The ticket made last: it stays on screen under a filter it does not match.
  made: '',
  busy: false,
  error: '', // why the form's text is not saved
  removed: null as Draft | null, // what Undo creates again
});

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

// Saves and leaves run one after another, never two on one draft at once.
let queue: Promise<unknown> = Promise.resolve();
function queued<T>(run: () => Promise<T>): Promise<T> {
  const next = queue.then(run, run);
  queue = next.catch(() => {});
  return next;
}

export function openBox(repo: string, board: string, lane: string) {
  // A title half typed is moved along, not thrown away.
  create.box = { repo, board, lane, title: create.box?.title ?? '', error: '', busy: false };
}

// Enter in the title box: one ticket however often it is pressed. It answers
// the draft to open, or null when nothing was created.
export async function submit(): Promise<Draft | null> {
  const box = create.box;
  if (!box || box.busy) return null;
  const title = oneLine(box.title).trim();
  if (!title) {
    create.box = null;
    return null;
  }
  box.busy = true;
  box.error = '';
  // A draft that still holds unsaved text is settled first, or it is not replaced.
  if (create.draft && !(await settle())) {
    box.busy = false;
    box.error = 'The ticket before this one is not saved yet.';
    return null;
  }
  const made = await make(box.repo, box.board, box.lane, title).catch((e: Error) => {
    box.error = e.message;
    return null;
  });
  box.busy = false;
  if (made && create.box === box) create.box = null;
  return made;
}

async function make(repo: string, board: string, lane: string, title: string): Promise<Draft> {
  const t = (await send('POST', tickets(repo), { title, board, lane })) as Made;
  const d: Draft = {
    repo, board, lane, id: t.id, handle: t.handle, title: t.title, version: t.version,
    typed: noValues(), saved: noValues(),
  };
  create.draft = d;
  create.made = d.id;
  create.error = '';
  create.removed = null;
  return create.draft!;
}

// The Save button: what went through is kept, the form closes when all did.
export function saveDraft(): Promise<boolean> {
  return queued(async () => {
    const d = create.draft;
    if (!d) return true;
    create.busy = true;
    try {
      await save(d, api);
      create.error = '';
      if (dirty(d)) return false;
      create.draft = null;
      return true;
    } catch (e) {
      create.error = (e as Error).message;
      return false;
    } finally {
      create.busy = false;
    }
  });
}

// The draft is left. True when it is dealt with: saved, kept or removed. False
// keeps it, its text and the reason.
export function settle(): Promise<boolean> {
  return queued(async () => {
    const d = create.draft;
    if (!d) return true;
    try {
      const left = await leave(d, api);
      create.error = '';
      if (dirty(d)) return false; // typed on while it was saving
      if (create.draft === d) create.draft = null;
      if (left === 'removed') create.removed = d;
      return true;
    } catch (e) {
      create.error = (e as Error).message;
      return false;
    }
  });
}

// Undo: the same title in the same lane, under a new id.
export async function undo(): Promise<Draft | null> {
  const d = create.removed;
  if (!d) return null;
  create.removed = null;
  return make(d.repo, d.board, d.lane, d.title).catch((e: Error) => {
    create.removed = d;
    create.error = e.message;
    return null;
  });
}

export const unsaved = () => !!create.draft && dirty(create.draft);
