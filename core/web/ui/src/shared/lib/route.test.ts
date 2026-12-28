import { test } from 'node:test';
import assert from 'node:assert/strict';
import { DEFAULT_VIEW, format, parse, pushes, step, stripRepo, type Route } from './route.ts';

const cases: Route[] = [
  { repo: 'jaira-3f9a1c', view: 'board', board: '', ticket: '', wide: false, q: '', me: false, at: '' },
  { repo: 'jaira-3f9a1c', view: 'board', board: 'my board', ticket: 'ABC123', wide: true, q: 'tag:ui "a b" x&y=#%', me: true, at: '' },
  { repo: 'jaira-3f9a1c', view: 'logbook', board: 'Überprüfung 日本語', ticket: '', wide: false, q: '', me: false, at: '' },
  { repo: 'repo with space', view: 'roadmap', board: 'a&b=c?d#e/f%g', ticket: 'X', wide: false, q: '', me: false, at: '' },
  { repo: '', view: DEFAULT_VIEW, board: '', ticket: '', wide: false, q: '', me: false, at: '' },
  { repo: 'k', view: 'settings', board: '+', ticket: '', wide: false, q: '', me: false, at: '' },
  { repo: 'k', view: 'notes', board: '', ticket: 'T1', wide: false, q: '', me: false, at: '' },
];

test('format then parse round-trips every field', () => {
  for (const r of cases) assert.deepEqual(parse(format(r)), r, format(r));
});

test('a conversation is in the address, on the messages page only', () => {
  const r: Route = { ...cases[0], view: 'messages', at: 'chat/grace-0a1b' };
  assert.deepEqual(parse(format(r)), r);
  assert.equal(format({ ...r, view: 'board' }), format(cases[0]));
  assert.equal(pushes({ ...r, at: '' }, r), true);
  assert.equal(step(r, { repo: 'z' }).at, '');
});

test('the browser percent-encodes the hash itself: still the same route', () => {
  const r = cases[2];
  assert.deepEqual(parse(decodeURI(format(r))), r);
});

test('unknown view, junk and empty hashes fall back to defaults', () => {
  assert.equal(parse('#/k/nonsense').view, DEFAULT_VIEW);
  assert.deepEqual(parse(''), { repo: '', view: DEFAULT_VIEW, board: '', ticket: '', wide: false, q: '', me: false, at: '' });
  assert.deepEqual(parse('#'), { repo: '', view: DEFAULT_VIEW, board: '', ticket: '', wide: false, q: '', me: false, at: '' });
  assert.equal(parse('#/%E0%A4%A/board').repo, '%E0%A4%A'); // malformed escape does not throw
});

test('?repo= from jaira web is the repo until the hash has one', () => {
  assert.equal(parse('', '?repo=jaira-1').repo, 'jaira-1');
  assert.equal(parse('#/other/board', '?repo=jaira-1').repo, 'other');
});

test('stripRepo keeps the rest of the query', () => {
  assert.equal(stripRepo('?repo=a'), '');
  assert.equal(stripRepo('?repo=a&q=state%3Awaiting&x=1'), '?q=state%3Awaiting&x=1');
  assert.equal(stripRepo('?q=a+b'), '?q=a+b');
  assert.equal(stripRepo(''), '');
});

test('only repo, board and view changes push history', () => {
  const a = cases[0];
  assert.equal(pushes(a, { ...a, ticket: 'X', wide: false, q: '', me: false, at: '' }), false);
  assert.equal(pushes(a, { ...a, board: 'b' }), true);
  assert.equal(pushes(a, { ...a, view: 'epics' }), true);
  assert.equal(pushes(a, { ...a, repo: 'z' }), true);
});

test('wide rides with an open ticket only, and opening it does not push history', () => {
  const a = cases[0];
  assert.equal(format({ ...a, ticket: 'T', wide: true }).endsWith('?ticket=T&wide=1'), true);
  assert.equal(format({ ...a, ticket: '', wide: true }), format(a)); // no ticket, no wide
  assert.equal(parse('#/k/board?wide=1').wide, true);
  assert.equal(parse('#/k/board?ticket=T&wide=0').wide, false);
  assert.equal(pushes(a, { ...a, ticket: 'T', wide: true }), false);
});

test('another repo drops the filter, another board keeps it, a q change replaces the entry', () => {
  const a = { ...cases[0], q: 'tag:ui', me: true, at: '' };
  assert.deepEqual([step(a, { repo: 'z' }).q, step(a, { repo: 'z' }).me], ['', false]);
  assert.equal(step(a, { repo: 'z', q: 'x' }).q, 'x');
  assert.equal(step(a, { board: 'b' }).q, 'tag:ui');
  assert.equal(step(a, { repo: a.repo }).me, true);
  assert.equal(pushes(a, { ...a, q: 'other', me: false, at: '' }), false);
});

test('an address without a repository keeps its filter when the first one is picked', () => {
  const pick = (hash: string) => step(parse(hash), { repo: 'a', board: '' });
  const { q, me, ticket } = pick('#/?q=tag:ui&me=1&ticket=T1');
  assert.deepEqual([q, me, ticket], ['tag:ui', true, 'T1']);
  // A named repository that is gone is a change between two.
  assert.deepEqual([pick('#/z?q=tag:ui&me=1').q, pick('#/z?q=tag:ui&me=1').me], ['', false]);
});
