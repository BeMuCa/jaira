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
  own: { line: Own; tag: Own }; // the DoD lines and tags this form put there
  retired: string[]; // lines it set to the dropped state: typed again, they come back
  basis: string; // the ticket's version before the last add that got no answer
  known: Partial<Values>; // what the ticket held for a field when the form last knew
  unsure: Partial<Record<Field, string[]>>; // text sent with no answer yet
  shown: Partial<Values>; // other text the person was told of: Save replaces it
  shownAt: number; // when, so that a press nobody could have meant is ignored
  removing?: boolean; // its delete is out: the form takes no text
  gone?: 'deleted' | 'off'; // what the last read said; either offers Discard
}

type Field = 'goal' | 'context' | 'assignee';

// One kind of entry this form put on the ticket, by what became of it.
export interface Own {
  has: string[]; // seen there, and still typed
  sent: string[]; // sent with no answer yet
  dropped: string[]; // taken out of the text, not yet off the ticket
  asked: string[]; // of those, sent for removal with no answer yet
  told: string[]; // the person was told they were removed: Save puts them back
}
const noOwn = (): Own => ({ has: [], sent: [], dropped: [], asked: [], told: [] });

export interface Item {
  text: string;
  state: string; // todo, doing, done or superseded
}

// The ticket as a read answers it.
export type Held = Partial<Values & { assignee: string }> & {
  version?: string;
  assignee_names?: string[]; // every name of the assignee
  filed_away?: string; // its file, once archived, rejected or in the logbook
};
export type Ticket = Omit<Held, 'tags'> & { dod_items?: Item[]; tags?: string[] | null };

export interface Api {
  // Status 404 here means the ticket is deleted, and nothing else.
  read(d: Draft): Promise<Ticket>;
  // Both writes that carry a version are refused with status 409 when the
  // ticket was written since.
  patch(d: Draft, fields: Partial<Values>, version: string): Promise<unknown>;
  setDod(d: Draft, n: number, edit: { text?: string; state?: 'todo' | 'superseded' }, version: string): Promise<unknown>;
  addDod(d: Draft, items: string[]): Promise<unknown>;
  tags(d: Draft, add: string[], remove: string[]): Promise<unknown>;
  remove(d: Draft): Promise<unknown>;
  // Text typed into the ticket's own fields, outside this form.
  typedElsewhere(d: Draft): boolean;
}

export const oneLine = (s: string) => s.replace(/\s*[\r\n]+\s*/g, ' ');

// A DoD line as compared: the server collapses blank runs when it rewrites one.
const norm = (s: string) => s.trim().replace(/\s+/g, ' ');
const lines = (s: string) => s.split('\n').map(norm).filter(Boolean);
// A tag as the server writes it (core/tag).
const tagName = (s: string) => s.toLowerCase().replace(/_/g, '-').replace(/-+/g, '-').replace(/^-|-$/g, '');
const names = (s: string) => s.split(/[\s,]+/).map(tagName).filter(Boolean);

// The line a ticket created without a DoD holds (core/ticket/body.go).
export const PLACEHOLDER = /^<A checkable statement.*>$/;

const FIELDS: readonly Field[] = ['goal', 'context', 'assignee'];

export const dirty = (d: Draft) =>
  (Object.keys(d.typed) as (keyof Values)[]).some((k) => d.typed[k].trim() !== d.saved[k].trim());

// Nothing but the title was ever set.
export const untouched = (d: Draft) => !dirty(d) && Object.values(d.saved).every((v) => v.trim() === '');

const GONE = {
  deleted: 'the ticket was deleted elsewhere',
  off: 'the ticket is off the board (filed away, archived or rejected)',
};

// The read every write stands on, and the only thing that says the ticket is
// gone: a write's 404 is also what a filed-away ticket answers.
async function look(d: Draft, api: Api, name: string): Promise<Ticket> {
  const now = await part(name, () =>
    api.read(d).then(
      (t) => {
        d.gone = t.filed_away ? 'off' : undefined;
        return t;
      },
      (e) => {
        d.gone = (e as { status?: number }).status === 404 ? 'deleted' : undefined;
        throw e;
      },
    ),
  ).catch((e: unknown) => {
    if (!d.gone) throw e;
    return null;
  });
  if (!now || d.gone) throw new Error(`Not saved: ${GONE[d.gone!]}. Copy your text if you need it, then press Discard.`);
  return now;
}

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

