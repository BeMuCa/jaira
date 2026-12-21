// Every text typed into the panel, from the first keystroke until the server
// has taken it or the person discards it. It lives outside the components, so
// switching the ticket, closing the panel or a failed write loses nothing.
//
// Two kinds. A saved slot (a field, or a checklist item's text, proof or
// state) remembers the text it was typed over (base): it is written only while
// the ticket still holds base, else both texts are shown and the person picks.
// A new slot (note, new item, reject reason, follow-up) only adds, and is
// written when the person says so.
import { behindRef } from '../../../entities/ticket/model/behind.ts';
import type { FullTicket, Item } from '../../../entities/ticket/model/full.ts';

export type Section = 'plan' | 'dod' | 'after-done';
export type FieldName = 'title' | 'goal' | 'context' | 'assignee' | 'tier' | 'question' | 'mode' | 'waiting_on' | 'body';

export type Slot =
  | { kind: 'field'; name: FieldName }
  // list: the section's item texts as they were typed over, to tell twins apart.
  | { kind: 'item'; section: Section; n: number; item: string; part: 'text' | 'proof' | 'state'; list: string[] }
  | { kind: 'new'; name: string };

export interface Write {
  method: 'PATCH' | 'POST';
  // Below the ticket's address: '' is the ticket itself.
  path: string;
  body: unknown;
}

export interface Server {
  read(repo: string, id: string): Promise<FullTicket>;
  write(repo: string, id: string, w: Write): Promise<FullTicket>;
}

export interface Draft {
  repo: string;
  id: string;
  key: string;
  slot: Slot;
  text: string;
  base: string;
  status: 'editing' | 'saving' | 'failed' | 'conflict';
  error: string;
  // In a conflict: what the ticket holds now.
  theirs: string;
}

// A browser's text box knows LF only; a CRLF file must not read as a change.
export const norm = (s: string) => s.replace(/\r\n?/g, '\n');

export const keyOf = (s: Slot) =>
  s.kind === 'field' ? `field/${s.name}` : s.kind === 'new' ? `new/${s.name}` : `item/${s.section}/${s.part}/${s.n}/${s.item}`;

export const itemSlot = (section: Section, n: number, item: string, part: 'text' | 'proof' | 'state', list: string[] = []): Slot =>
  ({ kind: 'item', section, n, item, part, list });

export const itemsOf = (t: FullTicket, s: Section): Item[] =>
  (s === 'plan' ? t.plan_items : s === 'dod' ? t.dod_items : t.after_done_items) ?? [];

const same = (a: string[], b: string[]) => a.length === b.length && a.every((v, i) => v === b[i]);
// How the server keeps an item's text: one line, single spaces.
const oneLine = (s: string) => s.split(/\s+/).filter(Boolean).join(' ');

// Where the item that was number n and read `item` is now: the only one
// reading so. Where two read the same, now or when it was typed over (list),
// only the number tells them apart, and that only while the list is unchanged.
// null when it is gone or cannot be told from a twin.
export function locate(items: Item[] | null, n: number, item: string, list: string[] = []): number | null {
  const texts = (items ?? []).map((i) => i.text);
  const hits = texts.flatMap((t, i) => (t === item ? [i + 1] : []));
  if (hits.length < 2 && list.filter((t) => t === item).length < 2) return hits[0] ?? null;
  return same(texts, list) && texts[n - 1] === item ? n : null;
}

// The draft shown in the box of row n: the one whose item sits there, else one
// typed at that place whose item was reworded elsewhere. A draft no row shows
// must be listed as unsaved, so both read it from here.
export function rowDraft(drafts: Draft[], items: Item[], section: Section, part: 'text' | 'proof' | 'state', n: number) {
  const mine = drafts.flatMap((d) =>
    d.slot.kind === 'item' && d.slot.section === section && d.slot.part === part
      ? [{ d, at: locate(items, d.slot.n, d.slot.item, d.slot.list), n: d.slot.n }]
      : [],
  );
  return (mine.find((m) => m.at === n) ?? mine.find((m) => m.at === null && m.n === n))?.d;
}

export const shownInRow = (drafts: Draft[], items: Item[], d: Draft) =>
  d.slot.kind === 'item' &&
  rowDraft(drafts, items, d.slot.section, d.slot.part, locate(items, d.slot.n, d.slot.item, d.slot.list) ?? d.slot.n)?.key === d.key &&
  (locate(items, d.slot.n, d.slot.item, d.slot.list) ?? d.slot.n) <= items.length;

