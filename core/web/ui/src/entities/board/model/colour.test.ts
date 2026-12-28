import { test } from 'node:test';
import assert from 'node:assert/strict';
import { ansiHex, barColour, slots } from './colour.ts';

test('the 16 base colours, the colour cube and the grey ramp map to xterm values', () => {
  assert.equal(ansiHex(1), '#cd0000');
  assert.equal(ansiHex(15), '#ffffff');
  assert.equal(ansiHex(16), '#000000');
  assert.equal(ansiHex(196), '#ff0000');
  assert.equal(ansiHex(30), '#008787');
  assert.equal(ansiHex(232), '#080808');
  assert.equal(ansiHex(255), '#eeeeee');
});

test('a value that is no ANSI-256 colour has none', () => {
  for (const n of [-1, 256, 1.5, NaN]) assert.equal(ansiHex(n), null);
  assert.equal(barColour(undefined, 'dark'), null);
});

test('black is lifted on dark and white is darkened on light, others stay', () => {
  assert.notEqual(barColour(16, 'dark'), '#000000');
  assert.equal(barColour(16, 'light'), '#000000');
  assert.notEqual(barColour(15, 'light'), '#ffffff');
  assert.equal(barColour(15, 'dark'), '#ffffff');
  assert.equal(barColour(196, 'dark'), '#ff0000');
});

test('at most three slots in order; a tag without a colour keeps its slot, empty', () => {
  assert.equal(slots([1, 2, 3, 4, 5]).length, 3);
  const two = slots([undefined, 2]);
  assert.equal(two.length, 2);
  assert.equal(two[0], null);
  assert.ok(two[1]);
  assert.deepEqual(slots([]), []);
});
