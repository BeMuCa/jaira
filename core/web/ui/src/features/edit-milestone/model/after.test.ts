import { test } from 'node:test';
import assert from 'node:assert/strict';
import { afterTokens } from './after.ts';

test('names are cut at commas, trimmed, and empties dropped', () => {
  assert.deepEqual(afterTokens(' a, b-ABC123 ,, '), ['a', 'b-ABC123']);
  assert.deepEqual(afterTokens(''), []);
  assert.deepEqual(afterTokens('  '), []);
});
