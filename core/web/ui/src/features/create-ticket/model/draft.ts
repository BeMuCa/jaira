// A ticket the page just created, and what was typed into its form. The rule
// of the whole file: keeping an empty ticket is better than losing one that
// holds anything, or text a person typed. Pure; the calls come in through Api.

import { message } from '../../../shared/lib/message.ts';

export interface Values {
  goal: string;
  context: string;
  dod: string; // one item a line
  assignee: string;
  tags: string; // separated by commas or spaces
}

export const noValues = (): Values => ({ goal: '', context: '', dod: '', assignee: '', tags: '' });

export interface Draft {
  repo: string;
  board: string;
  lane: string;
  id: string;
  handle: string;
  title: string;
  version: string; // of the ticket as it was created
  typed: Values;
  saved: Values;
  sent: string[]; // the DoD lines this form put on the ticket
  sentTags: string[]; // and the tags
  removing?: boolean; // its delete is out: the form takes no text
}

export interface Item {
  text: string;
  state: string; // todo, doing, done or superseded
}

export interface Api {
  // The DoD items the ticket holds now, dropped ones too.
  dod(d: Draft): Promise<Item[]>;
  patch(d: Draft, fields: Partial<Values>): Promise<unknown>;
  setDod(d: Draft, n: number, edit: { text?: string; state?: 'todo' | 'superseded' }): Promise<unknown>;
  addDod(d: Draft, items: string[]): Promise<unknown>;
  tags(d: Draft, add: string[], remove: string[]): Promise<unknown>;
  remove(d: Draft): Promise<unknown>;
}

export const oneLine = (s: string) => s.replace(/\s*[\r\n]+\s*/g, ' ');

// A DoD line as compared: the server collapses blank runs when it rewrites one.
const norm = (s: string) => s.trim().replace(/\s+/g, ' ');
const lines = (s: string) => s.split('\n').map(norm).filter(Boolean);
const names = (s: string) => s.split(/[\s,]+/).filter(Boolean);

// The line a ticket created without a DoD holds (core/ticket/body.go).
export const PLACEHOLDER = /^<A checkable statement.*>$/;

const FIELDS = ['goal', 'context', 'assignee'] as const;

export const dirty = (d: Draft) =>
  (Object.keys(d.typed) as (keyof Values)[]).some((k) => d.typed[k].trim() !== d.saved[k].trim());

// Nothing but the title was ever set.
export const untouched = (d: Draft) => !dirty(d) && Object.values(d.saved).every((v) => v.trim() === '');

async function part(name: string, run: () => Promise<unknown>) {
  try {
    await run();
  } catch (e) {
    throw new Error(`Not saved: ${name} (${message(e)})`);
  }
}

// What `saved` holds while a request is out, and after it failed: whether it
// landed is not known, so the field is sent again whatever is typed by then.
const UNKNOWN = '\0';

// Make the ticket's DoD say what was typed. Only lines this form sent are ever
// rewritten or retired; a removed one is set to the dropped state, because no
// call deletes a line.
async function saveDod(d: Draft, api: Api, text: string): Promise<void> {
  const held = await api.dod(d);
  const missing = lines(text);
  const mine = (t: string) => d.sent.includes(t);
  const free: number[] = []; // live lines of this form that no typed line claims
  held.forEach((h, i) => {
    if (h.state === 'superseded') return;
    const at = missing.indexOf(norm(h.text));
    if (at >= 0) missing.splice(at, 1);
    else if (mine(norm(h.text))) free.push(i + 1);
  });
  const back: number[] = []; // dropped lines of this form, typed again
  const items = missing.filter((l) => {
    const i = held.findIndex((h, i) => h.state === 'superseded' && !back.includes(i + 1) && norm(h.text) === l && mine(l));
    if (i >= 0) back.push(i + 1);
    return i < 0;
  });
  // The first typed line takes the place of the template line.
  if (items.length && held.length === 1 && PLACEHOLDER.test(held[0].text)) free.push(1);
  d.sent.push(...items); // before the calls: an answer may get lost
  for (const n of back) await api.setDod(d, n, { state: 'todo' });
  for (const n of free) await api.setDod(d, n, items.length ? { text: items.shift()! } : { state: 'superseded' });
  if (items.length) await api.addDod(d, items);
}

// Send what is not saved yet, in three requests. What went through is marked on
// the draft, so a retry sends the rest; the DoD items are compared with what
// the ticket holds, so none lands twice even when an answer was lost.
export async function save(d: Draft, api: Api): Promise<void> {
  const typed = { ...d.typed }; // typing goes on while this runs
  const changed = FIELDS.filter((k) => typed[k].trim() !== d.saved[k].trim());
  if (changed.length) {
    const fields = Object.fromEntries(changed.map((k) => [k, typed[k].trim()]));
    for (const k of changed) d.saved[k] = UNKNOWN;
    await part(changed.join(', '), () => api.patch(d, fields));
    for (const k of changed) d.saved[k] = typed[k];
  }
  if (typed.dod.trim() !== d.saved.dod.trim()) {
    d.saved.dod = UNKNOWN;
    await part('the definition of done', () => saveDod(d, api, typed.dod));
    d.saved.dod = typed.dod;
  }
  if (typed.tags.trim() !== d.saved.tags.trim()) {
    const tags = names(typed.tags);
    const kept = tags.map((t) => t.toLowerCase());
    const gone = d.sentTags.filter((t) => !kept.includes(t.toLowerCase()));
    d.saved.tags = UNKNOWN;
    d.sentTags.push(...tags);
    if (tags.length || gone.length) await part('the tags', () => api.tags(d, tags, gone));
    d.sentTags = tags;
    d.saved.tags = typed.tags;
  }
}

