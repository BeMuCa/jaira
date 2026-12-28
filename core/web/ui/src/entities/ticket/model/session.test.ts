import { test } from 'node:test';
import assert from 'node:assert/strict';
import { live, roughAge, sessionLines, workOf } from './session.ts';

const now = Date.parse('2026-12-19T12:00:00Z');
const STALE = 20 * 60_000;
const at = (min: number) => new Date(now - min * 60_000).toISOString();

test('no sessions, no lines; a session with neither focus nor ticket is skipped', () => {
  assert.deepEqual(sessionLines([], STALE, now), []);
  assert.deepEqual(sessionLines([{ id: 'a', focus: '', updated_at: at(1) }], STALE, now), []);
});

test('a live session is plain, a quiet one is dimmed and says how long', () => {
  const [live, quiet] = sessionLines([
    { id: 'a', focus: 'fixing', ticket_id: '01MA7AB0N5P69YHSDPQV2T196J', model: 'opus', updated_at: at(5) },
    { id: 'b', focus: 'idle', updated_at: at(25) },
  ], STALE, now);
  assert.equal(live.quiet, false);
  assert.equal(live.handle, '2T196J');
  assert.equal(quiet.quiet, true);
  assert.equal(quiet.note, 'quiet 25m');
});

test('an unreadable time is no agent at work, in the list as on the cards', () => {
  const [line] = sessionLines([{ id: 'a', focus: 'x', updated_at: 'nope' }], STALE, now);
  assert.deepEqual([line.quiet, line.note], [true, 'quiet']);
});

test('rough age', () => {
  assert.deepEqual([0, 59, 60, 3600, 86400, 172800].map((s) => roughAge(s * 1000)), ['moments', 'moments', '1m', '1h', '1d', '2d']);
});

test('a line keeps the whole ticket id, and only sessions that are not quiet count', () => {
  const lines = sessionLines([
    { id: 'a', focus: 'x', ticket_id: '01MA7AB0N5P69YHSDPQV2T196J', updated_at: at(1) },
    { id: 'b', focus: 'y', updated_at: at(25) },
    { id: 'c', focus: 'z', updated_at: at(2) },
  ], STALE, now);
  assert.equal(lines[0].ticket, '01MA7AB0N5P69YHSDPQV2T196J');
  assert.equal(lines[1].ticket, '');
  assert.equal(live(lines), 2);
  assert.equal(live([]), 0);
});

test('work by ticket: the newest session wins; a quiet or undated one is no agent', () => {
  const work = workOf([
    { id: 'a', focus: 'older', ticket_id: 'T1', model: 'opus', updated_at: at(5) },
    { id: 'b', focus: 'newer', ticket_id: 'T1', updated_at: at(1) },
    { id: 'c', focus: 'gone', ticket_id: 'T2', updated_at: at(25) },
    { id: 'd', focus: 'when?', ticket_id: 'T3', updated_at: 'nope' },
    { id: 'e', focus: 'no ticket', updated_at: at(1) },
  ], STALE, now);
  assert.deepEqual([...work], [['T1', { doing: 'newer', model: '' }]]);
  assert.equal(workOf(null as never, STALE, now).size, 0);
});
