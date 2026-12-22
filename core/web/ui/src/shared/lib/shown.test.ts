import { test } from 'node:test';
import assert from 'node:assert/strict';
import { createShown, type Shown } from './shown.ts';

type Ask = { repo: string; res: (v: string) => void; rej: (e: Error) => void };
const ask = (list: Ask[], repo: string) => new Promise<string>((res, rej) => list.push({ repo, res, rej }));
const tick = () => new Promise((r) => setTimeout(r, 0));
function setup() {
  const reads: Ask[] = [];
  const writes: Ask[] = [];
  let s: Shown<string> = { data: null, error: '' };
  const shown = createShown<string>((r) => ask(reads, r), (x) => (s = x));
  const write = () => {
    const out: { v?: string | null; e?: string } = {};
    void shown.write(() => ask(writes, '')).then((v) => (out.v = v), (e: Error) => (out.e = e.message));
    return out;
  };
  const open = async (repo: string, data: string) => {
    void shown.load(repo);
    reads.at(-1)!.res(data);
    await tick();
  };
  return { shown, reads, writes, write, open, state: () => s };
}

test('another repo clears the data at once, and a late read of the old one is dropped', async () => {
  const { shown, reads, open, state } = setup();
  await open('A', 'a');
  void shown.load('A');
  void shown.load('B');
  assert.deepEqual(state(), { data: null, error: '' });
  reads[2].res('b');
  reads[1].res('a2');
  await tick();
  assert.equal(state().data, 'b');
});

for (const [name, finish] of [
  ['answer', async (t: ReturnType<typeof setup>) => t.writes[0].res('a-new')],
  ['refusal', async (t: ReturnType<typeof setup>) => t.writes[0].rej(new Error('no'))],
] as const) {
  test(`a write ${name} after a repo switch is dropped, returns null and reads the shown repo again`, async () => {
    const t = setup();
    await t.open('A', 'a');
    const out = t.write();
    await t.open('B', 'b-before');
    await finish(t);
    await tick();
    assert.deepEqual([out, t.state().data, t.reads.length, t.reads[2]?.repo], [{ v: null }, 'b-before', 3, 'B']);
    t.reads[2].res('b-after');
    await tick();
    assert.equal(t.state().data, 'b-after');
  });
}

test('a refusal is thrown at once; the read after it is not waited for', async () => {
  const t = setup();
  await t.open('A', 'a');
  const out = t.write();
  t.writes[0].rej(new Error('no'));
  await tick();
  assert.deepEqual([out, t.reads.length], [{ e: 'no' }, 2]);
  t.reads[1].res('a2');
  await tick();
  assert.equal(t.state().data, 'a2');
});

test('the read after a refusal that crosses a switch is dropped', async () => {
  const t = setup();
  await t.open('A', 'a');
  t.write();
  t.writes[0].rej(new Error('no'));
  await tick();
  void t.shown.load('B');
  t.reads[2].res('b');
  t.reads[1].res('a2');
  await tick();
  assert.equal(t.state().data, 'b');
});

test('an older write answer after a newer one is dropped; every answer reads again', async () => {
  const t = setup();
  await t.open('A', 'a');
  void t.shown.load('A'); // out before the writes
  const first = t.write();
  const second = t.write();
  t.writes[1].res('second');
  await tick();
  assert.equal(t.state().data, 'second');
  t.reads[1].res('stale');
  await tick();
  assert.equal(t.state().data, 'second');
  t.writes[0].res('first');
  await tick();
  assert.equal(t.state().data, 'second');
  assert.deepEqual([first.v, second.v, t.reads.length], ['first', 'second', 4]);
  t.reads[2].res('stale');
  t.reads[3].res('both');
  await tick();
  assert.equal(t.state().data, 'both');
});

test('an older success after a newer refusal is shown', async () => {
  const t = setup();
  await t.open('A', 'a');
  t.write();
  t.write();
  t.writes[1].rej(new Error('no'));
  await tick();
  t.writes[0].res('first');
  await tick();
  assert.equal(t.state().data, 'first');
});

test('a failed read keeps the last good data', async () => {
  const t = setup();
  await t.open('A', 'a');
  void t.shown.load('A');
  t.reads[1].rej(new Error('boom'));
  await tick();
  assert.deepEqual(t.state(), { data: 'a', error: 'boom' });
});

test('repo A, B, A again: the answer of A is shown', async () => {
  const t = setup();
  await t.open('A', 'a');
  const out = t.write();
  void t.shown.load('B');
  void t.shown.load('A');
  t.writes[0].res('a-new');
  await tick();
  assert.deepEqual([out.v, t.state().data], ['a-new', 'a-new']);
});
