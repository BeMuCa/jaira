import { test } from 'node:test';
import assert from 'node:assert/strict';
import { asks, readOnly, signsOff, takes, whereOf, type Action } from './places.ts';
import table from './places.json' with { type: 'json' };

const on = { 'on-ref-only': false, filed_away: '', 'behind-ref': false, handle: 'ABC123', status: 'todo', panel: { unknown_lane: false, lanes: [{ id: 'todo', kind: 'work' }, { id: 'done', kind: 'terminal' }, { id: 'blocked', kind: 'parking' }] } };
const places = {
  board: on,
  ref: { ...on, 'on-ref-only': true },
  behind: { ...on, 'behind-ref': true },
  logbook: { ...on, filed_away: '/r/.jaira/logbook/a-1/x.md' },
  archive: { ...on, filed_away: '/r/.jaira/archive/x.md' },
  'unknown-lane': { ...on, status: 'elsewhere', panel: { unknown_lane: true } },
};

test('each place says so and offers only what the API takes there', () => {
  const yes: Record<string, Action[]> = {
    board: ['fields', 'assignee', 'items', 'add-item', 'note', 'tags', 'claim', 'reject', 'delete', 'move'],
    ref: ['fields', 'assignee', 'items', 'add-item', 'note', 'tags', 'claim', 'reject', 'archive', 'delete', 'move'],
    behind: ['fields', 'assignee', 'items', 'add-item', 'note', 'tags', 'claim', 'reject', 'archive', 'delete', 'move'],
    logbook: ['restore'],
    archive: ['restore'],
    'unknown-lane': ['note', 'claim', 'reject', 'archive', 'delete'],
  };
  const all: Action[] = ['fields', 'assignee', 'items', 'add-item', 'tags', 'restore', 'move'];
  for (const [name, t] of Object.entries(places)) {
    assert.equal(whereOf(t), name);
    for (const a of yes[name]) assert.equal(takes(t, a), true, `${a} on ${name}`);
    for (const a of all.filter((a) => !yes[name].includes(a))) assert.equal(takes(t, a), false, `${a} on ${name}`);
    assert.equal(readOnly(t) === '', name === 'board', name);
  }
  for (const where of [places.ref, places.behind]) {
    assert.match(readOnly(where), /changes go to the/);
    assert.doesNotMatch(readOnly(where), /jaira pull|[Rr]ead only/);
    // An unknown lane is read only wherever the ticket lies.
    assert.equal(whereOf({ ...where, panel: { unknown_lane: true } }), 'unknown-lane');
  }
});

test('Accept, Give back and the answer field stand only where a move is taken', () => {
  assert.deepEqual(Object.keys(places), Object.keys(table));
  for (const [where, t] of Object.entries(places)) {
    const movable = (table as Record<string, string[]>)[where].includes('move');
    const signoff = { ...t, question: 'q', panel: { ...t.panel, accept_to: 'done', waiting: 'sign-off' } };
    const asked = { ...signoff, panel: { ...signoff.panel, waiting: 'answer' } };
    assert.equal(signsOff(signoff), movable, `${where}: sign-off`);
    assert.equal(asks(asked), movable, `${where}: answer`);
    assert.equal(asks(signoff), false, `${where}: a sign-off asks no answer`);
    assert.equal(asks({ ...asked, question: ' ' }), false, `${where}: no question`);
  }
});

test('a question left on a finished ticket is not open, on a parked one it is', () => {
  const asked = { ...on, question: 'q', panel: { ...on.panel, accept_to: '', waiting: '' } };
  assert.equal(asks(asked), true);
  assert.equal(asks({ ...asked, status: 'done' }), false, 'done');
  assert.equal(asks({ ...asked, status: 'blocked' }), true, 'blocked');
});
