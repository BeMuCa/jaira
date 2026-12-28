import { test } from 'node:test';
import assert from 'node:assert/strict';
import { createDrafts, itemSlot, itemsOf, keyOf, locate, rowDraft, shownInRow, type Server, type Write } from './drafts.ts';
import type { FullTicket, Item } from '../../../entities/ticket/model/full.ts';

const item = (n: number, text: string, state = 'todo', proof = ''): Item => ({ n, text, state, proof, done: state === 'done' });
const http = (status: number, message: string) => Object.assign(new Error(message), { status });

// A server as far as the store sees it: one ticket, a version that moves with
// every write, and a queue of failures to answer the next writes with.
function fake(init: Partial<FullTicket> = {}) {
  let v = 1;
  const t = {
    id: 'T1', handle: 'T1', title: 'title', goal: 'goal', context: '', assignee: '', model_tier: '', question: '',
    mode: '', blocked_reason: '', body: '# title\n', 'behind-ref': false, plan_items: null, after_done_items: null,
    dod_items: [item(1, 'first'), item(2, 'second')], ...init,
  } as unknown as FullTicket;
  const writes: Write[] = [];
  const fail: (Error | (() => void))[] = [];
  // What happens while the write is pushed, after its answer was taken.
  const after: (() => void)[] = [];
  const read = (): FullTicket => structuredClone({ ...t, version: String(v) });
  const server: Server = {
    read: async () => read(),
    write: async (_r, _id, w) => {
      writes.push(w);
      const f = fail.shift();
      if (typeof f === 'function') f();
      else if (f) throw f;
      const body = w.body as Record<string, string>;
      if (body.version !== undefined && body.version !== String(v)) throw http(409, 'was written after the version; read it again');
      v++;
      // as the server does: a person under the jaira name, a mode in one form
      if (body.assignee) body.assignee = body.assignee.toLowerCase();
      if (w.path === '') for (const k of Object.keys(body)) if (k !== 'version') (t as unknown as Record<string, string>)[k === 'tier' ? 'model_tier' : k === 'waiting_on' ? 'blocked_reason' : k] = body[k];
      const m = /^\/dod\/(\d+)$/.exec(w.path);
      if (m) {
        const it = t.dod_items![Number(m[1]) - 1];
        const line = (v: string) => v.split(/\s+/).filter(Boolean).join(' ');
        if (body.text) it.text = line(body.text);
        if (body.proof) it.proof = line(body.proof);
        if (body.state) it.state = body.state;
      }
      const answer = read();
      after.shift()?.();
      return answer;
    },
  };
  const other = (p: Partial<FullTicket>) => { Object.assign(t, p); v++; };
  return { t, server, writes, fail, after, other };
}

function setup(init: Partial<FullTicket> = {}) {
  const f = fake(init);
  const saved: [FullTicket, boolean][] = [];
  const d = createDrafts(f.server, () => {}, (_r, t, w) => saved.push([t, w]));
  const goal = () => d.get('r', 'T1', 'field/goal');
  const type = (text: string, base = 'goal') => d.type('r', 'T1', { kind: 'field', name: 'goal' }, text, base);
  const save = (key = 'field/goal') => d.save('r', 'T1', key);
  return { ...f, d, goal, type, save, saved };
}

test('a saved field is written with the version just read and the draft is gone', async () => {
  const s = setup();
  s.type('new goal');
  await s.save();
  assert.deepEqual(s.writes, [{ method: 'PATCH', path: '', body: { goal: 'new goal', version: '1' } }]);
  assert.equal(s.goal(), undefined);
  assert.deepEqual(s.saved.map(([, written]) => written), [true]);
});

test('opening and leaving a field writes nothing, CRLF in the file included', async () => {
  const s = setup({ goal: 'a\r\nb' });
  s.type('a\nb', 'a\r\nb');
  await s.save();
  assert.equal(s.goal(), undefined);
  assert.equal(s.writes.length, 0);
});

