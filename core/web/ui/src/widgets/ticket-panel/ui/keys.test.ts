import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

// Svelte throws each_key_duplicate when two rows of a keyed {#each} share a
// key, and the panel then stays on 'Loading…'. A ticket can name one id twice
// (blocked-by: [A, A]), so no list of the panel may be keyed on its data.
const FILES = ['TicketPanel', 'Overview', 'Review', 'Notes', 'Links', 'Foot'];
test('no {#each} of the panel is keyed on ticket data', () => {
  const eachs = FILES.flatMap((f) => [...readFileSync(new URL(`./${f}.svelte`, import.meta.url), 'utf8').matchAll(/\{#each [^}]*\}/g)])
    .map(([b]) => b);
  assert.ok(eachs.length > 5, 'found the each blocks');
  for (const block of eachs) assert.doesNotMatch(block, /\)\}$/, `keyed: ${block}`);
});
