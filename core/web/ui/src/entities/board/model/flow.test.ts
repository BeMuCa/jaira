import { test } from 'node:test';
import assert from 'node:assert/strict';
import { markCap, marks, visibleRange } from './flow.ts';

const states = (n: number) => Array.from({ length: n }, () => '' as const);

test('one mark per ticket, at most 5 per lane, 3 with more than 10 lanes, then the rest', () => {
  for (const [n, lanes, shown, more] of [[0, 8, 0, 0], [5, 8, 5, 0], [6, 10, 5, 1], [6, 11, 3, 3], [200, 14, 3, 197]] as const) {
    const m = marks(states(n), lanes);
    assert.deepEqual([m.shown.length, m.more], [shown, more], `${n} tickets, ${lanes} lanes`);
  }
});

test('the cap drops past 10 lanes', () => {
  assert.deepEqual([markCap(10), markCap(11)], [5, 3]);
});

test('the bar covers the stages of the lanes in sight', () => {
  const lanes = [{ left: 0, width: 100 }, { left: 110, width: 100 }, { left: 220, width: 100 }];
  const stages = [{ left: 0, width: 50 }, { left: 50, width: 50 }, { left: 100, width: 50 }];
  assert.deepEqual(visibleRange(lanes, stages, 0, 320), { start: 0, width: 150 });
  assert.deepEqual(visibleRange(lanes, stages, 50, 160), { start: 25, width: 50 });
  assert.deepEqual(visibleRange(lanes, stages, -40, 1000), { start: 0, width: 150 });
  assert.deepEqual(visibleRange([], [], 0, 100), { start: 0, width: 0 });
  assert.deepEqual(visibleRange(lanes, stages.slice(1), 0, 100), { start: 0, width: 0 });
});