// a without one of itself for each in b.
const minus = (a: string[], b: string[]) => {
  const left = [...b];
  return a.filter((x) => {
    const i = left.indexOf(x);
    if (i < 0) return true;
    left.splice(i, 1);
    return false;
  });
};
const both = (a: string[], b: string[]) => minus(a, minus(a, b));

// The one compare step for lines and tags: what is typed against what is on the
// ticket, given what this form put there. Only what the person changed is to be
// written; an entry of the form that somebody else took away is `gone`, and is
// put back only by a Save after that was said.
function compare(own: Own, want: string[], live: string[], press: boolean) {
  const missing = [...want];
  const extra: number[] = []; // live entries no typed one claims
  live.forEach((t, i) => {
    const at = missing.indexOf(t);
    if (at >= 0) missing.splice(at, 1);
    else extra.push(i);
  });
  const found = minus(want, missing);
  const landed = both(own.sent, found);
  // Typed again before it was off: as before, unless this form's own removal
  // may have landed.
  const back = both(own.dropped, minus(want, [...own.has, ...own.sent]));
  const sure = minus(back, own.asked);
  const free = minus(found, [...own.has, ...landed, ...sure]);
  own.has.push(...landed, ...sure, ...both(both(back, own.asked), free));
  own.sent = minus(own.sent, landed);
  own.dropped = minus(own.dropped, back);
  own.asked = minus(own.asked, back);
  // Taken out of the text by the person.
  for (const t of minus([...own.has, ...own.sent], want)) {
    const list = own.has.includes(t) ? own.has : own.sent;
    list.splice(list.indexOf(t), 1);
    own.dropped.push(t);
  }
  // Pending only while something is there to take off.
  own.dropped = both(own.dropped, extra.map((i) => live[i]));
  own.asked = both(own.asked, own.dropped);
  own.told = own.told.filter((t) => missing.includes(t));

  const mine = minus([...own.has, ...own.sent], found);
  const add: string[] = [];
  const gone: string[] = [];
  for (const t of missing) {
    const at = mine.indexOf(t);
    if (at < 0) add.push(t);
    else if (press && own.told.includes(t)) {
      mine.splice(at, 1); // the old entry is replaced by the one going out
      const list = own.has.includes(t) ? own.has : own.sent;
      list.splice(list.indexOf(t), 1);
      add.push(t);
    } else gone.push(t);
  }
  const left = [...own.dropped];
  const take = extra.filter((i) => {
    const at = left.indexOf(live[i]);
    if (at >= 0) left.splice(at, 1);
    return at >= 0;
  });
  return { add, gone, take };
}

// An add or a removal that is about to go out, or is answered.
function send(own: Own, texts: string[], removed: string[]) {
  own.told = own.told.filter((t) => !texts.includes(t));
  own.sent.push(...texts);
  own.asked.push(...removed);
}
// Refused: neither happened.
function unsent(own: Own, texts: string[], removed: string[]) {
  own.sent = minus(own.sent, texts);
  own.asked = minus(own.asked, removed);
}
function answered(own: Own, added: string[], removed: string[] = []) {
  own.sent = minus(own.sent, added);
  own.has.push(...added);
  own.dropped = minus(own.dropped, removed);
  own.asked = minus(own.asked, removed);
}

interface Write {
  name: string; // the part it belongs to
  run: () => Promise<unknown>;
  done: (answer: unknown) => void;
  undo?: () => void; // refused as stale: it did not happen
}

// The assignee reads back as the person's name, whichever name was sent.
const same = (now: Ticket, k: Field, held: string, text: string | undefined) =>
  text !== undefined &&
  (held === text || (k === 'assignee' && !!now.assignee_names?.some((n) => n.toLowerCase() === text.toLowerCase())));

// The fields: what to write over what the form knows the ticket to hold, and
// nothing else. A field somebody changed since is answered with its text, which
// only the Save button may then replace.
function fieldWrite(d: Draft, api: Api, now: Ticket, typed: Values, changed: Field[], press: boolean) {
  const other: Partial<Values> = {};
  const write: Partial<Values> = {};
  for (const k of changed) {
    const held = (now[k] ?? '').trim();
    const want = typed[k].trim();
    if (same(now, k, held, want)) {
      d.known[k] = held;
      d.saved[k] = typed[k];
      continue;
    }
    d.saved[k] = UNKNOWN; // unsaved, whatever is typed from here on
    const ours = same(now, k, held, d.known[k] ?? '') || d.unsure[k]?.some((t) => same(now, k, held, t));
    if (ours || (press && held === d.shown[k])) write[k] = want;
    else other[k] = held;
  }
  const fields = Object.keys(write) as Field[];
  const next: Write | undefined = fields.length
    ? {
        name: fields.join(', '),
        run: () => {
          for (const k of fields) (d.unsure[k] ??= []).push(write[k]!); // before the call: an answer may get lost
          return api.patch(d, write, now.version ?? '');
        },
        done: (answer) => {
          for (const k of fields) {
            // The server may store it otherwise than sent: that is what it holds
            // now, and no change of somebody else's to compare again.
            d.known[k] = (answer as Held | undefined)?.[k] ?? write[k];
            changed.splice(changed.indexOf(k), 1);
            d.saved[k] = typed[k];
            delete d.unsure[k];
            delete d.shown[k];
          }
        },
        undo: () => fields.forEach((k) => d.unsure[k]!.pop()),
      }
    : undefined;
  return { next, other };
}

