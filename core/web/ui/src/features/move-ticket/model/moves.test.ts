import { test } from 'node:test';
import assert from 'node:assert/strict';
import { neededFields, merge, overlay, ready, retries, settled, worthTelling, type MoveResult, movedText, split, there, answered, reread, rereads } from './moves.ts';

const t = (id: string, status: string, at = '2026-01-01T10:00:00Z') => ({ id, handle: id, title: id, status, updated_at: at });
const board = (...ts: ReturnType<typeof t>[]) => ({
  tickets: Object.fromEntries(['todo', 'human', 'done'].map((l) => [l, ts.filter((x) => x.status === l)])),
});
const refused = (id: string, needs: string[], force = true): MoveResult => ({
  id, moved: false, refusal: { refused: [{ code: 'c', message: 'm' }], force_allowed: force, needs },
});

test('overlay puts a pending card on top of its target lane and leaves the data alone', () => {
  const d = board(t('a', 'todo'), t('b', 'done'));
  const o = overlay(d, { a: { to: 'done', seen: 0 } });
  assert.deepEqual(o.tickets.done.map((x) => x.id), ['a', 'b']);
  assert.deepEqual(o.tickets.todo, []);
  assert.deepEqual(d.tickets.todo.map((x) => x.id), ['a']);
  assert.equal(overlay(d, { gone: { to: 'done', seen: 0 } }).tickets.done.length, 1);
});

test('answered: what the page says of a lane counts no move still out', () => {
  const d = board(t('a', 'todo'), t('b', 'todo'));
  const o = overlay(d, answered({ a: { to: 'done', seen: 0 }, b: { to: 'done', at: '2026-01-01T10:00:05Z', seen: 0 } }));
  assert.deepEqual(o.tickets.todo.map((x) => x.id), ['a']);
  assert.deepEqual(o.tickets.done.map((x) => x.id), ['b']);
});

test('settled: an older board answer keeps the overlay, the move or a later write drops it', () => {
  const at = '2026-01-01T10:00:05Z';
  const p = { a: { to: 'done', at, seen: 0 } };
  assert.ok(settled(p, board(t('a', 'todo'))).a, 'older answer: no jump back');
  assert.ok(settled(p, board(t('a', 'todo', at))).a, 'same second, old lane');
  assert.equal(settled(p, board(t('a', 'done', at))).a, undefined);
  assert.equal(settled(p, board(t('a', 'human', '2026-01-01T10:00:06Z'))).a, undefined);
  assert.equal(settled(p, board()).a, undefined, 'no longer on the board');
  // a write by someone else in the same second: the second answer since the move is fresh
  const once = settled(p, board(t('a', 'human', at)));
  assert.equal(settled(once, board(t('a', 'human', at))).a, undefined);
  // still in flight: nothing settles it
  assert.ok(settled({ a: { to: 'done', seen: 0 } }, board(t('a', 'done', '2027-01-01T00:00:00Z'))).a);
});

test('retries: each ticket gets only the fields it was ever asked for', () => {
  const asked: Record<string, string[]> = {};
  const values = { note: ' open ', question: 'why?' };
  const groups = retries([refused('a', ['note'], false), refused('b', []), refused('c', ['question'])], asked, values, false);
  assert.deepEqual(groups, [
    { ids: ['a'], body: { note: 'open', force: false } },
    { ids: ['b'], body: { force: false } },
    { ids: ['c'], body: { question: 'why?', force: false } },
  ]);
  // a is refused again by a gate that no longer names the note: the force still carries it
  assert.deepEqual(retries([refused('a', [])], asked, values, true), [{ ids: ['a'], body: { note: 'open', force: true } }]);
});

test('force takes only the refusals that allow it; errors and moved tickets are never retried', () => {
  const rs = [refused('a', ['note'], false), refused('b', []), { id: 'c', moved: true }, { id: 'd', moved: false, error: 'gone' }];
  assert.deepEqual(retries(rs, {}, {}, true), [{ ids: ['b'], body: { force: true } }]);
});

test('needed fields and blank values', () => {
  const rs = [refused('a', ['note']), refused('b', ['question'])];
  assert.deepEqual(neededFields(rs, { a: ['what'] }), ['what', 'note', 'question']);
  for (const blank of [undefined, '', '  \n\t '])
    assert.equal(ready(['note'], { note: blank as string }), false);
  assert.equal(ready(['note'], { note: 'x' }), true);
  assert.equal(ready([], {}), true);
});

