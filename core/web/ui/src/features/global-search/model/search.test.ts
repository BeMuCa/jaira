import { test } from 'node:test';
import assert from 'node:assert/strict';
import { byRepo, dialogKey, newest, type Hit } from './search.ts';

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
