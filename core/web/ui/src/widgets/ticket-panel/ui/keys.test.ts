import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

// Svelte throws each_key_duplicate when two rows of a keyed {#each} share a
// key, and the panel then stays on 'Loading…'. A ticket can name one id twice
// (blocked-by: [A, A]), so no list of the panel may be keyed on its data.
test('every keyed {#each} of the panel is keyed on its index', () => {
  const src = readFileSync(new URL('./TicketPanel.svelte', import.meta.url), 'utf8');
  const eachs = [...src.matchAll(/\{#each [^}]*?(?:\s+as\s+[^}]*?),\s*(\w+)\s*\((.*?)\)\}/g)];
  assert.ok(eachs.length > 5, 'found the each blocks');
  for (const [block, idx, key] of eachs) assert.equal(key, idx, `keyed on data: ${block}`);
  assert.equal([...src.matchAll(/\{#each /g)].length, eachs.length, 'an each without an index variable');
});
