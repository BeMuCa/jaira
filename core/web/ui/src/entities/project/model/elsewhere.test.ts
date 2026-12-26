import { test } from 'node:test';
import assert from 'node:assert/strict';
import { elsewhereText } from './elsewhere.ts';

const of = (key: string, waiting: number | null, error?: string) => ({ key, name: key, waiting, error });

test('what waits elsewhere leaves out the project shown and says what is not known', () => {
  assert.equal(elsewhereText([of('a', 4), of('b', 0)], 'a'), '');
  assert.equal(elsewhereText([of('a', 4), of('b', 2), of('c', 3)], 'a'), '5 waiting elsewhere');
  assert.equal(elsewhereText([of('a', 4), of('b', 2), of('c', null)], 'a'), '2 waiting elsewhere, 1 not counted');
  assert.equal(elsewhereText([of('a', null), of('b', null)], 'a'), '1 not counted');
  assert.equal(elsewhereText([of('a', 4), of('b', null, 'gone')], 'a'), '');
});