test('typed text survives every refusal and failure, and another ticket', async () => {
  for (const err of [http(400, 'holds U+0007'), http(409, 'read-only'), new TypeError('Failed to fetch')]) {
    const s = setup();
    s.fail.push(err, err, err);
    s.type('mine');
    await s.save();
    assert.equal(s.goal()?.text, 'mine', err.message);
    assert.equal(s.goal()?.status, 'failed');
    assert.equal(s.goal()?.error, err.message);
    assert.equal(s.d.get('r', 'T2', 'field/goal'), undefined);
    assert.deepEqual(s.d.list('r', 'T1').map((x) => x.text), ['mine']);
    assert.ok(s.d.any());
    s.fail.length = 0;
    await s.save(); // the server is back
    assert.equal(s.goal(), undefined);
    assert.equal(s.t.goal, 'mine');
  }
});

test('a server that cannot be read keeps the text', async () => {
  const s = setup();
  s.server.read = async () => { throw new TypeError('Failed to fetch'); };
  s.type('mine');
  await s.save();
  assert.equal(s.goal()?.status, 'failed');
  assert.equal(s.goal()?.text, 'mine');
});

test('a ticket whose file is behind its ref saves like any other', async () => {
  const s = setup({ 'behind-ref': true });
  s.type('mine');
  await s.save();
  assert.equal(s.goal(), undefined);
  assert.equal(s.t.goal, 'mine');
});

test('behind its ref: refusal, no answer and a teammate write keep the text', async () => {
  for (const err of [http(409, 'push refused'), new TypeError('Failed to fetch')]) {
    const s = setup({ 'behind-ref': true });
    s.fail.push(err, err, err);
    s.type('mine');
    await s.save();
    assert.equal(s.goal()?.status, 'failed');
    assert.equal(s.goal()?.text, 'mine');
  }
  const same = setup({ 'behind-ref': true });
  same.type('mine');
  same.other({ goal: 'theirs' });
  await same.save();
  assert.deepEqual([same.goal()?.status, same.goal()?.text, same.goal()?.theirs], ['conflict', 'mine', 'theirs']);
  const another = setup({ 'behind-ref': true });
  another.type('mine');
  another.other({ context: 'theirs' });
  await another.save();
  assert.deepEqual([another.t.goal, another.t.context], ['mine', 'theirs']);
});

test('a change elsewhere does not fail the save, not even between read and write', async () => {
  const s = setup();
  s.type('mine');
  s.other({ context: 'from the CLI' });
  s.fail.push(() => s.other({ title: 'and again' }));
  await s.save();
  assert.equal(s.t.goal, 'mine');
  assert.equal(s.writes.length, 2);
  assert.equal(s.goal(), undefined);
});

test('a ticket that keeps moving gives up after three writes and keeps the text', async () => {
  const s = setup();
  const move = () => s.other({ context: Math.random().toString() });
  s.fail.push(move, move, move, move);
  s.type('mine');
  await s.save();
  assert.equal(s.writes.length, 3);
  assert.equal(s.goal()?.status, 'failed');
});

test('a change to the same field shows both and writes nothing until one is picked', async () => {
  for (const pick of ['mine', 'theirs'] as const) {
    const s = setup();
    s.type('mine');
    s.other({ goal: 'theirs' });
    await s.save();
    assert.equal(s.goal()?.status, 'conflict');
    assert.equal(s.goal()?.theirs, 'theirs');
    await s.save(); // a second blur decides nothing
    s.type('mine, longer');
    await s.save();
    assert.equal(s.writes.length, 0);
    await s.d.resolve('r', 'T1', 'field/goal', pick);
    assert.equal(s.t.goal, pick === 'mine' ? 'mine, longer' : 'theirs');
    assert.equal(s.goal(), undefined);
  }
});

test('the field already holding the typed text counts as saved', async () => {
  const s = setup();
  s.type('same');
  s.other({ goal: 'same' });
  await s.save();
  assert.equal(s.goal(), undefined);
  assert.equal(s.writes.length, 0);
  // Shown, but not told as a write: nothing was pushed.
  assert.deepEqual(s.saved.map(([t, written]) => [t.goal, written]), [['same', false]]);
});

