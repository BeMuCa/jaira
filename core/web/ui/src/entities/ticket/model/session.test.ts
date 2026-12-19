import { test } from 'node:test';
import assert from 'node:assert/strict';
import { roughAge, sessionLines } from './session.ts';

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

test('an unreadable time is not quiet', () => {
  assert.equal(sessionLines([{ id: 'a', focus: 'x', updated_at: 'nope' }], STALE, now)[0].quiet, false);
});

test('rough age', () => {
  assert.deepEqual([0, 59, 60, 3600, 86400, 172800].map((s) => roughAge(s * 1000)), ['moments', 'moments', '1m', '1h', '1d', '2d']);
});
