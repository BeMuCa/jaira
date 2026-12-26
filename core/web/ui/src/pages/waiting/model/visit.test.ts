import { test } from 'node:test';
import assert from 'node:assert/strict';
import { AWAY_MS, visit, visited } from './visit.ts';

const T = 1_000_000_000;
const store = () => {
  const held = new Map<string, string>();
  return { held, storage: () => ({ getItem: (k: string) => held.get(k) ?? null, setItem: (k: string, v: string) => void held.set(k, v) }) as unknown as Storage };
};

test('a look after a pause begins a visit; the looks within one keep what was new', () => {
  const first = visited(undefined, { at: T, lines: 5 });
  assert.equal(first.before, undefined);
  const still = visited(first, { at: T + AWAY_MS, lines: 7 });
  assert.equal(still.before, undefined);
  const back = visited(still, { at: T + 2 * AWAY_MS + 1, lines: 12 });
  assert.deepEqual(back.before, { at: T + AWAY_MS, lines: 7 });
  assert.deepEqual(visited(back, { at: T + 2 * AWAY_MS + 60_000, lines: 13 }).before, { at: T + AWAY_MS, lines: 7 });
});

test('each project is remembered alone, and a storage that is damaged or refused is a first visit', () => {
  const { held, storage } = store();
  assert.equal(visit('a', { at: T, lines: 5 }, storage), undefined);
  assert.deepEqual(visit('a', { at: T + AWAY_MS + 1, lines: 6 }, storage), { at: T, lines: 5 });
  assert.equal(visit('b', { at: T + AWAY_MS + 1, lines: 6 }, storage), undefined);
  for (const bad of ['', '{', 'null', '[]', '{"last":{"at":"x"}}']) {
    for (const key of held.keys()) held.set(key, bad);
    assert.equal(visit('a', { at: T, lines: 1 }, storage), undefined, bad);
  }
  assert.equal(visit('a', { at: T, lines: 1 }, () => { throw new Error('refused'); }), undefined);
});

test('a look that could not read the journal is not noted, so old lines are not new the next time', () => {
  const { storage } = store();
  visit('a', { at: T, lines: 5 }, storage);
  const back = T + AWAY_MS + 1;
  assert.deepEqual(visit('a', { at: back, lines: null }, storage), { at: T, lines: 5 });
  assert.deepEqual(visit('a', { at: back + AWAY_MS + 1, lines: 5 }, storage), { at: T, lines: 5 });
});
