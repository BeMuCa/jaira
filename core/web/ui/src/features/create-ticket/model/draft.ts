// A ticket the page just created, and what was typed into its form. The rule
// of the whole file: keeping an empty ticket is better than losing one that
// holds anything, or text a person typed. Pure; the calls come in through Api.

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
}

export interface Api {
  // The DoD items the ticket holds now.
  dod(d: Draft): Promise<string[]>;
  patch(d: Draft, fields: Partial<Values>): Promise<unknown>;
  setDod(d: Draft, n: number, text: string): Promise<unknown>;
  addDod(d: Draft, items: string[]): Promise<unknown>;
  addTags(d: Draft, tags: string[]): Promise<unknown>;
  remove(d: Draft): Promise<unknown>;
}

export const oneLine = (s: string) => s.replace(/\s*[\r\n]+\s*/g, ' ');

const lines = (s: string) => s.split('\n').map((l) => l.trim()).filter(Boolean);
const names = (s: string) => s.split(/[\s,]+/).filter(Boolean);

// The line a ticket created without a DoD holds (core/ticket/body.go).
const PLACEHOLDER = /^<A checkable statement.*>$/;

const FIELDS = ['goal', 'context', 'assignee'] as const;

export const dirty = (d: Draft) =>
  (Object.keys(d.typed) as (keyof Values)[]).some((k) => d.typed[k].trim() !== d.saved[k].trim());

// Nothing but the title was ever set.
export const untouched = (d: Draft) => !dirty(d) && Object.values(d.saved).every((v) => v.trim() === '');

const message = (e: unknown) => (e instanceof Error ? e.message : String(e));

async function part(name: string, run: () => Promise<unknown>) {
  try {
    await run();
  } catch (e) {
    throw new Error(`Not saved: ${name} (${message(e)})`);
  }
}

// Send what is not saved yet, in three requests. What went through is marked on
// the draft, so a retry sends the rest; the DoD items are compared with what
// the ticket holds, so none lands twice even when an answer was lost.
export async function save(d: Draft, api: Api): Promise<void> {
  const typed = { ...d.typed }; // typing goes on while this runs
  const changed = FIELDS.filter((k) => typed[k].trim() !== d.saved[k].trim());
  if (changed.length) {
    await part(changed.join(', '), () => api.patch(d, Object.fromEntries(changed.map((k) => [k, typed[k].trim()]))));
    for (const k of changed) d.saved[k] = typed[k];
  }
  if (typed.dod.trim() !== d.saved.dod.trim()) {
    await part('the definition of done', async () => {
      const held = (await api.dod(d)).map((t) => t.trim());
      const items = lines(typed.dod).filter((l) => !held.includes(l));
      // The first typed line takes the placeholder's place.
      if (items.length && held.length === 1 && PLACEHOLDER.test(held[0])) await api.setDod(d, 1, items.shift()!);
      if (items.length) await api.addDod(d, items);
    });
    d.saved.dod = typed.dod;
  }
  if (typed.tags.trim() !== d.saved.tags.trim()) {
    const tags = names(typed.tags);
    if (tags.length) await part('the tags', () => api.addTags(d, tags));
    d.saved.tags = typed.tags;
  }
}

export type Left = 'saved' | 'removed' | 'kept';

// The form is left, by whatever way. Unsaved text is saved; a ticket that never
// got more than its title is removed, unless anybody changed it since.
export async function leave(d: Draft, api: Api): Promise<Left> {
  if (dirty(d)) {
    await save(d, api);
    return 'saved';
  }
  if (!untouched(d)) return 'saved';
  try {
    await api.remove(d);
    return 'removed';
  } catch {
    return 'kept'; // changed since, referenced, or the server is away: it stays
  }
}
