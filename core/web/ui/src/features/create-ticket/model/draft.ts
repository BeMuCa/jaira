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
  known: Partial<Values>; // what the ticket held for a field when the form last knew
  unsure: Partial<Record<Field, string[]>>; // text sent with no answer yet
  shown: Partial<Values>; // other text the person was told of: Save replaces it
  shownAt: number; // when, so that a press nobody could have meant is ignored
  removing?: boolean; // its delete is out: the form takes no text
}

type Field = 'goal' | 'context' | 'assignee';

// The ticket as a read or a field write answers it.
export type Held = Partial<Values> & { version?: string };

export interface Item {
  text: string;
  state: string; // todo, doing, done or superseded
}

export interface Api {
  // The DoD items the ticket holds now, dropped ones too.
  dod(d: Draft): Promise<Item[]>;
  fields(d: Draft): Promise<Held>;
  // Refused with status 409 when the ticket was written since `version`.
  patch(d: Draft, fields: Partial<Values>, version: string): Promise<Held>;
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

const FIELDS: readonly Field[] = ['goal', 'context', 'assignee'];

const unsavedField = (d: Draft, k: keyof Values) => d.typed[k].trim() !== d.saved[k].trim() || k in d.shown;
export const dirty = (d: Draft) => (Object.keys(d.typed) as (keyof Values)[]).some((k) => unsavedField(d, k));

// Nothing but the title was ever set.
export const untouched = (d: Draft) => !dirty(d) && Object.values(d.saved).every((v) => v.trim() === '');

async function part<T>(name: string, run: () => Promise<T>): Promise<T> {
  try {
    return await run();
  } catch (e) {
    throw new Error(`Not saved: ${name} (${message(e)})`);
  }
}

// What `saved` holds while a request is out, and after it failed: whether it
// landed is not known, so the field is sent again whatever is typed by then.
const UNKNOWN = '\0';

// Make the ticket's DoD say what was typed. Only lines this form sent are ever
// rewritten or retired; a removed one is set to the dropped state, because no
// call deletes a line. A line somebody ticked or started since is left as it
// is; the answer names those no typed line claims.
async function saveDod(d: Draft, api: Api, text: string): Promise<string[]> {
  const held = await api.dod(d);
  const missing = lines(text);
  const mine = (t: string) => d.sent.includes(t);
  const free: number[] = []; // open lines of this form that no typed line claims
  const stays: string[] = [];
  held.forEach((h, i) => {
    if (h.state === 'superseded') return;
    const at = missing.indexOf(norm(h.text));
    if (at >= 0) missing.splice(at, 1);
    else if (!mine(norm(h.text))) return;
    else if (h.state === 'todo') free.push(i + 1);
    else stays.push(norm(h.text));
  });
  const back: number[] = []; // dropped lines of this form, typed again
  const items = missing.filter((l) => {
    const i = held.findIndex((h, i) => h.state === 'superseded' && !back.includes(i + 1) && norm(h.text) === l && mine(l));
    if (i >= 0) back.push(i + 1);
    return i < 0;
  });
  // The first typed line takes the place of the template line.
  if (items.length && held.length === 1 && held[0].state === 'todo' && PLACEHOLDER.test(held[0].text)) free.push(1);
  d.sent.push(...items); // before the calls: an answer may get lost
  for (const n of back) await api.setDod(d, n, { state: 'todo' });
  for (const n of free) await api.setDod(d, n, items.length ? { text: items.shift()! } : { state: 'superseded' });
  if (items.length) await api.addDod(d, items);
  return stays;
}

// Write the changed fields over what the form knows the ticket to hold, and
// nothing else: a field somebody changed since is left alone and answered with
// its text, which only the Save button (`press`) may then replace.
async function saveFields(d: Draft, api: Api, typed: Values, changed: Field[], press: boolean): Promise<Partial<Values>> {
  for (let tries = 1; ; tries++) {
    const now = await api.fields(d);
    const other: Partial<Values> = {};
    const write: Partial<Values> = {};
    for (const k of changed) {
      const held = (now[k] ?? '').trim();
      const want = typed[k].trim();
      const told = d.shown[k];
      // Nothing to write: it is there already, or the person backed out of the
      // conflict by emptying the field or typing the other text.
      if (held === want || (told !== undefined && (!want || want === told))) {
        d.known[k] = held;
        d.saved[k] = typed[k];
        delete d.shown[k];
        delete d.unsure[k];
      } else if (held === (d.known[k] ?? '') || d.unsure[k]?.includes(held) || (press && held === d.shown[k])) {
        write[k] = want;
      } else {
        other[k] = held;
      }
    }
    const fields = Object.keys(write) as Field[];
    if (!fields.length) return other;
    for (const k of fields) {
      d.saved[k] = UNKNOWN;
      (d.unsure[k] ??= []).push(write[k]!); // before the call: an answer may get lost
    }
    try {
      const after = await api.patch(d, write, now.version ?? '');
      for (const k of fields) {
        // The server answers an assignee by the person's name, not as sent.
        d.known[k] = k === 'assignee' ? (after[k] ?? write[k]) : write[k];
        d.saved[k] = typed[k];
        delete d.unsure[k];
        delete d.shown[k];
      }
      return other;
    } catch (e) {
      // 409: written since the read, by anybody and anything. Look again.
      if ((e as { status?: number }).status !== 409 || tries === 3) throw e;
      for (const k of fields) d.unsure[k]!.pop();
    }
  }
}

// Send what is not saved yet, in three parts. What went through is marked on
// the draft, so a retry sends the rest; the DoD items are compared with what
// the ticket holds, so none lands twice even when an answer was lost.
export async function save(d: Draft, api: Api, press = false): Promise<void> {
  const typed = { ...d.typed }; // typing goes on while this runs
  const changed = FIELDS.filter((k) => unsavedField(d, k));
  const kept: string[] = []; // what stays on the ticket against what was typed
  let other: Partial<Values> = {};
  if (changed.length) {
    other = await part(changed.join(', '), () => saveFields(d, api, typed, changed, press));
    for (const [k, text] of Object.entries(other)) {
      const then = typed[k as Field].trim() ? 'Save again replaces it' : 'it stays';
      kept.push(`${k} (changed elsewhere, now "${text}"; ${then})`);
    }
  }
  if (typed.dod.trim() !== d.saved.dod.trim()) {
    d.saved.dod = UNKNOWN;
    const stays = await part('the definition of done', () => saveDod(d, api, typed.dod));
    if (stays.length) {
      // Shown again, and unsaved until the next save has seen it.
      d.typed.dod = [d.typed.dod, ...stays].filter((l) => l.trim()).join('\n');
      kept.push(`the definition of done (${stays.map((l) => `"${l}"`).join(', ')} ticked or started since; it stays on the ticket and is shown again)`);
    } else d.saved.dod = typed.dod;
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
  if (kept.length) {
    // Only now is the person told, so only now may a Save replace it.
    Object.assign(d.shown, other);
    if (Object.keys(other).length) d.shownAt = Date.now();
    throw new Error(`Not saved: ${kept.join('; ')}.`);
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
  let out = 0; // runs waiting or going
  function queued<T>(run: () => Promise<T>): Promise<T> {
    out++;
    const next = queue.then(run, run).finally(() => out--);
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
      typed: noValues(), saved: noValues(), sent: [], sentTags: [], known: {}, unsure: {}, shown: {}, shownAt: 0,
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
      // A double click is one press: none counts while anything runs, or before
      // a conflict could have been read.
      if (!d || out || Date.now() - d.shownAt < 1000) return Promise.resolve();
      return queued(async () => {
        if (s.draft !== d) return;
        s.busy = true;
        try {
          await save(d, api, true);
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
