import { test } from 'node:test';
import assert from 'node:assert/strict';
import { few, happened, isSince, nextOf, nowOf, sentenceOf, type Event, type Summary, type Written } from './summary.ts';

const T = Date.parse('2026-12-26T12:00:00Z');
const iso = (min: number) => new Date(T + min * 60_000).toISOString();
const event = (line: number, more: Partial<Event> = {}): Event => ({ line, at: iso(line), kind: 'done', tickets: ['A3K9QP'], text: `result ${line}`, ...more });
const written: Written = { state: 'waiting', line: 'The export is ready.', needed: ['Try it'], next: 'It goes out', if_yes: 'a', if_no: 'b', written_at: iso(0) };
const summary = (more: Partial<Summary> = {}): Summary => ({ at: iso(0), written: null, now: null, next: null, working: [], lines: 0, events: [], is_cut: false, questions: [], problems: [], ...more });
// The newest first, as jaira web sends them.
const events = (n: number) => Array.from({ length: n }, (_, i) => event(n - i));

test('now and next are what was written last, by the summary or a line after it', () => {
  assert.equal(nowOf(summary(), T), undefined);
  assert.equal(nextOf(summary(), T), undefined);
  const s = summary({ written });
  assert.deepEqual(nowOf(s, T + 60 * 60_000), { text: 'Waiting for you: The export is ready.', tickets: '', age: '1 h 0 min ago' });
  assert.equal(nextOf(s, T)!.text, 'It goes out');
  const later = summary({ written, now: event(5, { text: 'Invoices' }), next: event(5, { text: 'Taxes' }) });
  assert.deepEqual(nowOf(later, T + 5 * 60_000), { text: 'Invoices', tickets: 'A3K9QP', age: 'just now' });
  assert.equal(nextOf(later, T)!.text, 'Taxes');
  const older = summary({ written, now: event(-5), next: event(-5) });
  assert.deepEqual([nowOf(older, T)!.text, nextOf(older, T)!.text], ['Waiting for you: The export is ready.', 'It goes out']);
  assert.equal(nowOf(summary({ now: event(-5, { text: 'Invoices' }) }), T)!.text, 'Invoices');
});

test('each line is one short sentence', () => {
  const lane = (lane_kind?: string) => sentenceOf(event(1, { kind: 'lane', text: 'Export', lane_kind }));
  assert.deepEqual([lane('terminal'), lane('human'), lane('parking'), lane()], ['Finished: Export', 'Waits for a person: Export', 'Blocked: Export', 'Left the board: Export']);
  assert.deepEqual([
    event(1), event(1, { kind: 'decided', text: 'Go' }), event(1, { kind: 'stuck', text: 'No key' }), event(1, { kind: 'merged', ref: '#12', text: 'Export' }),
    event(1, { kind: 'release', ref: 'v1', text: 'v1' }), event(1, { kind: 'release', ref: 'v1', text: 'Exports' }),
  ].map(sentenceOf), ['result 1', 'Decided: Go', 'Stuck: No key', 'Merged #12: Export', 'Released v1', 'Released v1: Exports']);
});

test('new lines are marked, three to seven are shown, and the rest is counted', () => {
  const seen = (lines: number, n = 20, more: Partial<Summary> = {}) => {
    const h = happened(summary({ events: events(n), lines: n, ...more }), { at: T, lines });
    return [h.lines.length, h.lines.filter((l) => l.isNew).length, h.more];
  };
  assert.deepEqual(seen(20), [3, 0, '']);
  assert.deepEqual(seen(19), [3, 1, '']);
  assert.deepEqual(seen(15), [5, 5, '']);
  assert.deepEqual(seen(13), [7, 7, '']);
  assert.deepEqual(seen(5), [7, 7, 'and 8 more']);
  // Older ones were left out: more may be new only where all that came is.
  assert.deepEqual(seen(0, 20, { is_cut: true }), [7, 7, 'and 13+ more']);
  assert.deepEqual(seen(5, 20, { is_cut: true }), [7, 7, 'and 8 more']);
  assert.deepEqual(seen(0, 2), [2, 2, '']);
  assert.deepEqual(seen(0, 0), [0, 0, '']);
  // The journal was started over: all of it is new.
  assert.deepEqual(seen(500, 4), [4, 4, '']);
});

test('a first visit marks nothing', () => {
  const h = happened(summary({ events: events(20), lines: 20 }), undefined);
  assert.deepEqual([h.lines.length, h.lines.some((l) => l.isNew), h.more], [7, false, '']);
});

test('what arrived late under an old time is new, and stands at its time', () => {
  const late = event(9, { at: iso(-600), text: 'late' });
  const h = happened(summary({ events: [...events(8), late], lines: 9 }), { at: T + 60_000_000, lines: 8 });
  assert.deepEqual(h.lines.map((l) => [l.text, l.isNew]), [['result 8', false], ['result 7', false], ['late', true]]);
});

test('what came to the person since, and the first few of a list', () => {
  const before = { at: T, lines: 0 };
  assert.deepEqual([isSince(iso(1), before), isSince(iso(-1), before), isSince(undefined, before), isSince(iso(1), undefined)], [true, false, false, false]);
  assert.deepEqual([few([1, 2, 3, 4, 5]), few([1])], [{ first: [1, 2, 3], more: 2 }, { first: [1], more: 0 }]);
});