// The definition of done: one write of it, or none. No call deletes a line, so
// a removed one is set to the dropped state; a line somebody ticked or started
// is never rewritten or retired, and is shown again instead.
function lineWrite(d: Draft, api: Api, now: Ticket, typed: Values, press: boolean) {
  const own = d.own.line;
  const held = (now.dod_items ?? []).map((h, i) => ({ ...h, n: i + 1, text: norm(h.text) }));
  const live = held.filter((h) => h.state !== 'superseded');
  const { add, gone, take } = compare(own, lines(typed.dod), live.map((h) => h.text), press);
  const stays = take.map((i) => live[i]).filter((h) => h.state !== 'todo').map((h) => h.text);
  own.dropped = minus(own.dropped, stays);
  own.has.push(...stays);
  const free = take.map((i) => live[i]).filter((h) => h.state === 'todo');
  const version = now.version ?? '';

  // One write of `text` onto the ticket, or of the removal of `old`.
  const write = (text: string[], old: string[], run: () => Promise<unknown>): Write => ({
    name: 'the definition of done',
    run: () => {
      send(own, text, old);
      if (text.length) d.basis = version;
      return run();
    },
    done: () => answered(own, text, old),
    undo: () => unsent(own, text, old),
  });

  let next: Write | undefined;
  const dropped = held.find((h) => h.state === 'superseded' && add.includes(h.text) && d.retired.includes(h.text));
  if (dropped) next = write([dropped.text], [], () => api.setDod(d, dropped.n, { state: 'todo' }, version));
  else if (free.length && add.length)
    next = write([add[0]], [free[0].text], () => api.setDod(d, free[0].n, { text: add[0] }, version));
  else if (free.length)
    next = write([], [free[0].text], () => {
      d.retired.push(free[0].text); // before the call: an answer may get lost
      return api.setDod(d, free[0].n, { state: 'superseded' }, version);
    });
  // The first typed line takes the place of the template line.
  else if (add.length && held.length === 1 && held[0].state === 'todo' && PLACEHOLDER.test(held[0].text))
    next = write([add[0]], [], () => api.setDod(d, 1, { text: add[0] }, version));
  else if (add.length) next = write(add, [], () => api.addDod(d, add));
  return { next, gone, stays };
}

function tagWrite(d: Draft, api: Api, now: Ticket, typed: Values, press: boolean) {
  const own = d.own.tag;
  const live = (now.tags ?? []).map(tagName);
  const { add, gone, take } = compare(own, [...new Set(names(typed.tags))], live, press);
  const remove = take.map((i) => live[i]);
  const next: Write | undefined =
    add.length || remove.length
      ? {
          name: 'the tags',
          run: () => {
            send(own, add, remove);
            if (add.length) d.basis = now.version ?? '';
            return api.tags(d, add, remove);
          },
          done: () => answered(own, add, remove),
          undo: () => unsent(own, add, remove),
        }
      : undefined;
  return { next, gone };
}

const quoted = (l: string[]) => l.map((t) => `"${t}"`).join(', ');

