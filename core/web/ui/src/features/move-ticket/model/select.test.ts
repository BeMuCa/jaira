import { test } from 'node:test';
import assert from 'node:assert/strict';
import { canDrag, dragged, draggable, lanesOf, prune, questionsOf, range, toggle, versionsOf } from './select.ts';

test('toggle and dragged', () => {
  assert.deepEqual(toggle([], 'a'), ['a']);
  assert.deepEqual(toggle(['a', 'b'], 'a'), ['b']);
  assert.deepEqual(dragged('a', ['a', 'b']), ['a', 'b']);
  assert.deepEqual(dragged('c', ['a', 'b']), ['c']);
});

test('range stays in one lane and works in both directions', () => {
  const lane = ['a', 'b', 'c', 'd'];
  assert.deepEqual(range(['b'], lane, 'b', 'd'), ['b', 'c', 'd']);
  assert.deepEqual(range(['x', 'c'], lane, 'c', 'a'), ['x', 'a', 'b', 'c']);
  assert.deepEqual(range([], lane, 'a', 'd'), ['d'], 'an anchor no longer picked is none');
  assert.deepEqual(range([], lane, 'x', 'b'), ['b'], 'anchor in another lane');
});

test('filed and in-flight cards cannot be dragged or picked; a card without a current file can', () => {
  const t = { id: 'a' };
  assert.equal(canDrag(t, false, {}), true);
  assert.equal(canDrag(t, true, {}), false);
  assert.equal(canDrag(t, false, { a: { to: 'x', seen: 0 } }), false);
  assert.equal(canDrag(t, false, { a: { to: 'x', at: '2026-01-01T00:00:00Z', seen: 0 } }), true);
});

test('a selected card that a refresh took off the board is dropped', () => {
  const d = { tickets: { todo: [{ id: 'a' }, { id: 'b', 'behind-ref': true }] } };
  assert.deepEqual([...draggable(d, {})], ['a', 'b']);
  assert.deepEqual(prune(['a', 'b', 'gone'], draggable(d, {})), ['a', 'b']);
});

test('the lane each card is shown in, for the move to name', () => {
  const tickets = { todo: [{ id: 'a' }], done: [{ id: 'b' }] };
  assert.deepEqual(lanesOf(tickets, ['b', 'a', 'gone']), { b: 'done', a: 'todo' });
});

test('the question each card showed, "" for none; the open ticket is read in its panel', () => {
  const tickets = { human: [{ id: 'a', question: 'old?' }, { id: 'b' }, { id: 'c', question: 'newer?' }] };
  assert.deepEqual(questionsOf(tickets, ['a', 'b', 'gone']), { a: 'old?', b: '', gone: '' });
  assert.deepEqual(questionsOf(tickets, ['a', 'c'], { id: 'c', question: 'read?' }), { a: 'old?', c: 'read?' });
});

test('only a card without a current file names a version, the open panel before the card', () => {
  const tickets = { todo: [{ id: 'a', version: 'x' }, { id: 'b', version: '1', 'on-ref-only': true }, { id: 'c', version: '2', 'behind-ref': true }] };
  assert.deepEqual(versionsOf(tickets, ['a', 'b', 'c', 'gone']), { b: '1', c: '2' });
  assert.deepEqual(versionsOf(tickets, ['a', 'b'], { id: 'b', version: '3' }), { b: '3' });
  assert.deepEqual(versionsOf(tickets, ['a'], { id: 'a', version: '3' }), {});
});
