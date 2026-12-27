import { test } from 'node:test';
import assert from 'node:assert/strict';
import { keepLane, keepView, recall, toggled } from './view.ts';

const VIEW = 'jaira.board.view', OPEN = 'jaira.board.open:shop';

function storage(held: Record<string, string> = {}) {
  const m = new Map(Object.entries(held));
  return () => ({ getItem: (k: string) => m.get(k) ?? null, setItem: (k: string, v: string) => void m.set(k, v) }) as unknown as Storage;
}

test('a reload finds the view and the open lanes again', () => {
  const s = storage();
  keepView('list', s);
  keepLane('shop', 'todo', true, s);
  keepLane('shop', 'review', true, s);
  keepLane('shop', '', true, s);
  assert.deepEqual(recall('shop', s), { view: 'list', open: ['todo', 'review', ''] });
  keepView('swipe', s);
  keepLane('shop', 'todo', false, s);
  assert.deepEqual(recall('shop', s), { view: 'swipe', open: ['review', ''] });
});

test('choosing a view leaves the lanes another tab kept', () => {
  const s = storage();
  keepLane('shop', 'review', true, s);
  keepView('list', s);
  assert.deepEqual(recall('shop', s), { view: 'list', open: ['review'] });
});

test('two tabs on one storage: each tap changes its own lane only', () => {
  const s = storage({ [OPEN]: '["signoff"]' });
  keepLane('shop', 'todo', true, s); // one tab
  keepLane('shop', 'review', true, s); // the other, which read before that
  assert.deepEqual(recall('shop', s).open, ['signoff', 'todo', 'review']);
  keepLane('shop', 'todo', false, s);
  keepLane('shop', 'review', true, s);
  assert.deepEqual(recall('shop', s).open, ['signoff', 'review']);
});

test('another project shares the view, not the open lanes', () => {
  const s = storage();
  keepView('list', s);
  keepLane('shop', 'todo', true, s);
  assert.deepEqual(recall('docs', s), { view: 'list', open: [] });
});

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
  keepLane('shop', 'todo', true, refused);
  const full = () => ({ setItem: refused }) as unknown as Storage;
  keepView('list', full);
  keepLane('shop', 'todo', true, full);
});

test('a tap opens a lane, the next one folds it', () => {
  assert.deepEqual(toggled(['a'], 'b'), ['a', 'b']);
  assert.deepEqual(toggled(['a', 'b'], 'a'), ['b']);
});
