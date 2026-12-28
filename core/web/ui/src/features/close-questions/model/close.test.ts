import assert from 'node:assert/strict';
import { test } from 'node:test';
import { askerText, olderThanADay } from './close.ts';

const NOW = Date.parse('2026-12-28T12:00:00Z');
const q = (file: string, asked?: string) => ({ file, text: file, question: file, asked });

test('ticked beforehand are the questions older than a day, and no other', () => {
  const all = [q('new', '2026-12-28T11:00:00Z'), q('a day to the second', '2026-12-27T12:00:00Z'), q('old', '2026-12-27T11:59:59Z'), q('no time')];
  assert.deepEqual(olderThanADay(all, NOW), ['old']);
  assert.deepEqual(olderThanADay([], NOW), []);
});

test('a session that ended is told apart from one nobody knows, and one that runs is not mentioned', () => {
  assert.match(askerText({ asker: 'gone' }), /has ended/);
  assert.match(askerText({ asker: 'unknown' }), /not known/);
  assert.equal(askerText({}), '');
});
