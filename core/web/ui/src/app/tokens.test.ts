import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readdirSync, readFileSync } from 'node:fs';

const src = new URL('..', import.meta.url);

// A name nobody defines paints nothing and fails no build: an old name left
// behind by a merged branch is caught here.
test('every var(--name) without a fallback used under src is defined there', () => {
  const files = (readdirSync(src, { recursive: true }) as string[]).filter((f) => /\.(css|svelte|ts)$/.test(f) && !f.endsWith('.test.ts'));
  const all = files.map((f) => [f, readFileSync(new URL(f, src), 'utf8')] as const);
  const defined = new Set(all.flatMap(([, s]) => [...s.matchAll(/(--[\w-]+)['"]?\s*[:=]|@property\s+(--[\w-]+)/g)].map((m) => m[1] ?? m[2])));
  const missing = all.flatMap(([f, s]) => [...s.matchAll(/var\(\s*(--[\w-]+)\s*\)/g)].filter((m) => !defined.has(m[1])).map((m) => `${f}: ${m[1]}`));
  assert.deepEqual(missing, []);
});