test('two quick saves in a row land in order, the second on the first', async () => {
  const s = setup();
  s.type('one');
  const a = s.save();
  s.type('two');
  const b = s.save();
  await Promise.all([a, b]);
  assert.equal(s.t.goal, 'two');
  assert.equal(s.goal(), undefined);
});

test('going back to the old text while a save is under way is written too', async () => {
  const s = setup();
  s.type('one');
  const a = s.save();
  await Promise.resolve();
  s.type('goal');
  const b = s.save();
  await Promise.all([a, b]);
  assert.equal(s.t.goal, 'goal');
});

test('emptied, umlauts, emoji and a large body are written as typed', async () => {
  for (const text of ['', 'Grüße aus Köln 🚀', 'x'.repeat(1_000_000)]) {
    const s = setup();
    s.type(text);
    await s.save();
    assert.equal(s.t.goal, text);
  }
});

test('locate finds an item that moved, and refuses one it cannot tell', () => {
  const items = [item(1, 'new'), item(2, 'first'), item(3, 'twin'), item(4, 'twin')];
  assert.equal(locate(items, 1, 'first'), 2);
  assert.equal(locate(items, 4, 'twin'), null);
  assert.equal(locate(items, 4, 'twin', ['new', 'first', 'twin', 'twin']), 4);
  assert.equal(locate(items, 1, 'twin'), null);
  assert.equal(locate(items, 1, 'gone'), null);
  assert.equal(locate(null, 1, 'gone'), null);
});

test('a checklist write reaches the item that was on screen when its number moved', async () => {
  const s = setup();
  const slot = itemSlot('dod', 2, 'second', 'proof');
  s.d.type('r', 'T1', slot, 'because', '');
  s.other({ dod_items: [item(1, 'added'), item(2, 'first'), item(3, 'second')] });
  s.t.dod_items![2].proof = '';
  await s.save(keyOf(slot));
  assert.equal(s.writes[0].path, '/dod/3');
  assert.equal((s.writes[0].body as { proof: string }).proof, 'because');
});

test('a checklist write to an item that is gone is refused and the text kept', async () => {
  const s = setup();
  const slot = itemSlot('dod', 2, 'second', 'proof');
  s.d.type('r', 'T1', slot, 'because', '');
  s.other({ dod_items: [item(1, 'first')] });
  await s.save(keyOf(slot));
  assert.equal(s.writes.length, 0);
  const d = s.d.get('r', 'T1', keyOf(slot));
  assert.equal(d?.status, 'failed');
  assert.equal(d?.text, 'because');
});

test('an item reworded elsewhere is a conflict; a renamed item keeps its other drafts', async () => {
  const s = setup();
  const text = itemSlot('dod', 2, 'second', 'text');
  s.d.type('r', 'T1', text, 'second, mine', 'second');
  s.other({ dod_items: [item(1, 'first'), item(2, 'second, theirs')] });
  await s.save(keyOf(text));
  const [conflicted] = s.d.list('r', 'T1');
  assert.equal(conflicted.theirs, 'second, theirs');
  s.d.type('r', 'T1', itemSlot('dod', 1, 'first', 'proof'), 'p', '');
  const rename = itemSlot('dod', 1, 'first', 'text');
  s.d.type('r', 'T1', rename, 'first, renamed', 'first');
  await s.d.resolve('r', 'T1', conflicted.key, 'mine');
  assert.equal(s.t.dod_items![1].text, 'second, mine');
  await s.save(keyOf(rename));
  const moved = s.d.list('r', 'T1');
  assert.equal(moved.length, 1);
  assert.equal(moved[0].slot.kind === 'item' && moved[0].slot.item, 'first, renamed');
  await s.save(moved[0].key);
  assert.equal(s.t.dod_items![0].proof, 'p');
});

test('a state changed elsewhere is not overwritten', async () => {
  const s = setup();
  const slot = itemSlot('dod', 1, 'first', 'state');
  s.d.type('r', 'T1', slot, 'doing', 'todo');
  s.other({ dod_items: [item(1, 'first', 'done'), item(2, 'second')] });
  await s.save(keyOf(slot));
  assert.equal(s.writes.length, 0);
  assert.equal(s.d.get('r', 'T1', keyOf(slot))?.theirs, 'done');
});

