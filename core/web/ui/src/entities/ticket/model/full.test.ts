import { test } from 'node:test';
import assert from 'node:assert/strict';
import { blockers, firstBlocker, linkFor, placeOf, type FullTicket } from './full.ts';

const t = (over: Partial<FullTicket>, links = {}) =>
  ({ blocked_by: [], panel: { links }, ...over }) as unknown as FullTicket;

test('place comes from where the file lies', () => {
  assert.equal(placeOf({ 'on-ref-only': true, filed_away: '' }), 'ref');
  assert.equal(placeOf({ 'on-ref-only': false, filed_away: '' }), 'board');
  assert.equal(placeOf({ 'on-ref-only': false, filed_away: '/r/.jaira/archive/x.md' }), 'archive');
  assert.equal(placeOf({ 'on-ref-only': false, filed_away: '/r/.jaira/logbook/a-1/x.md' }), 'logbook');
  assert.equal(placeOf({ 'on-ref-only': false, filed_away: 'C:\\r\\.jaira\\archive\\x.md' }), 'archive');
});

test('only a blocker the links resolved is a link; PR refs and unknown handles are text', () => {
  const full = t(
    { blocked_by: ['PR#12', 'pr#x', 'NOSUCHTICKETID0000000000000000', '01MA7AAWTXH4X07XHQEB4ZWKCM'] },
    {
      'blocked-by': [
        { id: '01MA7AAWTXH4X07XHQEB4ZWKCM', place: 'board' },
        { id: 'NOSUCHTICKETID0000000000000000', place: 'unknown' },
      ],
    },
  );
  assert.deepEqual(blockers(full), [
    { text: 'PR#12', id: null },
    { text: 'pr#x', id: null },
    { text: '000000', id: null },
    { text: '4ZWKCM', id: '01MA7AAWTXH4X07XHQEB4ZWKCM' },
  ]);
  assert.equal(firstBlocker(full), '01MA7AAWTXH4X07XHQEB4ZWKCM');
});

test('no blockers, null blocked_by and no links: nothing to follow', () => {
  assert.equal(firstBlocker(t({ blocked_by: null })), null);
  assert.deepEqual(blockers(t({ blocked_by: ['X'] })), [{ text: 'X', id: null }]);
});

test('a handle written by hand finds the link the server widened it to', () => {
  const id = '01MA8AGVBK26ZDDD2RQDQ6VCHH';
  const full = t({ blocked_by: ['q6vchh', 'PR#1'] }, { 'blocked-by': [{ id }] });
  assert.deepEqual(blockers(full), [
    { text: 'Q6VCHH', id },
    { text: 'PR#1', id: null },
  ]);
  assert.equal(firstBlocker(full), id);
  assert.equal(linkFor([{ id }] as never, 'Q6VCHH')?.id, id);
  assert.equal(linkFor([{ id }] as never, id)?.id, id);
  assert.equal(linkFor([{ id }] as never, 'ZZZZZZ'), undefined);
  assert.equal(linkFor([{ id }] as never, ' '), undefined);
  assert.equal(linkFor(undefined, 'Q6VCHH'), undefined);
});

test('an unknown-place entry the server echoes back is not a link, by id or by handle', () => {
  const unknown = [{ id: 'ZZZZZZ', place: 'unknown' }] as never;
  assert.equal(linkFor(unknown, 'ZZZZZZ'), undefined);
  assert.equal(linkFor(unknown, 'zzzzzz'), undefined);
  assert.deepEqual(blockers(t({ blocked_by: ['zzzzzz'] }, { 'blocked-by': unknown })), [{ text: 'zzzzzz', id: null }]);
});

test('an entry maps only to the link the server built for it: partial, ambiguous and unknown entries beside a resolved sibling', () => {
  const a = '01MA8AGVBK26ZDDD2RQDQ6VCHH';
  const b = '01MA8AGVBK26ZDDD2RQDQ6XYZZ';
  // the server: Q6VCHH widened to a, B written in full, 'h' ambiguous, 'nope' unknown
  const links = [
    { id: a, place: 'board' },
    { id: b, place: 'board' },
    { id: 'H', place: 'unknown' },
    { id: 'nope', place: 'unknown' },
  ] as never;
  const full = t({ blocked_by: ['H', 'nope', 'Q6VCHH', b, 'h'] }, { 'blocked-by': links });
  assert.deepEqual(
    blockers(full).map((x) => x.id),
    [null, null, a, b, null],
  );
  assert.equal(firstBlocker(t({ blocked_by: ['H', 'nope', b] }, { 'blocked-by': links })), b);
  for (const [entry, want] of [
    ['H', undefined],
    ['nope', undefined],
    ['q6vchh', a],
    [a, a],
  ] as const) assert.equal(linkFor(links, entry)?.id, want, entry);
});

test('an unknown link whose raw text ends in the handle never hides the resolved link, in either order', () => {
  const real = { id: '01MA8AGVBK26ZDDD2RQDQ6VCHH', place: 'board' };
  const junk = { id: 'ZZQ6VCHH', place: 'unknown' };
  for (const links of [[junk, real], [real, junk]] as never[]) {
    assert.equal(linkFor(links, 'Q6VCHH')?.id, real.id);
    assert.equal(linkFor(links, 'q6vchh')?.id, real.id);
    assert.equal(linkFor(links, 'ZZQ6VCHH'), undefined);
    const full = t({ blocked_by: ['ZZQ6VCHH', 'Q6VCHH'] }, { 'blocked-by': links });
    assert.deepEqual(blockers(full), [
      { text: 'Q6VCHH', id: null }, // handleOf: the last six
      { text: 'Q6VCHH', id: real.id },
    ]);
    assert.equal(firstBlocker(full), real.id);
    assert.equal(firstBlocker(t({ blocked_by: ['Q6VCHH'] }, { 'blocked-by': links })), real.id);
  }
});

test('an ambiguous handle stays text even when another entry resolved to a full id ending in it', () => {
  const full = '01MA8AGVBK26ZDDD2RQDQ6VCHH';
  const links = [
    { id: 'Q6VCHH', place: 'unknown' },
    { id: full, place: 'board' },
  ] as never;
  assert.equal(linkFor(links, 'Q6VCHH'), undefined);
  assert.equal(linkFor(links, full)?.id, full);
  assert.deepEqual(blockers(t({ blocked_by: ['Q6VCHH', full] }, { 'blocked-by': links })).map((x) => x.id), [null, full]);
});
