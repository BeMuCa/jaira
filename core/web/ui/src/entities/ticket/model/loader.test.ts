import { test } from 'node:test';
import assert from 'node:assert/strict';
import { createLoader, type PanelState } from './loader.ts';
import type { FullTicket } from './full.ts';

const tk = (id: string) => ({ id }) as unknown as FullTicket;
function setup() {
  const pending: Record<string, { res: (t: FullTicket) => void; rej: (e: unknown) => void }[]> = {};
  const get = (_r: string, id: string) =>
    new Promise<FullTicket>((res, rej) => (pending[id] ??= []).push({ res, rej }));
  let s = {} as PanelState;
  const loader = createLoader(get, (x) => (s = x));
  return { loader, pending, state: () => s };
}
const tick = () => new Promise((r) => setTimeout(r, 0));

test('an answer after the user went on is dropped', async () => {
  const { loader, pending, state } = setup();
  void loader.load('r', 'A');
  void loader.load('r', 'B'); // fast j/k
  pending.B[0].res(tk('B'));
  await tick();
  pending.A[0].res(tk('A')); // late
  await tick();
  assert.equal(state().ticket?.id, 'B');
  assert.equal(state().id, 'B');
});

test('another ticket clears the old one at once; the same one keeps it while refetching', async () => {
  const { loader, pending, state } = setup();
  void loader.load('r', 'A');
  pending.A[0].res(tk('A'));
  await tick();
  void loader.load('r', 'A');
  assert.equal(state().ticket?.id, 'A');
  assert.equal(state().loading, true);
  void loader.load('r', 'B');
  assert.equal(state().ticket, null);
  assert.equal(state().loading, true);
});

test('404 is not-found; another failure is an error; a failed refetch keeps the ticket', async () => {
  const { loader, pending, state } = setup();
  void loader.load('r', 'A');
  pending.A[0].rej(Object.assign(new Error('ticket A: not found'), { status: 404 }));
  await tick();
  assert.deepEqual([state().notFound, state().error, state().ticket], [true, '', null]);
  void loader.load('r', 'B');
  pending.B[0].res(tk('B'));
  await tick();
  void loader.load('r', 'B');
  pending.B[1].rej(new Error('boom'));
  await tick();
  assert.deepEqual([state().notFound, state().error, state().ticket?.id], [false, 'boom', 'B']);
});

test('no id empties the panel and drops what is in flight', async () => {
  const { loader, pending, state } = setup();
  void loader.load('r', 'A');
  void loader.load('r', '');
  pending.A[0].res(tk('A'));
  await tick();
  assert.equal(state().ticket, null);
  assert.equal(state().id, '');
});

test('a write answer is shown and a read asked before it is dropped; another ticket is left alone', async () => {
  const { loader, pending, state } = setup();
  void loader.load('r', 'A');
  pending.A[0].res(tk('A'));
  await tick();
  void loader.load('r', 'A');
  loader.put('r', { ...tk('A'), title: 'written' });
  pending.A[1].res({ ...tk('A'), title: 'older' });
  await tick();
  assert.equal(state().ticket?.title, 'written');
  loader.put('r', tk('B'));
  loader.put('other', tk('A'));
  assert.equal(state().ticket?.title, 'written');
  // The answer is the write's own state: what came after it is read again.
  pending.A[2].res({ ...tk('A'), title: 'changed during the push' });
  await tick();
  assert.equal(state().ticket?.title, 'changed during the push');
});

test('a write answer older than what a live read already showed is not put over it, only read again', async () => {
  const { loader, pending, state } = setup();
  const at = (sec: number, title: string) => ({ ...tk('A'), title, updated_at: `2026-12-21T22:00:0${sec}Z` });
  const seen: (string | undefined)[] = [];
  const step = async () => { await tick(); seen.push(state().ticket?.title); };
  void loader.load('r', 'A');
  pending.A[0].res(at(1, 'before'));
  await step();
  void loader.load('r', 'A'); // live, while the write is pushed
  pending.A[1].res(at(3, 'mine and theirs'));
  await step();
  loader.put('r', at(2, 'mine'));
  await step();
  pending.A[2].res(at(3, 'mine and theirs'));
  await step();
  assert.deepEqual(seen, ['before', 'mine and theirs', 'mine and theirs', 'mine and theirs']);
  // Within one second the stamps say nothing: the answer is shown, then read again.
  loader.put('r', at(3, 'saved again'));
  await step();
  assert.equal(seen.at(-1), 'saved again');
  assert.equal(pending.A.length, 4);
});