test('an added text (note, item, reason) stays until the server took it', async () => {
  const s = setup();
  const note = () => s.d.get('r', 'T1', 'new/note');
  s.d.type('r', 'T1', { kind: 'new', name: 'note' }, '# heading', '');
  let sent: string[] = [];
  const send = (fails?: Error) => async (text: string) => { if (fails) throw fails; sent.push(text); return s.server.read('r', 'T1'); };
  await s.d.submit('r', 'T1', 'new/note', send(http(400, 'reads as a heading')));
  assert.equal(note()?.status, 'failed');
  assert.equal(note()?.text, '# heading');
  s.d.type('r', 'T1', { kind: 'new', name: 'note' }, 'plain', '');
  await Promise.all([s.d.submit('r', 'T1', 'new/note', send()), s.d.submit('r', 'T1', 'new/note', send())]);
  assert.deepEqual(sent, ['plain']); // two presses, one note
  assert.equal(note(), undefined);
});

test('discard drops the draft, emptying an added text too', () => {
  const s = setup();
  s.type('mine');
  s.d.discard('r', 'T1', 'field/goal');
  assert.equal(s.goal(), undefined);
  s.d.type('r', 'T1', { kind: 'new', name: 'note' }, 'a', '');
  s.d.type('r', 'T1', { kind: 'new', name: 'note' }, '', '');
  assert.equal(s.d.any(), false);
});

test('every item draft is in exactly one row or listed as unsaved', () => {
  const s = setup();
  s.d.type('r', 'T1', itemSlot('dod', 1, 'gone', 'proof'), 'for a removed item', '');
  s.d.type('r', 'T1', itemSlot('dod', 1, 'first', 'proof'), 'for the item there', '');
  s.d.type('r', 'T1', itemSlot('dod', 9, 'gone too', 'proof'), 'past the end', '');
  const all = s.d.list('r', 'T1');
  assert.deepEqual(all.map((d) => shownInRow(all, s.t.dod_items!, d)), [false, true, false]);
});

test('typing on while a save runs is no conflict with what the server made of the first one', async () => {
  const cases = [
    { slot: itemSlot('dod', 1, 'first', 'proof'), base: '', one: 'one  two', two: 'one  two three', got: (t: FullTicket) => t.dod_items![0].proof },
    { slot: itemSlot('dod', 1, 'first', 'text'), base: 'first', one: ' re  worded ', two: ' re  worded more', got: (t: FullTicket) => t.dod_items![0].text },
    { slot: { kind: 'field', name: 'assignee' } as const, base: '', one: 'Ada', two: 'Adam', got: (t: FullTicket) => t.assignee },
  ];
  for (const c of cases) {
    const s = setup();
    s.d.type('r', 'T1', c.slot, c.one, c.base);
    const { key } = s.d.list('r', 'T1')[0];
    s.fail.push(() => s.d.type('r', 'T1', c.slot, c.two, c.base, s.d.list('r', 'T1')[0].key));
    await s.save(key);
    const [d] = s.d.list('r', 'T1');
    await s.save(d.key);
    assert.deepEqual(s.d.list('r', 'T1').map((x) => [x.status, x.theirs]), [], c.one);
    assert.equal(c.got(s.t), c.two.split(/\s+/).filter(Boolean).join(' ').replace(/^Adam$/, 'adam'));
  }
});

