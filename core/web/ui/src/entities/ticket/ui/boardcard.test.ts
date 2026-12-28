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
  'widgets/agents-menu/ui/AgentsMenu.svelte',
  'features/filter-board/ui/FiltersMenu.svelte',
  'features/filter-board/ui/FilterChips.svelte',
  'widgets/board/ui/Flow.svelte',
  'features/move-ticket/model/drag.ts',
  'widgets/header/ui/Header.svelte',
  'pages/board/ui/BoardPage.svelte',
];

for (const f of files) {
  test(`${f} renders ticket text as text`, () => {
    const src = readFileSync(new URL(`../../../${f}`, import.meta.url), 'utf8');
    assert.doesNotMatch(src, /@html|innerHTML|outerHTML/);
  });
}
