import { test } from 'node:test';
import assert from 'node:assert/strict';
import { byDay, dayLabel, how, type Entry } from './list.ts';

const e = (over: Partial<Entry>): Entry => ({ id: 'x', handle: 'x', title: 't', place: 'logbook', day: '', by: '', kind: '', why: '', ...over });
const now = new Date(2026, 0, 1, 0, 30); // local, just past midnight

test('a day is read as a local date: today, yesterday, a date with its year, no date', () => {
  assert.equal(dayLabel('2026-01-01', now), 'Today');
  assert.equal(dayLabel('2025-12-31', now), 'Yesterday');
  assert.equal(dayLabel('2025-12-30', now), new Date(2025, 11, 30).toLocaleDateString(undefined, { day: 'numeric', month: 'long', year: 'numeric' }));
  assert.equal(dayLabel('', now), 'No date');
});

test('rows are grouped by day, newest first, No date last', () => {
  const g = byDay([e({ id: 'a' }), e({ id: 'b', day: '2025-12-31' }), e({ id: 'c', day: '2026-01-01' }), e({ id: 'd', day: '2025-12-31' })], now);
  assert.deepEqual(g.map((x) => [x.label, x.rows.map((r) => r.id)]), [['Today', ['c']], ['Yesterday', ['b', 'd']], ['No date', ['a']]]);
});

test('how a ticket ended', () => {
  assert.equal(how(e({ by: 'Ada' })), 'Done, filed by Ada');
  assert.equal(how(e({})), 'Done, filed');
  assert.equal(how(e({ place: 'archive', by: 'Ada' })), 'Archived by Ada');
  assert.equal(how(e({ place: 'archive', kind: 'wontfix', by: 'Ada', why: 'no <b>' })), "Rejected, won't fix, by Ada: no <b>");
  assert.equal(how(e({ place: 'archive', kind: 'duplicate' })), 'Rejected as duplicate');
  assert.equal(how(e({ place: 'ref', kind: 'obsolete', why: 'gone' })), 'Rejected as obsolete: gone');
  assert.equal(how(e({ kind: 'wontfix' })), "Rejected, won't fix");
  assert.equal(how(e({ kind: 'wontfix', why: 'no' })), "Rejected, won't fix: no");
  // The reason is the person's: no comma of it is touched.
  for (const why of ['too big, slow,', 'same as foo,: bar']) {
    assert.equal(how(e({ kind: 'wontfix', why })), `Rejected, won't fix: ${why}`);
    assert.equal(how(e({ kind: 'obsolete', by: 'Ada', why })), `Rejected as obsolete by Ada: ${why}`);
  }
});
