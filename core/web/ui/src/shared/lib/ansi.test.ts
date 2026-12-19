import { test } from 'node:test';
import assert from 'node:assert/strict';
import { ansi256 } from './ansi.ts';

test('base, cube and grey ranges', () => {
  assert.equal(ansi256(0), '#000000');
  assert.equal(ansi256(15), '#ffffff');
  assert.equal(ansi256(16), '#000000');
  assert.equal(ansi256(21), '#0000ff');
  assert.equal(ansi256(196), '#ff0000');
  assert.equal(ansi256(231), '#ffffff');
  assert.equal(ansi256(232), '#080808');
  assert.equal(ansi256(255), '#eeeeee');
});

test('out of range or not a number is null', () => {
  for (const v of [-1, 256, 1.5, NaN, Infinity, '12', null, undefined, {}]) assert.equal(ansi256(v), null);
});
