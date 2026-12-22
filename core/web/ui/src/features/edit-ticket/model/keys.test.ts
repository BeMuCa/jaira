import { test } from 'node:test';
import assert from 'node:assert/strict';
import { rowKeys } from './keys.ts';

test('a row keeps its key through an insert, a rewording and twins', () => {
  const a = rowKeys([], ['a', 'b']);
  const keys = (r: { key: number }[]) => r.map((x) => x.key);
  assert.deepEqual(keys(rowKeys(a, ['new', 'a', 'b'])), [3, ...keys(a)]);
  assert.deepEqual(keys(rowKeys(a, ['a', 'b reworded'])), keys(a));
  const twins = rowKeys([], ['t', 't']);
  assert.equal(new Set(keys(rowKeys(twins, ['t', 't']))).size, 2);
});