test('a twin is written only while the list is the one that was typed over', async () => {
  const twins = [item(1, 'top'), item(2, 'twin'), item(3, 'twin')];
  for (const part of ['proof', 'state', 'text'] as const) {
    // the item above is removed: n now names the other twin
    const s = setup({ dod_items: structuredClone(twins) });
    const slot = itemSlot('dod', 2, 'twin', part, ['top', 'twin', 'twin']);
    s.d.type('r', 'T1', slot, part === 'state' ? 'done' : 'mine', part === 'state' ? 'todo' : part === 'text' ? 'twin' : '');
    s.other({ dod_items: [item(1, 'twin'), item(2, 'twin')] });
    await s.save(s.d.list('r', 'T1')[0].key);
    assert.equal(s.writes.length, 0, part);
    assert.equal(s.d.list('r', 'T1')[0].status, 'failed', part);
  }
  const s = setup({ dod_items: structuredClone(twins) });
  s.d.type('r', 'T1', itemSlot('dod', 2, 'twin', 'proof', ['top', 'twin', 'twin']), 'p', '');
  await s.save(s.d.list('r', 'T1')[0].key);
  assert.equal(s.t.dod_items![1].proof, 'p');
});

test('renaming another item keeps a twin draft writable', async () => {
  const s = setup({ dod_items: [item(1, 'top'), item(2, 'twin'), item(3, 'twin')] });
  const list = () => itemsOf(s.t, 'dod').map((i) => i.text);
  s.d.type('r', 'T1', itemSlot('dod', 3, 'twin', 'proof', list()), 'p', '');
  const proof = s.d.list('r', 'T1')[0].key;
  s.d.type('r', 'T1', itemSlot('dod', 1, 'top', 'text', list()), 'renamed', 'top');
  await s.save(s.d.list('r', 'T1')[1].key);
  await s.save(proof);
  assert.equal(s.t.dod_items![2].proof, 'p');
});

const rows = (texts: string[]) => texts.map((t, i) => item(i + 1, t));

// Types into the text box of the item now at row n, as the panel does.
function typeRow(s: ReturnType<typeof setup>, n: number, value: string, part: 'text' | 'proof' = 'text') {
  const items = itemsOf(s.t, 'dod');
  const slot = itemSlot('dod', n, items[n - 1].text, part, items.map((i) => i.text));
  const shown = rowDraft(s.d.list('r', 'T1'), items, 'dod', part, n);
  s.d.type('r', 'T1', slot, value, part === 'text' ? items[n - 1].text : items[n - 1].proof, shown?.key);
  return shown?.key ?? keyOf(slot);
}
const texts = (s: ReturnType<typeof setup>) => s.d.list('r', 'T1').map((x) => x.text).sort();

test('a draft found by place does not take the row another draft holds', async () => {
  const s = setup({ dod_items: rows(['b', 'c']) });
  typeRow(s, 1, 'typed for b');
  s.other({ dod_items: rows(['a', 'b', 'c']) });
  const a = typeRow(s, 1, 'typed for a');
  s.other({ dod_items: rows(['b', 'c']) });
  await s.save(a);
  assert.deepEqual(texts(s), ['typed for a', 'typed for b']);
});

test('a rename leaves both drafts, the written one with the row', async () => {
  for (const order of ['a first', 'b first']) {
    const s = setup({ dod_items: rows(['a', 'b']) });
    const first = order === 'a first';
    const x = typeRow(s, first ? 1 : 2, first ? 'for a' : 'b1');
    const y = typeRow(s, first ? 2 : 1, first ? 'b1' : 'for a');
    const [a, b] = first ? [x, y] : [y, x];
    s.other({ dod_items: rows(['b']) });
    await s.save(a);
    assert.equal(s.d.list('r', 'T1').find((d) => d.text === 'for a')?.status, 'conflict', order);
    s.fail.push(() => s.d.type('r', 'T1', s.d.get('r', 'T1', b)!.slot, 'b1 and more', 'b', b));
    await s.save(b);
    assert.deepEqual(texts(s), ['b1 and more', 'for a'], order);
    const items = itemsOf(s.t, 'dod');
    assert.equal(rowDraft(s.d.list('r', 'T1'), items, 'dod', 'text', 1)?.text, 'b1 and more', order);
  }
});

