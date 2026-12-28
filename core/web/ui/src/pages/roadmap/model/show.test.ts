import { test } from 'node:test';
import assert from 'node:assert/strict';
import { withMilestone } from './show.ts';

test('an empty filter becomes the milestone term', () => assert.equal(withMilestone('', 'q4'), 'milestone:q4'));
test('the milestone term is replaced, other terms stay as typed', () => {
  assert.equal(withMilestone('user:ada milestone:old fix', 'q4'), 'user:ada fix milestone:q4');
  assert.equal(withMilestone('MILESTONE:a,b', 'q4'), 'milestone:q4');
});
test('quoted text keeps its spaces', () => assert.equal(withMilestone('title:"two words" x', 'q4'), 'title:"two words" x milestone:q4'));
test('a twin is addressed by its label with the ID', () => assert.equal(withMilestone('', 'q4-ABC123'), 'milestone:q4-ABC123'));
