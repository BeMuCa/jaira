import { test } from 'node:test';
import assert from 'node:assert/strict';
import { restoredText } from './restore.ts';

test('all back: one by handle, several by count', () => {
  assert.equal(restoredText(['AAA111'], [], []), 'AAA111 is back on the board');
  assert.equal(restoredText(['A', 'B'], [], []), '2 tickets are back on the board');
});

test('what stayed is named with its reason, never counted as back', () => {
  assert.equal(restoredText([], [{ handle: 'A', why: 'gone' }], []), 'Not restored: A (gone)');
  assert.equal(
    restoredText(['B'], [{ handle: 'A', why: 'gone' }, { handle: 'C', why: 'taken' }], []),
    'B is back on the board. Not restored: A (gone); C (taken)',
  );
});

test('a warning is said once, however many tickets carried it', () => {
  assert.equal(restoredText(['A', 'B'], [], ['not pushed', 'not pushed']), '2 tickets are back on the board. not pushed');
});