test('the draft that wrote an item follows it even when it could not move before', async () => {
  const s = setup({ dod_items: rows(['b']) });
  typeRow(s, 1, 'typed for b');
  s.other({ dod_items: rows(['a', 'b']) });
  const a = typeRow(s, 1, 'a2');
  s.other({ dod_items: rows(['b']) });
  await s.save(a); // conflict, not moved: b's draft holds the row
  s.fail.push(() => s.d.type('r', 'T1', s.d.get('r', 'T1', a)!.slot, 'a3', 'b', a));
  await s.d.resolve('r', 'T1', a, 'mine');
  const [d] = s.d.list('r', 'T1').filter((x) => x.text === 'a3');
  assert.equal(d.base, 'a2');
  assert.equal((d.slot as { item: string }).item, 'a2');
  assert.deepEqual(texts(s), ['a3', 'typed for b']);
});

test('an add discarded before its turn is not sent', async () => {
  const s = setup();
  let sent = 0;
  s.type('mine');
  const first = s.save();
  s.d.type('r', 'T1', { kind: 'new', name: 'note' }, 'a note', '');
  const add = s.d.submit('r', 'T1', 'new/note', async () => { sent++; return s.server.read('r', 'T1'); });
  s.d.discard('r', 'T1', 'new/note');
  await first;
  assert.equal(await add, false);
  assert.equal(sent, 0);
});

test('an add box emptied while it is sent leaves no draft', async () => {
  const s = setup();
  s.d.type('r', 'T1', { kind: 'new', name: 'note' }, 'a note', '');
  await s.d.submit('r', 'T1', 'new/note', async () => { s.d.type('r', 'T1', { kind: 'new', name: 'note' }, '', ''); return s.server.read('r', 'T1'); });
  assert.equal(s.d.any(), false);
});

test('a change that lands while a save is pushed is asked about, not written over', async () => {
  const cases = [
    { name: 'field', slot: { kind: 'field', name: 'goal' } as const, base: 'goal',
      agent: (s: ReturnType<typeof setup>) => s.other({ goal: 'AGENT' }), held: (t: FullTicket) => t.goal },
    { name: 'proof', slot: itemSlot('dod', 1, 'first', 'proof'), base: '',
      agent: (s: ReturnType<typeof setup>) => s.other({ dod_items: [item(1, 'first', 'todo', 'AGENT'), item(2, 'second')] }),
      held: (t: FullTicket) => t.dod_items![0].proof },
    { name: 'state', slot: itemSlot('dod', 1, 'first', 'state'), base: 'todo',
      agent: (s: ReturnType<typeof setup>) => s.other({ dod_items: [item(1, 'first', 'superseded'), item(2, 'second')] }),
      held: (t: FullTicket) => t.dod_items![0].state },
  ];
  for (const c of cases) {
    const s = setup();
    const [one, two] = c.name === 'state' ? ['doing', 'done'] : ['mine', 'mine and more'];
    s.d.type('r', 'T1', c.slot, one, c.base);
    const { key } = s.d.list('r', 'T1')[0];
    s.after.push(() => {
      c.agent(s);
      s.d.type('r', 'T1', c.slot, two, c.base, key);
    });
    await s.save(key);
    const theirs = c.held(s.t);
    await s.save(key);
    assert.deepEqual(s.d.list('r', 'T1').map((x) => [x.status, x.theirs]), [['conflict', theirs]], c.name);
    assert.equal(c.held(s.t), theirs, c.name);
    assert.ok(s.writes.every((w) => (w.body as { version?: string }).version), c.name);
  }
});

