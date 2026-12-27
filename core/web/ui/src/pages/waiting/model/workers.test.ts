import { test } from 'node:test';
import assert from 'node:assert/strict';
import { groupsOf, silent, stateOf, type WorkerRow } from './workers.ts';

const row = (ticket: string, more: Partial<WorkerRow> = {}): WorkerRow => ({
  computer: 'build', this_computer: false, project: 'shop', ticket, title: '', lane: 'in-progress', role: 'worker', since: '2026-12-27T10:00:00Z',
  state: 'working', question: '', waits_for_person: false, heard: '2026-12-27T11:00:00Z', quiet: false, ...more,
});

test('every worker is in one group, and one on a quiet computer never among those that run', () => {
  const all = [
    row('A', { waits_for_person: true, state: 'question' }), row('B', { waits_for_person: true, quiet: true }), row('C'), row('D', { quiet: true }),
    row('E', { state: 'gone' }), row('F', { state: 'gone', quiet: true }), row('G', { state: 'idle' }), row('H', { state: 'something new' }), row('I', { state: 'unknown' }),
  ];
  assert.deepEqual(groupsOf(all).map((g) => [g.title, g.rows.map((w) => w.ticket).join('')]), [
    ['Waiting for you', 'AB'], ['Running', 'CGH'], ['State not known', 'I'], ['Ended before the ticket was finished', 'E'], ['Last heard a while ago', 'DF'],
  ]);
  assert.deepEqual(groupsOf([]), []);
});

test('the state of a worker on a quiet computer is what it was', () => {
  assert.deepEqual([row('A'), row('A', { quiet: true }), row('A', { state: 'something new' })].map(stateOf), ['working', 'was: working', 'something new']);
});

test('only a computer that is quiet is named', () => {
  const c = { computer: 'build', fingerprint: 'f', project: 'shop' };
  assert.deepEqual(silent([{ ...c, quiet: false, heard: 'x' }, { ...c, quiet: true }]), [{ ...c, quiet: true }]);
});
