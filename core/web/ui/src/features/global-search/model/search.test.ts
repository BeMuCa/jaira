import { test } from 'node:test';
import assert from 'node:assert/strict';
import { byRepo, newest, type Hit } from './search.ts';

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
