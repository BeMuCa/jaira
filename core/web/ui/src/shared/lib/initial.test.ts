import { test } from 'node:test';
import assert from 'node:assert/strict';
import { initial } from './initial.ts';

test('the letter of an avatar is one whole character', () => {
  assert.equal(initial(' ada'), 'A');
  assert.equal(initial('👩‍💻 dev'), '👩‍💻');
  assert.equal(initial('  '), '');
});