// The form is left, by whatever way. Unsaved text is saved; a ticket that never
// got more than its title is removed, unless anybody changed it since. True
// when it was removed.
export async function leave(d: Draft, api: Api): Promise<boolean> {
  if (dirty(d)) {
    await save(d, api);
    return false;
  }
  if (!untouched(d)) return false;
  // Text typed now would go to a ticket that may be gone by the answer.
  d.removing = true;
  try {
    await api.remove(d);
    return true;
  } catch {
    return false; // changed since, referenced, or the server is away: it stays
  } finally {
    d.removing = false;
  }
}

export interface Made {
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

export interface State {
  draft: Draft | null;
  box: Box | null;
  // The ticket made last: it stays on screen under a filter it does not match.
  made: string;
  busy: boolean;
  error: string; // why the form's text is not saved, or nothing was created
  removed: Draft[]; // what Undo creates again, the newest last
}

export const noState = (): State => ({ draft: null, box: null, made: '', busy: false, error: '', removed: [] });

type Post = (repo: string, board: string, lane: string, title: string) => Promise<Made>;

// What happens to the one draft, in order: creating, saving and leaving never
// run two at once, so none of them replaces a draft another is working on.
export function drafts(s: State, api: Api, post: Post) {
  let queue: Promise<unknown> = Promise.resolve();
  function queued<T>(run: () => Promise<T>): Promise<T> {
    const next = queue.then(run, run);
    queue = next.catch(() => {});
    return next;
  }

  // The draft is left. True when it is dealt with: saved, kept or removed.
  // False keeps it, its text and the reason.
  async function left(): Promise<boolean> {
    const d = s.draft;
    if (!d) return true;
    try {
      const removed = await leave(d, api);
      s.error = '';
      if (dirty(d)) return false; // typed on while it was saving
      if (s.draft === d) s.draft = null;
      if (removed) s.removed.push(d);
      return true;
    } catch (e) {
      s.error = message(e);
      return false;
    }
  }

  // A draft that still holds unsaved text is settled first, or it is not replaced.
  async function make(repo: string, board: string, lane: string, title: string): Promise<Draft> {
    if (!(await left())) throw new Error(`The ticket before this one is not saved yet. ${s.error}`.trim());
    const t = await post(repo, board, lane, title);
    s.draft = {
      repo, board, lane, id: t.id, handle: t.handle, title: t.title, version: t.version,
      typed: noValues(), saved: noValues(), sent: [], sentTags: [],
    };
    s.made = t.id;
    s.error = '';
    return s.draft;
  }

  return {
    // A title half typed is moved along, not thrown away; one being created
    // stays where it is, or Enter would create it a second time.
    openBox(repo: string, board: string, lane: string) {
      if (s.box?.busy) return;
      s.box = { repo, board, lane, title: s.box?.title ?? '', error: '', busy: false };
    },

    // Leave d; nothing to do when another draft has taken its place.
    settle: (d: Draft) => queued(async () => s.draft !== d || left()),

    // Enter in the title box: one ticket however often it is pressed. It answers
    // the draft to open, or null when nothing was created.
    async submit(): Promise<Draft | null> {
      const box = s.box;
      if (!box || box.busy) return null;
      const title = oneLine(box.title).trim();
      if (!title) {
        s.box = null;
        return null;
      }
      box.busy = true;
      box.error = '';
      const made = await queued(() => make(box.repo, box.board, box.lane, title)).catch((e: unknown) => {
        box.error = message(e);
        return null;
      });
      box.busy = false;
      if (made && s.box === box) s.box = null;
      return made;
    },

    // Undo: the same title in the same lane, under a new id. What it cannot
    // create stays on offer.
    async undo(): Promise<Draft | null> {
      const d = s.removed.pop();
      if (!d) return null;
      return queued(() => make(d.repo, d.board, d.lane, d.title)).catch((e: unknown) => {
        s.removed.push(d);
        s.error = message(e);
        return null;
      });
    },

    // The Save button: what went through is kept, the form closes when all did.
    // It saves the draft the press was on, and nothing when that one is gone.
    saveDraft: () => {
      const d = s.draft;
      return queued(async () => {
        if (!d || s.draft !== d) return;
        s.busy = true;
        try {
          await save(d, api);
          s.error = '';
          if (!dirty(d)) s.draft = null;
        } catch (e) {
          s.error = message(e);
        } finally {
          s.busy = false;
        }
      });
    },
  };
}