test('typed text is on the server, in a draft, or was discarded: many sequences', async () => {
  for (let seed = 1; seed <= 2000; seed++) {
    let x = seed;
    const rnd = (n: number) => { x = (x * 48271) % 2147483647; return x % n; };
    const s = setup({ dod_items: rows(['a', 'b', 'c']) });
    const written = new Set<string>();
    const owed = new Set<string>();
    // What another writer put there, and what of it the person has been shown:
    // in a box they typed over, or in a conflict.
    const theirs = new Set<string>();
    const seen = new Set<string>();
    // Collected inside write(), where the store would take a throw for a failed save.
    const wrong: string[] = [];
    const trace: string[] = [];
    const running: Promise<unknown>[] = [];
    let next = 0;
    const write = s.server.write;
    s.server.write = async (r, id, w) => {
      const body = w.body as { text?: string; proof?: string; version?: string };
      if (!body.version) wrong.push('a write without a version');
      const n = Number(/\d+$/.exec(w.path)?.[0]);
      const was = structuredClone(itemsOf(s.t, 'dod')[n - 1]);
      // Refused or stale writes throw here and overwrite nothing.
      const before = JSON.stringify(s.t.dod_items);
      const answer = await write(r, id, w).finally(() => {
        if (JSON.stringify(s.t.dod_items) === before) return;
        for (const part of ['text', 'proof'] as const)
          if (body[part] && theirs.has(was[part]))
            if (!seen.has(was[part])) wrong.push(`wrote over ${was[part]} unasked`);
      });
      for (const v of [body.text, body.proof]) if (v) written.add(v);
      return answer;
    };
    const names = () => itemsOf(s.t, 'dod').map((i) => i.text);
    // Whole items move, proofs with them.
    const relist = (f: (l: Item[]) => void) => {
      const l = structuredClone(itemsOf(s.t, 'dod'));
      f(l);
      s.other({ dod_items: l.map((i, k) => ({ ...i, n: k + 1 })) });
      trace.push(`list ${names().join()}`);
    };
    const reword = (i = rnd(names().length || 1), part: 'text' | 'proof' = rnd(2) ? 'text' : 'proof') => {
      if (i >= names().length) return;
      const v = `o${next++}`;
      theirs.add(v);
      relist((l) => (l[i] = { ...l[i], [part]: v }));
      trace.push(`their ${part} ${i + 1} ${v}`);
    };
    const elsewhere = () => {
      if (!rnd(3)) return reword();
      const len = names().length;
      const op = len < 2 ? 0 : rnd(3);
      const i = rnd(len || 1);
      // Now and then a twin, or a name the list has had before.
      if (op === 0) relist((l) => l.splice(rnd(len + 1), 0, item(0, rnd(3) ? `n${next++}` : ['a', 'b', 'c'][rnd(3)])));
      else if (op === 1) relist((l) => l.splice(i, 1));
      else relist((l) => l.push(...l.splice(i, 1)));
    };
    const type = () => {
      const len = names().length;
      if (!len) return;
      const n = 1 + rnd(len);
      const part = rnd(3) ? 'text' : 'proof';
      const items = itemsOf(s.t, 'dod');
      const shown = rowDraft(s.d.list('r', 'T1'), items, 'dod', part, n);
      // What the box showed, the person has typed over.
      if (shown) owed.delete(shown.text);
      else seen.add(items[n - 1][part]);
      const v = `t${next++}`;
      owed.add(v);
      typeRow(s, n, v, part);
      trace.push(`type ${part} ${n} ${v}`);
    };
    const pick = () => { const l = s.d.list('r', 'T1'); return l.length ? l[rnd(l.length)] : undefined; };
    const check = () => {
      assert.deepEqual(wrong, [], `seed ${seed}:\n${trace.join('\n')}`);
      for (const d of s.d.list('r', 'T1')) if (d.status === 'conflict') seen.add(d.theirs);
      const held = new Set(s.d.list('r', 'T1').map((d) => d.text));
      for (const v of owed) assert.ok(held.has(v) || written.has(v), `seed ${seed} lost ${v}:\n${trace.join('\n')}`);
      for (const d of s.d.list('r', 'T1')) assert.equal(d.key, keyOf(d.slot), `seed ${seed} key`);
    };
    for (let step = 0; step < 30; step++) {
      const op = rnd(10);
      if (op < 3) type();
      else if (op < 5) elsewhere();
      else {
        const d = pick();
        if (!d) continue;
        if (op === 9) {
          owed.delete(d.text);
          if (d.status === 'conflict' && rnd(2)) await s.d.resolve('r', 'T1', d.key, 'theirs');
          else s.d.discard('r', 'T1', d.key);
          trace.push(`discard ${d.text}`);
        } else {
          if (op === 8) s.fail.push(http(400, 'no'));
          // While it is pushed: the other writer changes that very place, and
          // the person types on in the same box.
          else if (op === 6) s.after.push(() => {
            const cur = s.d.get('r', 'T1', d.key);
            if (cur?.slot.kind !== 'item' || cur.slot.part === 'state') return;
            reword(cur.slot.n - 1, cur.slot.part);
            owed.delete(cur.text);
            const v = `t${next++}`;
            owed.add(v);
            s.d.type('r', 'T1', cur.slot, v, cur.base, cur.key);
            trace.push(`type on ${v}`);
          });
          else if (op === 7) s.fail.push(() => (rnd(2) ? type() : elsewhere()));
          trace.push(`${d.status === 'conflict' ? 'mine' : 'save'} ${d.text}`);
          const run = d.status === 'conflict' ? s.d.resolve('r', 'T1', d.key, 'mine') : s.save(d.key);
          if (rnd(4)) await run;
          else running.push(run);
        }
      }
      check();
    }
    await Promise.all(running);
    check();
  }
});

