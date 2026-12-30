import assert from 'node:assert/strict';
import { test } from 'node:test';
import { commonOf, mandateOf, summaryOf, untilOf } from './away.ts';
import type { AwayProject, Where } from './types.ts';

const all = (...states: Where[]): AwayProject[] => states.map((state, i) => ({ key: `p-${i}`, name: `p${i}`, state, all: false }));

test('the head says one state for all, or how many are in each', () => {
  assert.equal(summaryOf(all('away', 'away')), 'Away, all projects');
  assert.equal(summaryOf(all('here')), 'At the computer');
  assert.equal(summaryOf(all('away', 'here', 'away')), 'At the computer: 1 · Away: 2');
  assert.equal(summaryOf([]), '');
  assert.equal(commonOf(all('away', 'phone')), undefined);
});

test('a time that has passed today is tomorrow\'s', () => {
  const now = new Date(2026, 11, 31, 18, 0);
  assert.deepEqual(untilOf('18:30', now), new Date(2026, 11, 31, 18, 30));
  assert.deepEqual(untilOf('07:30', now), new Date(2027, 0, 1, 7, 30));
  assert.deepEqual(untilOf('18:00', now), new Date(2027, 0, 1, 18, 0));
  assert.equal(untilOf('', now), undefined);
});

test('the mandate says when it does not count', () => {
  const [p] = all('away');
  assert.match(mandateOf(p), /accepts nothing/);
  assert.match(mandateOf({ ...p, mandate: true }), /does not count/);
  assert.match(mandateOf({ ...p, mandate: true, by_person: true }), /merges your tickets now/);
  assert.match(mandateOf({ ...p, mandate: true, state: 'here' }), /^While you are away/);
});