// Every answer a Retry or Force can get for one ticket: does the field with its
// text stay, and Retry and Force. Only "moved meanwhile" and 404 drop them.
// A request refused as a whole and a broken-off answer carry no result, so they
// never reach merge(): move.e2e.ts covers those.
test('an answer to a retry drops the typed text only when the ticket moved or is gone', () => {
  const old = refused('a', ['note']);
  const error = (status?: number, more: Partial<MoveResult> = {}): MoveResult => ({ id: 'a', moved: false, status, error: `e${status}`, ...more });
  const again = (force: boolean): MoveResult => ({ ...refused('a', ['question'], force), status: 409, error: 'refused' });
  // [answer, what it is, field and text, Retry, Force]
  const table: [MoveResult, string, boolean, boolean, boolean][] = [
    [error(400), 'the typed text is rejected, or from names two lanes', true, true, true],
    [error(409), 'file older than its ref, outcome not yours, ambiguous id', true, true, true],
    [error(409, { elsewhere: true }), 'moved meanwhile', false, false, false],
    [error(404), 'no such ticket', false, false, false],
    [error(500), 'the write failed', true, true, true],
    [error(502), 'any other status', true, true, true],
    [error(undefined), 'no status at all', true, true, true],
    [again(true), 'refused again', true, true, true],
    [again(false), 'refused again, and this refusal takes no force', true, true, false],
    [{ id: 'a', moved: true }, 'moved', false, false, false],
    [{ id: 'a', moved: false, unchanged: true }, 'already there', false, false, false],
  ];
  for (const [now, name, field, retry, force] of table) {
    // Twice: a second bad answer must not lose what the first one kept.
    for (const got of [merge(old, now), merge(merge(old, now), now)]) {
      const shown = got.refusal ? [got] : [];
      assert.equal(neededFields(shown, { a: ['note'] }).includes('note'), field, `${name}: field`);
      assert.equal(shown.length > 0, retry, `${name}: Retry`);
      assert.equal(!!got.refusal?.force_allowed, force, `${name}: Force`);
    }
    // A kept refusal says what rejected the retry, beside its old reasons.
    const kept = field && !now.refusal;
    assert.equal(merge(old, now).rejected, kept ? now.error : undefined, `${name}: message`);
    if (kept) assert.equal(merge(old, now).refusal, old.refusal, name);
  }
  assert.equal(merge(error(400), error(409)).refusal, undefined);
});

test('worthTelling', () => {
  assert.equal(worthTelling([{ id: 'a', moved: true }, { id: 'b', moved: false, unchanged: true }]), false);
  assert.equal(worthTelling([refused('a', [])]), true);
  assert.equal(worthTelling([{ id: 'a', moved: false, error: 'x' }]), true);
  assert.equal(worthTelling([{ id: 'a', moved: true, trim_error: 'x' }]), true);
  assert.equal(worthTelling([{ id: 'a', moved: true }], 'push failed'), true);
});

test('a move that could not be queued is worth telling', () => {
  assert.equal(worthTelling([{ id: 'T1', moved: true }]), false);
  assert.equal(worthTelling([{ id: 'T1', moved: true, not_queued: 'held here' }]), true);
});

test('what a move that needs no dialog says', () => {
  const r = (id: string, moved: boolean) => ({ id, moved });
  const name = (id: string) => `H-${id}`;
  assert.equal(movedText([r('1', true)], 'Todo', name), 'H-1 moved to Todo');
  assert.equal(movedText([r('1', true), r('2', true)], 'Todo', name), '2 tickets moved to Todo');
  assert.equal(movedText([r('1', false)], 'Todo', name), 'H-1 is already in Todo');
  assert.equal(movedText([r('1', false), r('2', false)], 'Todo', name), '2 tickets are already in Todo');
  assert.equal(movedText([r('1', false), r('2', true)], 'Todo', name), 'H-2 moved to Todo');
  // Never "moved" for what failed or was refused.
  assert.equal(movedText([{ id: '1', moved: false, error: 'x' }, { id: '2', moved: false, refusal: { refused: [], needs: [], force_allowed: false } }], 'Todo', name), '');
  assert.equal(movedText([], 'Todo', name), '');
});

test('a move leaves out the cards that may not go, not the ones already there', () => {
  // [lane when noted, lane on the board now, may move, what a move to done does]
  const cases: [string, string, string | undefined, boolean, 'going' | 'left' | 'there'][] = [
    ['still elsewhere', 'todo', 'todo', true, 'going'],
    ['still in the target', 'done', 'done', true, 'there'],
    ['in the target, read-only now', 'done', 'done', false, 'there'],
    ['left the target meanwhile: sent, the server names its lane', 'done', 'todo', true, 'going'],
    ['reached the target meanwhile: sent, the server names its lane', 'todo', 'done', true, 'going'],
    ['moved between two other lanes', 'todo', 'human', true, 'going'],
    ['gone from the board', 'todo', undefined, false, 'left'],
    ['gone, noted in the target', 'done', undefined, false, 'left'],
    ['left the target and a move of it is out', 'done', 'todo', false, 'left'],
  ];
  for (const [name, noted, now, free, want] of cases) {
    const got = split({ a: noted }, now === undefined ? {} : { a: now }, 'done', new Set(free ? ['a'] : []));
    assert.deepEqual(got, { going: want === 'going' ? ['a'] : [], left: want === 'left' ? ['a'] : [] }, name);
    assert.equal(there({ a: noted }, now === undefined ? {} : { a: now }, 'done', 'a'), want === 'there', name);
  }
});

test('the version is read again after a 409 that a newer read gets past', () => {
  const r = (id: string, more: object) => ({ id, moved: false, status: 409, ...more });
  const results = [r('a', {}), r('b', { elsewhere: true }), r('c', { refusal: { refused: [], force_allowed: true, needs: [] } }), r('d', { status: 404 }), { id: 'e', moved: true }];
  assert.deepEqual(rereads(results), ['a']);
});

test('a re-read that finds another version takes the override of a kept refusal', () => {
  const kept = refused('a', ['note']);
  const forcible = (r: MoveResult) => r.refusal!.force_allowed;
  assert.equal(forcible(reread(kept, 'v1', 'v2')), false);
  assert.equal(forcible(reread(kept, undefined, 'v2')), false, 'a current file that went old');
  assert.equal(forcible(reread(kept, 'v1', undefined)), false, 'an old file that is current again');
  assert.equal(forcible(reread(kept, 'v1', 'v1')), true);
  assert.equal(forcible(reread(kept)), true, 'a card with a current file');
  const plain: MoveResult = { id: 'a', moved: false, error: 'e' };
  assert.equal(reread(plain, 'v1', 'v2'), plain);
});