test('a write that closes the ticket goes ahead after the save before it, not after a refused one', async () => {
  const s = setup();
  const close = (except?: string) => s.d.run('r', 'T1', async () => s.d.requireSaved('r', 'T1', except));
  s.type('new goal');
  const saving = s.save();
  await close(); // the save is still in line ahead
  await saving;
  s.type('refused', 'new goal');
  s.fail.push(http(400, 'no'));
  void s.save();
  await assert.rejects(close(), /you have unsaved text/);
  s.d.discard('r', 'T1', 'field/goal');
  s.type('mine', 'new goal');
  s.other({ goal: 'theirs' });
  await s.save();
  assert.equal(s.goal()?.status, 'conflict');
  await assert.rejects(close(), /you have unsaved text/);
  await s.d.resolve('r', 'T1', 'field/goal', 'theirs');
  s.d.type('r', 'T1', { kind: 'new', name: 'reject' }, 'duplicate', '');
  await close('new/reject');
  await assert.rejects(close(), /you have unsaved text/);
});

test('a refused save, a conflict and a refused submit are reported, each with its reason', async () => {
  const f = fake();
  const lost: string[] = [];
  const d = createDrafts(f.server, () => {}, () => {}, (_r, id, key, why) => lost.push(`${id} ${key}: ${why}`));
  const goal = { kind: 'field', name: 'goal' } as const;
  d.type('r', 'T1', goal, 'mine', 'goal');
  f.fail.push(http(500, 'disk full'));
  await d.save('r', 'T1', keyOf(goal));
  d.type('r', 'T1', goal, 'mine again', 'goal');
  f.other({ goal: 'theirs' });
  await d.save('r', 'T1', keyOf(goal));
  d.type('r', 'T1', { kind: 'new', name: 'reject' }, 'why', '');
  await d.submit('r', 'T1', 'new/reject', async () => { throw http(409, 'moved'); });
  assert.deepEqual(lost, ['T1 field/goal: disk full', 'T1 field/goal: it was changed meanwhile', 'T1 new/reject: moved']);
});

test('every way an added text leaves the store is told, so its picked lane goes with it', async () => {
  const f = fake();
  const gone: string[] = [];
  const d = createDrafts(f.server, () => {}, () => {}, () => {}, (repo, id, name) => gone.push(`${repo} ${id} ${name}`));
  const slot = { kind: 'new', name: 'answer' } as const;
  const type = (v: string) => d.type('r', 'T1', slot, v, '');
  const ways: Record<string, () => unknown> = {
    'emptied by hand': () => type(''),
    'emptied after a refused send': async () => {
      await d.submit('r', 'T1', 'new/answer', () => Promise.reject(http(500, 'no')));
      type('');
    },
    discarded: () => d.discard('r', 'T1', 'new/answer'),
    sent: () => d.submit('r', 'T1', 'new/answer', async () => ({}) as FullTicket),
  };
  for (const [name, leave] of Object.entries(ways)) {
    gone.length = 0;
    type('a');
    type('ab');
    assert.deepEqual(gone, [], `${name}: told while text remains`);
    await leave();
    assert.deepEqual(gone, ['r T1 answer'], name);
    assert.equal(d.get('r', 'T1', 'new/answer'), undefined, name);
  }
});
