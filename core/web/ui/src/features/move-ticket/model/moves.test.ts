import { test } from 'node:test';
import assert from 'node:assert/strict';
import { neededFields, merge, overlay, ready, retries, settled, worthTelling, type MoveResult } from './moves.ts';

const t = (id: string, status: string, at = '2026-01-01T10:00:00Z') => ({ id, handle: id, title: id, status, updated_at: at });
const board = (...ts: ReturnType<typeof t>[]) => ({
  tickets: Object.fromEntries(['todo', 'human', 'done'].map((l) => [l, ts.filter((x) => x.status === l)])),
});
const refused = (id: string, needs: string[], force = true): MoveResult => ({
  id, moved: false, refusal: { refused: [{ code: 'c', message: 'm' }], force_allowed: force, needs },
});

test('overlay puts a pending card on top of its target lane and leaves the data alone', () => {
  const d = board(t('a', 'todo'), t('b', 'done'));
  const o = overlay(d, { a: { to: 'done', seen: 0 } });
  assert.deepEqual(o.tickets.done.map((x) => x.id), ['a', 'b']);
  assert.deepEqual(o.tickets.todo, []);
  assert.deepEqual(d.tickets.todo.map((x) => x.id), ['a']);
  assert.equal(overlay(d, { gone: { to: 'done', seen: 0 } }).tickets.done.length, 1);
});

test('settled: an older board answer keeps the overlay, the move or a later write drops it', () => {
  const at = '2026-01-01T10:00:05Z';
  const p = { a: { to: 'done', at, seen: 0 } };
  assert.ok(settled(p, board(t('a', 'todo'))).a, 'older answer: no jump back');
  assert.ok(settled(p, board(t('a', 'todo', at))).a, 'same second, old lane');
  assert.equal(settled(p, board(t('a', 'done', at))).a, undefined);
  assert.equal(settled(p, board(t('a', 'human', '2026-01-01T10:00:06Z'))).a, undefined);
  assert.equal(settled(p, board()).a, undefined, 'no longer on the board');
  // a write by someone else in the same second: the second answer since the move is fresh
  const once = settled(p, board(t('a', 'human', at)));
  assert.equal(settled(once, board(t('a', 'human', at))).a, undefined);
  // still in flight: nothing settles it
  assert.ok(settled({ a: { to: 'done', seen: 0 } }, board(t('a', 'done', '2027-01-01T00:00:00Z'))).a);
});

test('retries: each ticket gets only the fields it was ever asked for', () => {
  const asked: Record<string, string[]> = {};
  const values = { note: ' open ', question: 'why?' };
  const groups = retries([refused('a', ['note'], false), refused('b', []), refused('c', ['question'])], asked, values, false);
  assert.deepEqual(groups, [
    { ids: ['a'], body: { note: 'open', force: false } },
    { ids: ['b'], body: { force: false } },
    { ids: ['c'], body: { question: 'why?', force: false } },
  ]);
  // a is refused again by a gate that no longer names the note: the force still carries it
  assert.deepEqual(retries([refused('a', [])], asked, values, true), [{ ids: ['a'], body: { note: 'open', force: true } }]);
});

test('force takes only the refusals that allow it; errors and moved tickets are never retried', () => {
  const rs = [refused('a', ['note'], false), refused('b', []), { id: 'c', moved: true }, { id: 'd', moved: false, error: 'gone' }];
  assert.deepEqual(retries(rs, {}, {}, true), [{ ids: ['b'], body: { force: true } }]);
});

test('needed fields and blank values', () => {
  const rs = [refused('a', ['note']), refused('b', ['question'])];
  assert.deepEqual(neededFields(rs, { a: ['what'] }), ['what', 'note', 'question']);
  for (const blank of [undefined, '', '  \n\t '])
    assert.equal(ready(['note'], { note: blank as string }), false);
  assert.equal(ready(['note'], { note: 'x' }), true);
  assert.equal(ready([], {}), true);
});

test('an answer to a retry keeps the refusal, and so the typed text, unless a retry makes no sense', () => {
  const old = refused('a', ['note']);
  const error = (status: number): MoveResult => ({ id: 'a', moved: false, status, error: `e${status}` });
  for (const status of [400, 500]) assert.deepEqual(merge(old, error(status)), { ...error(status), refusal: old.refusal });
  // Kept over a second bad answer too.
  assert.deepEqual(merge(merge(old, error(400)), error(400)).refusal, old.refusal);
  const again = { ...refused('a', ['question']), status: 409, error: 'refused' };
  for (const now of [error(404), error(409), again, { id: 'a', moved: true }, { id: 'a', moved: false, unchanged: true }]) assert.equal(merge(old, now), now);
  assert.equal(merge(undefined, error(400)).refusal, undefined);
});

test('worthTelling', () => {
  assert.equal(worthTelling([{ id: 'a', moved: true }, { id: 'b', moved: false, unchanged: true }]), false);
  assert.equal(worthTelling([refused('a', [])]), true);
  assert.equal(worthTelling([{ id: 'a', moved: false, error: 'x' }]), true);
  assert.equal(worthTelling([{ id: 'a', moved: true, trim_error: 'x' }]), true);
  assert.equal(worthTelling([{ id: 'a', moved: true }], 'push failed'), true);
});
