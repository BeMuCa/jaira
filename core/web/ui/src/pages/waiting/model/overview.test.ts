import { test } from 'node:test';
import assert from 'node:assert/strict';
import { ageOf, heldFirst, isFresh, isView, TABS, withAnswer, type Stands, type WorkerRow } from './overview.ts';

const T = 1_000_000_000;
const report = (n: number) => ({ ticket: 'T8QS1Y', at: `t${n}`, origin: 'peer', session: 's', held: '', isNew: false, text: `report ${n}` });
const answer = (at: number, data: unknown) => JSON.stringify({ session: 'abc', at, data });
const list = (at: number, from: number, to: number, older: number) => answer(at, { reports: Array.from({ length: to - from }, (_, i) => report(from + i)), older });
const texts = (s: Stands) => s['overview-reports']!.data.reports.map((r) => r.text);

test('the newest stand of a view stays, whichever answer comes last, and one that cannot be read changes nothing', () => {
  let s = withAnswer({}, 'overview-prs', answer(T, { rows: [] }));
  assert.equal(s['overview-prs']!.at, T);
  s = withAnswer(s, 'overview-prs', answer(T + 5, { rows: [1] }));
  // The last one jaira kept, answered after the cockpit did.
  assert.equal(withAnswer(s, 'overview-prs', answer(T, { rows: [] })), s);
  for (const bad of ['', '{', 'null', '[]', '{"at":1}', '{"at":1,"data":null}', '{"data":{}}']) assert.equal(withAnswer(s, 'overview-prs', bad), s);
  assert.equal(s['overview-workers'], undefined);
});

test('older reports join the ones there, none twice; a list read anew since takes none', () => {
  const first = withAnswer({}, 'overview-reports', list(T, 0, 10, 5));
  // The last one the page has comes again, with those of its very time.
  const all = withAnswer(first, 'overview-reports', list(T + 9, 9, 13, 0), 't9');
  assert.deepEqual(texts(all), Array.from({ length: 13 }, (_, i) => `report ${i}`));
  assert.deepEqual([all['overview-reports']!.data.older, all['overview-reports']!.at], [0, T]);
  assert.equal(withAnswer(all, 'overview-reports', list(T + 9, 10, 15, 0), 't9'), all);
  assert.deepEqual(texts(withAnswer(all, 'overview-reports', list(T + 20, 0, 2, 0))), ['report 0', 'report 1']);
});

test('how old a stand is, also where the clocks differ a little', () => {
  const min = 60_000;
  assert.deepEqual([-5_000, 59_999, min, 59 * min, 61 * min, 24 * 60 * min, 50 * 60 * min].map((ms) => ageOf(T, T + ms)),
    ['just now', 'just now', '1 min ago', '59 min ago', '1 h 1 min ago', '1 d 0 h ago', '2 d 2 h ago']);
  assert.deepEqual([isFresh(T, T + 59_999), isFresh(T, T + min)], [true, false]);
});

test('who waits for the person stands first, the rest as it came', () => {
  const w = (id: string, state: WorkerRow['state']) => ({ id, state }) as WorkerRow;
  const all = [w('a', 'working'), w('b', 'idle'), w('c', 'question'), w('d', 'working'), w('e', 'blocked')];
  assert.deepEqual(heldFirst(all).map((x) => x.id), ['e', 'c', 'a', 'b', 'd']);
  assert.equal(all[0]!.id, 'a');
});

test('the views are told from the other asks', () => {
  assert.deepEqual(['overview-workers', 'overview-board', 'overview-prs', 'overview-reports', 'translate', 'overview'].map(isView), [true, true, true, true, false, false]);
});

test('the Summary is the first tab, and no cockpit is asked for it', () => {
  assert.deepEqual(TABS.map(([key]) => key), ['summary', 'workers', 'queue', 'prs', 'log', 'reports']);
  assert.equal(TABS[0]![2], undefined);
});
