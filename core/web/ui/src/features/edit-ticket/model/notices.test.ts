import { test } from 'node:test';
import assert from 'node:assert/strict';
import { notePush } from './notices.ts';

test('a later push that goes through clears what the repository had not pushed', () => {
  const n: Record<string, string> = {};
  notePush(n, 'r', 'T1', 'remote down');
  notePush(n, 'r', 'T2', 'remote down');
  notePush(n, 'r2', 'T1', 'remote down');
  assert.match(n['r/T1'], /not pushed yet: remote down/);
  notePush(n, 'r', 'T2');
  assert.deepEqual(Object.keys(n), ['r2/T1']);
});