export function fieldOf(t: FullTicket, name: FieldName): string {
  const key = name === 'tier' ? 'model_tier' : name === 'waiting_on' ? 'blocked_reason' : name;
  return norm(t[key] ?? '');
}

const message = (e: unknown) => (e instanceof Error ? e.message : String(e));
const statusOf = (e: unknown) => (e as { status?: number })?.status;
const TRIES = 3;

export function createDrafts(server: Server, changed: () => void, saved: (repo: string, t: FullTicket) => void) {
  const all = new Map<string, Draft>();
  const pending = new Map<Draft, number>();
  const queues = new Map<string, Promise<unknown>>();
  const at = (repo: string, id: string, key: string) => `${repo}\n${id}\n${key}`;
  const find = (repo: string, id: string, key: string) => all.get(at(repo, id, key));
  const live = (d: Draft) => find(d.repo, d.id, d.key) === d;
  // id may be the handle the address carries: the ids end in it.
  const list = (repo: string, id: string) => [...all.values()].filter((d) => d.repo === repo && d.id.endsWith(id));

  function drop(d: Draft) {
    if (live(d)) all.delete(at(d.repo, d.id, d.key));
  }

  // One write at a time per ticket, so each reads what the one before wrote.
  function queue<T>(repo: string, id: string, job: () => Promise<T>): Promise<T> {
    const k = at(repo, id, '');
    const next = (queues.get(k) ?? Promise.resolve()).then(job);
    queues.set(k, next.catch(() => {}));
    return next;
  }

  // Point an item's draft at another text, number or list. Where another draft
  // already holds that place, d stays as it is, or that one's text would go.
  function retarget(d: Draft, to: Partial<Extract<Slot, { kind: 'item' }>>) {
    const slot = { ...(d.slot as Extract<Slot, { kind: 'item' }>), ...to };
    const holder = find(d.repo, d.id, keyOf(slot));
    if (holder && holder !== d) return;
    drop(d);
    d.slot = slot;
    d.key = keyOf(slot);
    all.set(at(d.repo, d.id, d.key), d);
  }

  // This page reworded item n of the items it just read: the item's drafts
  // follow it, and every draft typed over that list now knows the new one.
  function rename(w: Draft, section: Section, items: Item[], n: number, to: string) {
    const before = items.map((i) => i.text);
    const after = before.map((t, i) => (i === n - 1 ? to : t));
    // The draft that wrote it first: the row is its, whatever else claims it.
    for (const d of list(w.repo, w.id).sort((a, b) => Number(b === w) - Number(a === w))) {
      const s = d.slot;
      if (s.kind !== 'item' || s.section !== section) continue;
      const own = d === w || locate(items, s.n, s.item, s.list) === n;
      const knows = same(s.list, before);
      if (own || knows) retarget(d, { ...(own ? { item: to, n } : {}), ...(knows || own ? { list: after } : {}) });
    }
  }

  // The slot's value as the server now holds it, read from a write's answer:
  // it collapses, folds and renames, so what was sent is not what it keeps.
  function stored(t: FullTicket, slot: Slot, n: number, sent: string): string | undefined {
    if (slot.kind === 'field') return fieldOf(t, slot.name);
    if (slot.kind !== 'item') return undefined;
    const items = itemsOf(t, slot.section);
    const reads = (i?: Item) => !!i && i.text === oneLine(sent);
    const found =
      slot.part === 'text'
        ? reads(items[n - 1]) ? items[n - 1] : items.find(reads)
        : items[(locate(items, n, slot.item, slot.list) ?? 0) - 1];
    return found && norm(found[slot.part] ?? '');
  }

  async function write(d: Draft) {
    for (let tries = 1; ; tries++) {
      const cur = await server.read(d.repo, d.id);
      if (!live(d)) return;
      if (cur['behind-ref']) throw new Error(behindRef(cur.handle));
      const slot = d.slot;
      const sent = d.text;
      let now: string;
      let w: (version: string) => Write;
      let items: Item[] = [];
      let n = 0;
      if (slot.kind === 'field') {
        now = fieldOf(cur, slot.name);
        w = (version) => ({ method: 'PATCH', path: '', body: { [slot.name]: sent, version } });
      } else if (slot.kind === 'item') {
        items = itemsOf(cur, slot.section);
        let found = locate(items, slot.n, slot.item, slot.list);
        // A reworded item is found by its place, and the two texts are shown.
        // Not while another item still reads so: that would be a twin's guess.
        const reworded = !items.some((i) => i.text === slot.item);
        if (found === null && slot.part === 'text' && reworded && items[slot.n - 1]) found = slot.n;
        if (found === null) throw new Error('This item is no longer on the ticket, or cannot be told from another. Your text is kept here.');
        n = found;
        const it = items[n - 1];
        now = norm(it[slot.part] ?? '');
        // Only this draft follows it: the item may be another one, moved here.
        if (it.text !== slot.item) retarget(d, { item: it.text, n, list: items.map((i) => i.text) });
        w = (version) => ({ method: 'PATCH', path: `/dod/${n}`, body: { section: slot.section, [slot.part]: sent, version } });
      } else return;
      if (now === norm(sent)) return settle(d, sent, now, cur);
      if (now !== d.base) {
        d.status = 'conflict';
        d.theirs = now;
        return;
      }
      let answer: FullTicket;
      try {
        answer = await server.write(d.repo, d.id, w(cur.version));
      } catch (e) {
        // Written between the read and the write: look again.
        if (statusOf(e) === 409 && tries < TRIES) continue;
        throw e;
      }
      const after = stored(answer, d.slot, n, sent);
      if (slot.kind === 'item' && slot.part === 'text' && after !== undefined) rename(d, slot.section, items, n, after);
      return settle(d, sent, after ?? norm(sent), answer);
    }
  }

  // The server took sent and holds base. Text typed since stays, now over that.
  function settle(d: Draft, sent: string, base: string, t: FullTicket) {
    if (d.text === sent && (pending.get(d) ?? 0) <= 1) drop(d);
    else {
      d.base = base;
      d.status = 'editing';
    }
    saved(d.repo, t);
  }

  function save(repo: string, id: string, key: string): Promise<void> {
    const d = find(repo, id, key);
    if (!d || d.status === 'conflict') return Promise.resolve();
    pending.set(d, (pending.get(d) ?? 0) + 1);
    return queue(repo, id, async () => {
      try {
        if (!live(d) || d.status === 'conflict') return;
        if (norm(d.text) === d.base) {
          if (pending.get(d) === 1) drop(d);
          return;
        }
        d.status = 'saving';
        d.error = '';
        changed();
        await write(d);
      } catch (e) {
        d.status = 'failed';
        d.error = message(e);
      } finally {
        pending.set(d, pending.get(d)! - 1);
        changed();
      }
    });
  }

  return {
    keyOf,
    get: (repo: string, id: string, key: string): Draft | undefined => find(repo, id, key),
    list,
    any: () => all.size > 0,
    // A keystroke. base is what the box held before it, kept from the first one.
    type(repo: string, id: string, slot: Slot, text: string, base: string, key = keyOf(slot)) {
      let d = find(repo, id, key);
      if (!d) {
        if (norm(text) === norm(base)) return;
        d = { repo, id, key, slot, text, base: norm(base), status: 'editing', error: '', theirs: '' };
        all.set(at(repo, id, key), d);
      } else {
        d.text = text;
        if (d.status === 'failed') d.status = 'editing';
        if (norm(text) === d.base && !(pending.get(d) ?? 0) && d.status === 'editing') drop(d);
      }
      changed();
    },
    discard(repo: string, id: string, key: string) {
      const d = find(repo, id, key);
      if (d) drop(d);
      changed();
    },
    // Write a saved slot: on blur, Ctrl+Enter or a select's change.
    save,
    resolve(repo: string, id: string, key: string, pick: 'mine' | 'theirs'): Promise<void> {
      const d = find(repo, id, key);
      if (!d || d.status !== 'conflict') return Promise.resolve();
      if (pick === 'theirs') {
        drop(d);
        changed();
        return Promise.resolve();
      }
      d.base = d.theirs;
      d.status = 'editing';
      return save(repo, id, d.key);
    },
    // Send an added text. It stays until the server took it; a second press
    // while it is under way sends nothing.
    submit(repo: string, id: string, key: string, send: (text: string) => Promise<FullTicket | void>): Promise<boolean> {
      const d = find(repo, id, key);
      if (!d || d.status === 'saving') return Promise.resolve(false);
      d.status = 'saving';
      d.error = '';
      changed();
      return queue(repo, id, async () => {
        if (!live(d)) return false;
        const sent = d.text;
        try {
          const t = await send(sent);
          // Sent, or emptied meanwhile: nothing left to keep.
          if (d.text === sent || norm(d.text) === d.base) drop(d);
          else d.status = 'editing';
          if (t) saved(repo, t);
          return true;
        } catch (e) {
          d.status = 'failed';
          d.error = message(e);
          return false;
        } finally {
          changed();
        }
      });
    },
    // Any other write of the ticket (a tag, a claim, a move), in the same line.
    run: queue,
  };
}

export type Drafts = ReturnType<typeof createDrafts>;
