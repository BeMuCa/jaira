import { test } from 'node:test';
import assert from 'node:assert/strict';
import { keepOpen, keepView, recall, toggled } from './view.ts';

function storage(held: Record<string, string> = {}) {
  const m = new Map(Object.entries(held));
  return () => ({ getItem: (k: string) => m.get(k) ?? null, setItem: (k: string, v: string) => void m.set(k, v) }) as unknown as Storage;
}

test('a reload finds the view and the open lanes again', () => {
  const s = storage();
  keepView('list', s);
  keepOpen('shop', ['todo', 'review', ''], s);
  assert.deepEqual(recall('shop', s), { view: 'list', open: ['todo', 'review', ''] });
  keepView('swipe', s);
  keepOpen('shop', ['todo'], s);
  assert.deepEqual(recall('shop', s), { view: 'swipe', open: ['todo'] });
});

test('choosing a view leaves the lanes another tab kept', () => {
  const s = storage();
  keepOpen('shop', ['review'], s);
  keepView('list', s);
  assert.deepEqual(recall('shop', s), { view: 'list', open: ['review'] });
});

test('another project shares the view, not the open lanes', () => {
  const s = storage();
  keepView('list', s);
  keepOpen('shop', ['todo'], s);
  assert.deepEqual(recall('docs', s), { view: 'list', open: [] });
});

const VIEW = 'jaira.board.view', OPEN = 'jaira.board.open:shop';
for (const [name, held, want] of [
  ['nothing', {}, { view: 'swipe', open: [] }],
  ['a view nobody knows', { [VIEW]: 'grid' }, { view: 'swipe', open: [] }],
  ['no JSON', { [VIEW]: 'list', [OPEN]: '[todo' }, { view: 'list', open: [] }],
  ['no list', { [VIEW]: 'list', [OPEN]: '{"todo":true}' }, { view: 'list', open: [] }],
  ['null', { [VIEW]: 'list', [OPEN]: 'null' }, { view: 'list', open: [] }],
  ['a list of other things too', { [VIEW]: 'list', [OPEN]: '[1,"todo",null]' }, { view: 'list', open: ['todo'] }],
] as const) {
  test(`a storage holding ${name} is no error`, () => assert.deepEqual(recall('shop', storage(held)), want));
}

test('a storage the browser refuses is no error', () => {
  const refused = () => { throw new DOMException('denied', 'SecurityError'); };
  assert.deepEqual(recall('shop', refused), { view: 'swipe', open: [] });
  keepView('list', refused);
  keepOpen('shop', [], refused);
  const full = () => ({ setItem: refused }) as unknown as Storage;
  keepView('list', full);
  keepOpen('shop', [], full);
});

test('a tap opens a lane, the next one folds it', () => {
  assert.deepEqual(toggled(['a'], 'b'), ['a', 'b']);
  assert.deepEqual(toggled(['a', 'b'], 'a'), ['b']);
});
