import { test } from 'node:test';
import assert from 'node:assert/strict';
import { pushFailure } from '../../../shared/lib/push.ts';
import { moveNote, notePush, noteQueue, noteRecorded, queuedOf } from './notices.ts';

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
  assert.match(moveNote({ fetch_error: 'no answer in 15s' }), /fetched last.*no answer in 15s/);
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

test("a ticket's own warning, under the empty milestone, clears apart from a milestone's", () => {
  const q: Record<string, string> = {};
  noteQueue(q, 'r', 'T1', '', 'ticket');
  noteQueue(q, 'r', 'T1', 'm1', 'milestone');
  assert.deepEqual(queuedOf(q, 'r', 'T1'), [['', 'ticket'], ['m1', 'milestone']]);
  noteQueue(q, 'r', 'T1', '');
  assert.deepEqual(queuedOf(q, 'r', 'T1'), [['m1', 'milestone']]);
  noteQueue(q, 'r', 'T1', '', 'again');
  noteQueue(q, 'r', 'T1', 'm1');
  assert.deepEqual(queuedOf(q, 'r', 'T1'), [['', 'again']]);
});

test('an answer clears what it queued and files the rest under its ID; the write sent last decides', () => {
  const q: Record<string, string> = {};
  const seen: Record<string, number> = {};
  noteRecorded(q, seen, 'r', 2, { unqueued: { T1: 'one', T2: 'two' } });
  noteRecorded(q, seen, 'r', 3, {}); // a write that changed nothing
  noteRecorded(q, seen, 'r', 1, { queued: ['T1'] }); // sent before, answered late
  assert.deepEqual(queuedOf(q, 'r', 'T1'), [['', 'one']]);
  noteRecorded(q, seen, 'r', 4, { queued: ['T1'] });
  assert.deepEqual(queuedOf(q, 'r', 'T1'), []);
  noteRecorded(q, seen, 'r', 2, { unqueued: { T1: 'old' } }); // an old failure does not come back
  assert.deepEqual(queuedOf(q, 'r', 'T1'), []);
  assert.deepEqual(queuedOf(q, 'r', 'T2'), [['', 'two']]);
  noteRecorded(q, seen, 'other', 1, { queued: ['T2'] }); // another checkout, the same ID
  assert.deepEqual(queuedOf(q, 'r', 'T2'), [['', 'two']]);
});

test('the roadmap and the panel write one milestone: one order for both, per repo', () => {
  const q: Record<string, string> = {};
  const seen: Record<string, number> = {};
  noteRecorded(q, seen, 'r', 2, { unqueued: { m1: 'road' } }, '');
  noteRecorded(q, seen, 'r', 1, { queued: ['m1'] }, 'T1'); // an older panel answer, late
  assert.deepEqual(queuedOf(q, 'r', ''), [['m1', 'road']]);
  noteRecorded(q, seen, 'r', 4, { queued: ['m1'] }, 'T1');
  assert.deepEqual(queuedOf(q, 'r', ''), []);
  noteRecorded(q, seen, 'r', 3, { unqueued: { m1: 'old' } }, ''); // an older roadmap answer, late
  assert.deepEqual(queuedOf(q, 'r', ''), []);
  noteRecorded(q, seen, 'r', 5, { unqueued: { m1: 'panel' } }, 'T1');
  assert.deepEqual(queuedOf(q, 'r', 'T1'), [['m1', 'panel']]);
  noteRecorded(q, seen, 'r', 6, { queued: ['m1'] }, ''); // a queued roadmap write leaves the panel's warning
  assert.deepEqual(queuedOf(q, 'r', 'T1'), [['m1', 'panel']]);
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
