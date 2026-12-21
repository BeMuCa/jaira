import { test } from 'node:test';
import assert from 'node:assert/strict';
import { createDrafts, itemSlot, itemsOf, locate, shownInRow, type Server, type Write } from './drafts.ts';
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
      return read();
    },
  };
  const other = (p: Partial<FullTicket>) => { Object.assign(t, p); v++; };
  return { t, server, writes, fail, other };
}

function setup(init: Partial<FullTicket> = {}) {
  const f = fake(init);
  const saved: FullTicket[] = [];
  const d = createDrafts(f.server, () => {}, (_r, t) => saved.push(t));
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
  assert.equal(s.saved.length, 1);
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

test('a file behind its ref names jaira pull and writes nothing', async () => {
  const s = setup({ 'behind-ref': true });
  s.type('mine');
  await s.save();
  assert.match(s.goal()!.error, /jaira pull T1/);
  assert.equal(s.writes.length, 0);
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
  await s.save(s.d.keyOf(slot));
  assert.equal(s.writes[0].path, '/dod/3');
  assert.equal((s.writes[0].body as { proof: string }).proof, 'because');
});

test('a checklist write to an item that is gone is refused and the text kept', async () => {
  const s = setup();
  const slot = itemSlot('dod', 2, 'second', 'proof');
  s.d.type('r', 'T1', slot, 'because', '');
  s.other({ dod_items: [item(1, 'first')] });
  await s.save(s.d.keyOf(slot));
  assert.equal(s.writes.length, 0);
  const d = s.d.get('r', 'T1', s.d.keyOf(slot));
  assert.equal(d?.status, 'failed');
  assert.equal(d?.text, 'because');
});

test('an item reworded elsewhere is a conflict; a renamed item keeps its other drafts', async () => {
  const s = setup();
  const text = itemSlot('dod', 2, 'second', 'text');
  s.d.type('r', 'T1', text, 'second, mine', 'second');
  s.other({ dod_items: [item(1, 'first'), item(2, 'second, theirs')] });
  await s.save(s.d.keyOf(text));
  const [conflicted] = s.d.list('r', 'T1');
  assert.equal(conflicted.theirs, 'second, theirs');
  s.d.type('r', 'T1', itemSlot('dod', 1, 'first', 'proof'), 'p', '');
  const rename = itemSlot('dod', 1, 'first', 'text');
  s.d.type('r', 'T1', rename, 'first, renamed', 'first');
  await s.d.resolve('r', 'T1', conflicted.key, 'mine');
  assert.equal(s.t.dod_items![1].text, 'second, mine');
  await s.save(s.d.keyOf(rename));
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
  await s.save(s.d.keyOf(slot));
  assert.equal(s.writes.length, 0);
  assert.equal(s.d.get('r', 'T1', s.d.keyOf(slot))?.theirs, 'done');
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
