import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';

// The page does everything for a ticket with no file in the checkout, so no
// text of it sends the person to a terminal for one.
test("no text of the page names 'jaira pull'", () => {
  const src = join(import.meta.dirname, '../../..');
  const files = readdirSync(src, { recursive: true, encoding: 'utf8' }).filter((f) => /\.(ts|svelte)$/.test(f) && !f.endsWith('.test.ts'));
  assert.ok(files.length > 50, `${files.length} files`);
  assert.deepEqual(files.filter((f) => readFileSync(join(src, f), 'utf8').includes('jaira pull')), []);
});
