import { test } from 'node:test';
import assert from 'node:assert/strict';
import { canDrag, dragged, draggable, lanesOf, prune, range, toggle } from './select.ts';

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

test('on-ref-only, behind-ref, filed and in-flight cards cannot be dragged or picked', () => {
  const t = { id: 'a' };
  assert.equal(canDrag(t, false, {}), true);
  assert.equal(canDrag(t, true, {}), false);
  assert.equal(canDrag({ ...t, 'on-ref-only': true }, false, {}), false);
  assert.equal(canDrag({ ...t, 'behind-ref': true }, false, {}), false);
  assert.equal(canDrag(t, false, { a: { to: 'x', seen: 0 } }), false);
  assert.equal(canDrag(t, false, { a: { to: 'x', at: '2026-01-01T00:00:00Z', seen: 0 } }), true);
});

test('a selected card that a refresh took off the board is dropped', () => {
  const d = { tickets: { todo: [{ id: 'a' }, { id: 'b', 'behind-ref': true }] } };
  assert.deepEqual([...draggable(d, {})], ['a']);
  assert.deepEqual(prune(['a', 'b', 'gone'], draggable(d, {})), ['a']);
});

test('the lane each card is shown in, for the move to name', () => {
  const tickets = { todo: [{ id: 'a' }], done: [{ id: 'b' }] };
  assert.deepEqual(lanesOf(tickets, ['b', 'a', 'gone']), { b: 'done', a: 'todo' });
});
