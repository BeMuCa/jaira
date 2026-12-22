import { test } from 'node:test';
import assert from 'node:assert/strict';
import { moveNote, notePush } from './notices.ts';

test('a later push that goes through clears what the repository had not pushed', () => {
  const n: Record<string, string> = {};
  notePush(n, 'r', 'T1', 'remote down');
  notePush(n, 'r', 'T2', 'remote down');
  notePush(n, 'r2', 'T1', 'remote down');
  assert.match(n['r/T1'], /not pushed yet: remote down/);
  notePush(n, 'r', 'T2');
  assert.deepEqual(Object.keys(n), ['r2/T1']);
});

test('a landed move says what it could not do and what is unticked', () => {
  assert.equal(moveNote({}), '');
  assert.match(moveNote({ trim_error: 'no space', dod_unticked: 3 }), /not filed away: no space.*none of its 3 Done when/);
});
