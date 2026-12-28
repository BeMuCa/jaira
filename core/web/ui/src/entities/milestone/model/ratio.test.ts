import { test } from 'node:test';
import assert from 'node:assert/strict';
import { ratio } from './ratio.ts';

test('the meter never lies at the ends', () => {
  for (const [done, total, want] of [
    [0, 0, 0], [0, 5, 0], [5, 5, 1], [7, 5, 1], [1, 2, 0.5], [1, 400, 0.04], [399, 400, 0.96],
  ]) {
    assert.equal(ratio(done, total), want, `${done} of ${total}`);
  }
});
