import { test } from 'node:test';
import assert from 'node:assert/strict';
import { move } from './cursor.ts';

const col = (...ids: string[]) => ({ cards: ids.map((key) => ({ key })) });
const cols = [col('a', 'b', 'c'), col(), col('d')];

test('j k stay in the lane and stop at its ends', () => {
  assert.equal(move(cols, 'a', 'down'), 'b');
  assert.equal(move(cols, 'c', 'down'), 'c');
  assert.equal(move(cols, 'a', 'up'), 'a');
});
test('arrows skip empty lanes and keep the row as far as it goes', () => {
  assert.equal(move(cols, 'c', 'right'), 'd');
  assert.equal(move(cols, 'd', 'left'), 'a');
  assert.equal(move(cols, 'd', 'right'), 'd');
});
test('g and G, no cursor yet, a card gone, an empty board', () => {
  assert.equal(move(cols, 'b', 'last'), 'c');
  assert.equal(move(cols, 'b', 'first'), 'a');
  assert.equal(move(cols, '', 'down'), 'a');
  assert.equal(move(cols, '', 'last'), 'c');
  assert.equal(move(cols, 'gone', 'last'), 'c');
  assert.equal(move(cols, 'gone', 'up'), 'a');
  assert.equal(move([col()], 'a', 'down'), null);
});
test('a ticket on the board and filed away is two cards, and both are reached', () => {
  const twice = [col('a', 'b', 'log:a', 'c')];
  assert.equal(move(twice, 'b', 'down'), 'log:a');
  assert.equal(move(twice, 'log:a', 'down'), 'c');
});
