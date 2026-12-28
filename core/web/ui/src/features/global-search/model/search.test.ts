import { test } from 'node:test';
import assert from 'node:assert/strict';
import { byRepo, dialogKey, matching, newest, recent, selected, stepped, type Hit } from './search.ts';

test('an older answer arriving after a newer one is dropped', async () => {
  const got: string[] = [];
  const run = newest<string>((v) => got.push(v));
  let old!: (v: string) => void;
  const first = run(() => new Promise((ok) => (old = ok)));
  await run(async () => 'new');
  old('old');
  await first;
  assert.deepEqual(got, ['new']);
});

test('hits are grouped by repository, two of one name apart', () => {
  const h = (repo: string, id: string) => ({ repo, repo_name: 'app', id }) as Hit;
  assert.deepEqual(byRepo([h('a', '1'), h('b', '2'), h('a', '3')]).map((g) => g.hits.map((x) => x.id)), [['1', '3'], ['2']]);
});

test('an answer is void as soon as the text changes, before the next question goes out', async () => {
  const got: string[] = [];
  const run = newest<string>((v) => got.push(v));
  let late!: (v: string) => void;
  const asked = run(() => new Promise((ok) => (late = ok)));
  run.drop();
  late('for the text before');
  await asked;
  assert.deepEqual(got, []);
});

const press = (key: string, more: object = {}) => ({ key, isComposing: false, ctrlKey: false, metaKey: false, ...more });

test('the keys of the dialog, and the ones it leaves alone', () => {
  assert.equal(dialogKey(press('Enter'), false), 'open');
  assert.equal(dialogKey(press('ArrowDown'), true), 'down');
  assert.equal(dialogKey(press('ArrowUp'), false), 'up');
  assert.equal(dialogKey(press('k', { metaKey: true }), false), 'keep');
  assert.equal(dialogKey(press('k'), false), null);
  // A focused hit's own click wins.
  assert.equal(dialogKey(press('Enter'), true), null);
  // The Enter or arrow that serves an input method.
  for (const key of ['Enter', 'ArrowDown', 'ArrowUp'])
    assert.equal(dialogKey(press(key, { isComposing: true }), false), null);
});

test('recently touched: newest first, unreadable dates last', () => {
  const t = (id: string, updated_at?: unknown) => ({ id, updated_at });
  const list = [t('old', '2026-01-01T00:00:00Z'), t('none'), t('new', '2026-03-01T00:00:00Z'), t('junk', 'x'), t('mid', '2026-02-01T00:00:00Z')];
  assert.deepEqual(recent(list).map((x) => x.id), ['new', 'mid', 'old', 'none', 'junk']);
  assert.deepEqual(recent([]), []);
});

test('commands match anywhere in their text, any case, all for no text', () => {
  const c = [{ text: 'Go to the board' }, { text: 'Settings' }];
  assert.deepEqual(matching(c, '  '), c);
  assert.deepEqual(matching(c, 'BOARD'), [c[0]]);
  assert.deepEqual(matching(c, 'zzz'), []);
});

test('nothing is preselected while the answer is out, and a chosen row stays chosen', () => {
  assert.equal(selected(['c:a'], null, true), null);
  assert.equal(selected(['c:a'], null, false), 'c:a');
  assert.equal(selected(['t:1', 'c:a'], 'c:a', false), 'c:a');
  assert.equal(selected(['t:1', 'c:a'], 'c:a', true), 'c:a');
  assert.equal(selected(['t:1'], 'c:gone', true), null);
  // A chosen row that left selects nothing: Enter must not run another one.
  assert.equal(selected(['t:1'], 'c:gone', false), null);
  assert.equal(selected([], 'c:gone', false), null);
  assert.equal(selected([], null, false), null);
});

test('arrows wrap, and from nothing start at an end', () => {
  const keys = ['a', 'b', 'c'];
  assert.equal(stepped(keys, 'c', 1), 'a');
  assert.equal(stepped(keys, 'a', -1), 'c');
  assert.equal(stepped(keys, null, 1), 'a');
  assert.equal(stepped(keys, null, -1), 'c');
  assert.equal(stepped([], null, 1), null);
});
