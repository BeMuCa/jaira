import { test } from 'node:test';
import assert from 'node:assert/strict';
import { neighbour } from './neighbour.ts';

const t = (id: string) => ({ id, handle: id.slice(-1) });
const lanes = { todo: [t('A1'), t('A2'), t('A3')], done: [t('B1')] };

test('next and previous in the same lane', () => {
  assert.equal(neighbour(lanes, 'A2', 1), 'A3');
  assert.equal(neighbour(lanes, 'A2', -1), 'A1');
});
test('the ends clamp', () => {
  assert.equal(neighbour(lanes, 'A3', 1), 'A3');
  assert.equal(neighbour(lanes, 'A1', -1), 'A1');
  assert.equal(neighbour(lanes, 'B1', 1), 'B1');
});
test('a handle finds its ticket too; an unknown one has no neighbour', () => {
  assert.equal(neighbour(lanes, '2', 1), 'A3');
  assert.equal(neighbour(lanes, 'ZZ', 1), null);
  assert.equal(neighbour({}, 'A1', 1), null);
});
