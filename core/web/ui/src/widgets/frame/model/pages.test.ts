import { test } from 'node:test';
import assert from 'node:assert/strict';
import { countOf, pageOf, unreadOf, type Counted } from './pages.ts';

test('the address says the page', () => {
  assert.equal(pageOf('/', ''), 'board');
  assert.equal(pageOf('/', '#tickets'), 'board');
  assert.equal(pageOf('/waiting', ''), 'waiting');
  assert.equal(pageOf('/messages', '#chat'), 'messages');
  assert.equal(pageOf('/waiting', '#waiting'), 'waiting');
  assert.equal(pageOf('/waiting', '#overview'), 'overview');
});

test('the count claims nothing that is not known', () => {
  const text = (waiting: number | null, more: { problem?: string; error?: string } = {}, counted?: Counted) => countOf({ waiting, ...more }, counted)?.text;
  assert.equal(countOf(undefined), undefined);
  assert.equal(text(0), undefined);
  assert.equal(text(5), '5');
  assert.equal(text(99), '99');
  assert.equal(text(100), '99+');
  assert.equal(countOf({ waiting: 100 })?.label, '100 waiting');
  assert.equal(text(null), '?');
  assert.equal(text(null, { error: 'gone' }), undefined);
  assert.equal(text(3, { problem: 'one ref unread' }), '3+');
  assert.equal(text(0, { problem: 'one ref unread' }), '?');
  // What the page has read itself wins, its wholeness included.
  const whole = (n: number) => ({ n, isWhole: true });
  const part = (n: number) => ({ n, isWhole: false });
  for (const problem of [undefined, 'one ref unread']) {
    for (const waiting of [null, 0, 5]) {
      assert.equal(text(waiting, { problem }, whole(4)), '4');
      assert.equal(text(waiting, { problem }, whole(0)), undefined);
      assert.equal(text(waiting, { problem }, part(4)), '4+');
      assert.equal(text(waiting, { problem }, part(0)), '?');
    }
  }
});

test('the number beside Messages', () => {
  assert.equal(unreadOf(undefined), undefined);
  assert.equal(unreadOf(0), undefined);
  assert.deepEqual(unreadOf(3), { text: '3', label: '3 unread' });
  assert.equal(unreadOf(100)?.text, '99+');
});
