import { test } from 'node:test';
import assert from 'node:assert/strict';
import { handleOf, isOpen } from './handle.ts';

test('a handle is the last six characters of the id', () => {
  assert.equal(handleOf('01M6NNAXQ276DMK3A1GH3XXF5B'), '3XXF5B');
});

const id = '01M6NNAXQ276DMK3A1GH3XXF5B';
const card = { id, handle: '3XXF5B' };
const answered = (ref: string, found: string | null) => ({ id: ref, ticket: found === null ? null : { id: found } });
const none = answered('', null);

test('the card is open for its exact id or handle, before the panel has answered', () => {
  for (const ref of [id, '3XXF5B']) assert.equal(isOpen(card, ref, none), true, ref);
});

test('a lowercase handle or an id prefix opens the card the panel was answered with', () => {
  for (const ref of ['3xxf5b', id.slice(0, -1), '01m6nnaxq2']) {
    assert.equal(isOpen(card, ref, answered(ref, id)), true, ref);
    assert.equal(isOpen(card, ref, none), false, `${ref} before the answer`);
  }
});

test('an ambiguous or unknown address, another ticket or an older answer opens no card', () => {
  assert.equal(isOpen(card, '01M', answered('01M', null)), false);
  assert.equal(isOpen(card, 'nope', answered('nope', null)), false);
  assert.equal(isOpen(card, 'abc', answered('abc', '01OTHER')), false);
  assert.equal(isOpen(card, 'abc', answered('3xxf5b', id)), false);
});
