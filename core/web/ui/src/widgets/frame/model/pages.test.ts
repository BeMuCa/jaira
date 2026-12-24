import { test } from 'node:test';
import assert from 'node:assert/strict';
import { countOf, pageOf } from './pages.ts';

test('the address says the page', () => {
  assert.equal(pageOf('/', ''), 'epics');
  assert.equal(pageOf('/', '#overview'), 'epics');
  assert.equal(pageOf('/waiting', ''), 'waiting');
  assert.equal(pageOf('/waiting', '#waiting'), 'waiting');
  assert.equal(pageOf('/waiting', '#overview'), 'overview');
});

test('the count claims nothing that is not known', () => {
  const text = (waiting: number | null, more: { problem?: string; error?: string } = {}, counted?: number) => countOf({ waiting, ...more }, counted)?.text;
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
  assert.equal(text(5, {}, 4), '4');
  assert.equal(text(5, {}, 0), undefined);
  assert.equal(text(null, {}, 4), '4');
});