// Send what is not saved yet. One read, one decision and at most one write a
// turn, so every write stands on what was just read. What went through is
// marked on the draft, so a retry sends the rest.
export async function save(d: Draft, api: Api, press = false): Promise<void> {
  const typed = { ...d.typed }; // typing goes on while this runs
  const changed = FIELDS.filter((k) => typed[k].trim() !== d.saved[k].trim());
  const dod = typed.dod.trim() !== d.saved.dod.trim();
  const tags = typed.tags.trim() !== d.saved.tags.trim();
  if (!changed.length && !dod && !tags) return;
  const stayed: string[] = [];
  let refused = 0;
  let other: Partial<Values> = {};
  const gone = { line: [] as string[], tag: [] as string[] };
  let name = changed.join(', ') || (dod ? 'the definition of done' : 'the tags');
  for (let turn = 0; ; turn++) {
    const now = await look(d, api, name);
    // Not written since the add went out: it never landed. Else it is taken to
    // have, and what is not there now was taken off.
    if (d.basis) {
      for (const own of [d.own.line, d.own.tag]) {
        if (now.version !== d.basis) own.has.push(...own.sent);
        own.sent = [];
      }
      d.basis = '';
    }
    const fields = fieldWrite(d, api, now, typed, changed, press);
    other = fields.other;
    let next = fields.next;
    if (dod) {
      d.saved.dod = UNKNOWN;
      const lines = lineWrite(d, api, now, typed, press);
      gone.line = lines.gone;
      if (lines.stays.length) {
        // Shown again, and unsaved until the next save has seen it.
        stayed.push(...lines.stays);
        typed.dod = [typed.dod, ...lines.stays].filter((l) => l.trim()).join('\n');
        d.typed.dod = [d.typed.dod, ...lines.stays].filter((l) => l.trim()).join('\n');
      }
      next ??= lines.next;
    }
    if (tags) {
      d.saved.tags = UNKNOWN;
      const found = tagWrite(d, api, now, typed, press);
      gone.tag = found.gone;
      next ??= found.next;
    }
    if (!next) break;
    name = next.name;
    try {
      if (turn > 200) throw new Error('the ticket does not take the text');
      next.done(await next.run());
    } catch (e) {
      const status = (e as { status?: number }).status ?? 0;
      // Refused by the server, so it did not happen. No answer says nothing.
      if (status >= 400 && status < 500) {
        next.undo?.();
        d.basis = '';
      }
      // 409: written since the read, by anybody and anything. 404: the ticket
      // may be gone, which only a read can say. Look again.
      if ((status !== 409 && status !== 404) || ++refused > 3) throw new Error(`Not saved: ${name} (${message(e)})`);
    }
  }
  const kept = Object.entries(other).map(([k, text]) => `${k} (changed elsewhere, now "${text}"; Save again replaces it)`);
  if (gone.line.length) kept.push(`the definition of done (${quoted(gone.line)} removed elsewhere; Save again puts it back)`);
  if (stayed.length) kept.push(`the definition of done (${quoted(stayed)} ticked or started since; it stays on the ticket and is shown again)`);
  if (gone.tag.length) kept.push(`the tags (${quoted(gone.tag)} removed elsewhere; Save again puts it back)`);
  if (dod && !gone.line.length && !stayed.length) d.saved.dod = typed.dod;
  if (tags && !gone.tag.length) d.saved.tags = typed.tags;
  if (kept.length) {
    // Only now is the person told, so only now may a Save act on it.
    Object.assign(d.shown, other);
    d.own.line.told = gone.line;
    d.own.tag.told = gone.tag;
    if (Object.keys(other).length || gone.line.length || gone.tag.length) d.shownAt = Date.now();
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
  if (!untouched(d) || api.typedElsewhere(d)) return false;
  // Text typed now would go to a ticket that may be gone by the answer.
  d.removing = true;
  try {
    await api.remove(d);
    return true;
  } catch (e) {
    const status = (e as { status?: number }).status ?? 0;
    // Refused: changed since or referenced, it stays.
    if (status >= 400 && status < 500) return false;
    // No whole answer says nothing: gone is what a read cannot find.
    return api.read(d).then(
      () => false,
      (x) => (x as { status?: number }).status === 404,
    );
  } finally {
    d.removing = false;
  }
}

// The new ticket as the create answers it: a board's template may preset fields.
export interface Made {
  id: string;
  handle: string;
  title: string;
  version: string;
  goal?: string;
  context?: string;
  assignee?: string;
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
      typed: noValues(), saved: noValues(), own: { line: noOwn(), tag: noOwn() }, retired: [], basis: '',
      known: { goal: t.goal ?? '', context: t.context ?? '', assignee: t.assignee ?? '' }, unsure: {}, shown: {}, shownAt: 0,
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

    // Drop a draft whose ticket is gone, without a request and without Undo.
    // Queued: a save that is out answers first, and may find the ticket again.
    discard() {
      const d = s.draft;
      if (!d) return Promise.resolve();
      return queued(async () => {
        if (s.draft !== d || !d.gone) return;
        s.draft = null;
        s.error = '';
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
