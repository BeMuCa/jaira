import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

// Ticket text (title, goal, assignee, tag and milestone names, session focus,
// warnings) reaches the page as text nodes; a title like '<img onerror=...>'
// shows literally. Raw HTML would need {@html}, so none of the board's
// components may carry it.
const files = [
  'entities/ticket/ui/BoardCard.svelte',
  'widgets/board/ui/Board.svelte',
  'widgets/sessions-strip/ui/SessionsStrip.svelte',
  'widgets/header/ui/Header.svelte',
  'pages/board/ui/BoardPage.svelte',
];

for (const f of files) {
  test(`${f} renders ticket text as text`, () => {
    const src = readFileSync(new URL(`../../../${f}`, import.meta.url), 'utf8');
    assert.doesNotMatch(src, /@html|innerHTML|outerHTML/);
  });
}
