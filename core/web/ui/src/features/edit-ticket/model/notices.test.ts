import { test } from 'node:test';
import assert from 'node:assert/strict';
import { moveNote, notePush, noteQueue, pushFailure, queuedOf } from './notices.ts';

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

test('a not-queued warning outlives other writes and goes by dismiss or its own milestone', () => {
  const q: Record<string, string> = {};
  noteQueue(q, 'r', 'T1', 'm1', 'm1 not queued');
  noteQueue(q, 'r', 'T1', 'm2', 'm2 not queued'); // a second one adds, never replaces
  noteQueue(q, 'r', 'T2', 'm1', 'other ticket');
  assert.deepEqual(queuedOf(q, 'r', 'T1'), [['m1', 'm1 not queued'], ['m2', 'm2 not queued']]);
  noteQueue(q, 'r', 'T1', 'm3'); // a clean write of another milestone
  assert.equal(queuedOf(q, 'r', 'T1').length, 2);
  noteQueue(q, 'r', 'T1', 'm1'); // the same milestone went through; dismiss does the same
  assert.deepEqual(queuedOf(q, 'r', 'T1'), [['m2', 'm2 not queued']]);
  assert.equal(queuedOf(q, 'r', 'T2').length, 1);
});

test('the failed-push part of an answer leaves out what was not queued', () => {
  assert.equal(pushFailure({}), undefined);
  assert.equal(pushFailure({ push_error: 'remote down' }), 'remote down');
  assert.equal(pushFailure({ push_error: 'not queued', not_queued: 'not queued' }), '');
  assert.equal(pushFailure({ push_error: 'not queued; remote down', not_queued: 'not queued' }), 'remote down');
});

test('a roadmap warning, under the empty id, stays apart from the tickets of its repo', () => {
  const q: Record<string, string> = {};
  noteQueue(q, 'r', '', 'm1', 'a');
  noteQueue(q, 'r', '', 'm2', 'b');
  noteQueue(q, 'r', 'T1', 'm1', 'c');
  assert.deepEqual(queuedOf(q, 'r', ''), [['m1', 'a'], ['m2', 'b']]);
  assert.deepEqual(queuedOf(q, 'r', 'T1'), [['m1', 'c']]);
  noteQueue(q, 'r', '', 'm1');
  assert.deepEqual(queuedOf(q, 'r', ''), [['m2', 'b']]);
  assert.deepEqual(queuedOf(q, 'r', 'T1'), [['m1', 'c']]);
});
