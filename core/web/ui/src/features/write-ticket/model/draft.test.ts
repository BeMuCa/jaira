import test from 'node:test';
import assert from 'node:assert/strict';
import { draftFrom, keeper, keptAs, newDraft, offeredOnly } from './draft.ts';

const ticket = { title: 'T', goal: 'g', context: 'two\nlines', dod: ['a', ''], tags: ['web'], assignee: 'ada' };

test('what was typed comes back after a reload, under the same number', () => {
  assert.deepEqual(draftFrom(keptAs({ id: '1', ticket })!, '2'), { id: '1', ticket });
  for (const part of [{ title: 'x' }, { goal: 'x' }, { context: 'x' }, { dod: ['', 'x'] }, { tags: ['x'] }, { assignee: 'x' }]) {
    const d = { id: '1', ticket: { ...newDraft('1').ticket, ...part } };
    assert.deepEqual(draftFrom(keptAs(d)!, '2'), d);
  }
});

test('an empty form is not kept', () => {
  assert.equal(keptAs(newDraft('1')), undefined);
  assert.equal(keptAs({ id: '1', ticket: { ...newDraft('1').ticket, title: ' ', dod: ['', ' '] } }), undefined);
});

test('what cannot be read is a new draft', () => {
  const whole = { id: '1', ticket };
  const broken = [null, '', 'x', 'null', '[]', '{}', { ticket }, { ...whole, ticket: null }, ...['title', 'goal', 'context', 'dod', 'tags', 'assignee'].map((f) => ({ ...whole, ticket: { ...ticket, [f]: 1 } })), { ...whole, ticket: { ...ticket, dod: [] } }];
  for (const kept of broken) assert.deepEqual(draftFrom(typeof kept === 'object' && kept !== null ? JSON.stringify(kept) : kept, '2'), newDraft('2'));
});

test('a tag or a person the board lost since is not sent unseen', () => {
  const form = { tags: ['web'], people: ['ada'], lane: 'backlog' };
  assert.deepEqual(offeredOnly(ticket, form), ticket);
  assert.deepEqual(offeredOnly({ ...ticket, tags: ['web', 'gone'], assignee: 'bob' }, form), { ...ticket, assignee: '' });
});

test('no tab loses what was typed in another', () => {
  const kept = new Map<string, string>();
  const store = { getItem: (k: string) => kept.get(k) ?? null, setItem: (k: string, v: string) => void kept.set(k, v), removeItem: (k: string) => void kept.delete(k) };
  const tab = () => {
    const k = keeper('new', () => store);
    let draft = draftFrom(k.news()?.kept ?? null, 'fresh');
    // What the form does when it is looked at, then with every change of it.
    const look = () => { const n = k.news(); if (n) draft = draftFrom(n.kept, 'fresh'); k.keep(draft); return draft; };
    return { look, type: (d: typeof draft) => { draft = d; k.keep(d); } };
  };
  const a = tab();
  const b = tab();
  const typed = { id: '1', ticket };
  a.type(typed);
  assert.deepEqual(b.look(), typed); // empty before
  assert.deepEqual(tab().look(), typed); // a reload
  const more = { id: '1', ticket: { ...ticket, goal: 'more' } };
  b.type(more);
  assert.deepEqual(a.look(), more); // an older copy before
  a.type(newDraft('2')); // sent
  assert.deepEqual(b.look(), newDraft('fresh'));
  assert.equal(kept.size, 0);
});

test('a browser that stores nothing leaves the form alone', () => {
  const k = keeper('new', () => { throw new Error('no storage'); });
  k.keep({ id: '1', ticket });
  assert.equal(k.news(), undefined);
});
