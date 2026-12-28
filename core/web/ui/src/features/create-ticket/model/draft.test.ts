import { test } from 'node:test';
import assert from 'node:assert/strict';
import { dropDraft, fresh, keepDraft, readDraft } from './draft.ts';

const memory = () => {
  const m = new Map<string, string>();
  const s = { getItem: (k: string) => m.get(k) ?? null, setItem: (k: string, v: string) => void m.set(k, v) };
  return { m, store: () => s };
};
const typed = () => ({ ...fresh('ada'), title: 'Grüße "quoted"', goal: ' ', context: 'one\n\ntwo\r\nthree', dod: 'x'.repeat(100_000), tags: ['web'], epic: 'login' });

test('what was typed comes back, for its repository alone, under the same number', () => {
  const { store } = memory();
  const d = typed();
  keepDraft('one', d, 'ada', store);
  assert.deepEqual(readDraft('one', 'ada', ['web'], store), d);
  assert.equal(readDraft('two', 'ada', ['web'], store).title, '');
  keepDraft('two', { ...d, title: 'other' }, 'ada', store);
  assert.equal(readDraft('one', 'ada', ['web'], store).title, d.title);
  assert.deepEqual(readDraft('one', 'ada', [], store).tags, []);
});

test('a ticket made, or a form emptied, keeps nothing', () => {
  for (const end of [
    (store: ReturnType<typeof memory>['store']) => dropDraft('one', store),
    (store: ReturnType<typeof memory>['store']) => keepDraft('one', fresh('ada'), 'ada', store),
  ]) {
    const { store } = memory();
    const d = typed();
    keepDraft('one', d, 'ada', store);
    end(store);
    const next = readDraft('one', 'ada', ['web'], store);
    assert.equal(next.title, '');
    assert.notEqual(next.id, d.id);
  }
  // An assignee taken out is something typed.
  const { store } = memory();
  keepDraft('one', { ...fresh('ada'), assignee: '' }, 'ada', store);
  assert.equal(readDraft('one', 'ada', [], store).assignee, '');
});

test('unreadable content and a storage that throws give a fresh form', () => {
  const good = typed();
  for (const raw of ['', 'null', '{', '[]', '"x"', '5', '{}', JSON.stringify({ ...good, title: 1 }), JSON.stringify({ ...good, tags: 'web' }), JSON.stringify({ ...good, id: 'short' })]) {
    const { m, store } = memory();
    m.set('jaira.new-ticket:one', raw);
    const d = readDraft('one', 'ada', ['web'], store);
    assert.deepEqual({ ...d, id: '' }, { ...fresh('ada'), id: '' }, raw);
  }
  const refused = () => {
    throw new Error('refused');
  };
  assert.equal(readDraft('one', 'ada', [], refused).assignee, 'ada');
  keepDraft('one', good, 'ada', refused);
  dropDraft('one', refused);
  // Full: what fitted last stays, under the same number.
  const { store } = memory();
  keepDraft('one', good, 'ada', store);
  keepDraft('one', { ...good, title: 'longer' }, 'ada', () => ({ getItem: store().getItem, setItem: refused }));
  assert.equal(readDraft('one', 'ada', ['web'], store).id, good.id);
});
