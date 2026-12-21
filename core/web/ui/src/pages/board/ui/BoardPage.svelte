<script lang="ts">
  import { untrack } from 'svelte';
  import {
    boardView, columns, cursor, isCursorKey, moveCursor, nextBoard, toggleBand, toggleWiden, type BoardData, type Shown,
  } from '@/entities/board';
  import { setLanes } from '@/entities/lane';
  import { Board } from '@/widgets/board';
  import type { Draft } from '@/features/create-ticket';
  import { boardKey, closesPanel } from '@/shared/lib/keys';

  // The lanes of the selected board with their cards. The last board stays on
  // screen when a refresh fails or the live stream drops, with a mark saying
  // so; the store refetches by itself when the stream is back.
  let { data, repo, show, filter = '', stale = '', notice = '', ticket = '', onopen, onboard, onaction, oncreated }: {
    data: BoardData;
    repo: string;
    // What the needs-me toggle and the just created ticket let through.
    show: Shown;
    filter?: string;
    stale?: string;
    notice?: string;
    ticket?: string;
    onopen: (id: string) => void;
    onboard: (name: string) => void;
    onaction: (name: 'new' | 'filter' | 'people' | 'milestone' | 'tags' | 'needs-me' | 'clear') => void;
    oncreated: (d: Draft) => void;
  } = $props();

  // Lane colours come from the board's order.
  $effect(() => setLanes($state.snapshot(data.lanes) as typeof data.lanes));

  const cols = $derived(columns(data, boardView.widen, show));
  const none = $derived(!!(filter || show.needsMe) && cols.every((c) => c.cards.length === 0));

  function key(e: KeyboardEvent) {
    // Esc, after the dialog, the title box and the panel: the filter.
    if (closesPanel(e) && !ticket && filter) {
      e.preventDefault();
      return onaction('clear');
    }
    const k = boardKey(e);
    if (k === 'widen') toggleWiden();
    else if (k === 'band') toggleBand();
    else if (ticket) return; // an open ticket's panel owns the keys: b is its first blocker
    else if (k === 'board') onboard(untrack(() => nextBoard(data.boards, data.board)));
    else if (k === 'new' || k === 'filter' || k === 'people' || k === 'milestone' || k === 'tags' || k === 'needs-me') onaction(k);
    else if (isCursorKey(k)) {
      const id = moveCursor(cols, cursor.id, k);
      if (!id) return;
      cursor.id = id;
      const card = document.querySelector<HTMLElement>(`[data-card="${id}"] button.title`);
      card?.focus({ preventScroll: true });
      card?.scrollIntoView({ block: 'nearest', inline: 'nearest' });
    } else return; // Enter is the focused card's own press
    e.preventDefault();
  }
</script>

<svelte:window onkeydown={key} />

<div class="page">
{#if notice}<p class="mark notice" role="status">{notice}</p>{/if}
{#if stale}
  <p class="mark stale" role="alert">Showing the last board that loaded. Updates are paused: {stale}</p>
{/if}
{#if none}<p class="mark" role="status">No ticket matches.</p>{/if}
{#if data.lanes.length === 0}
  <p class="empty">No lanes are installed.</p>
{:else}
  <Board {data} {repo} {show} widen={boardView.widen} band={boardView.band} selected={ticket} {onopen} {oncreated} />
{/if}
</div>

<style>
  .page { display: flex; flex-direction: column; height: 100%; min-height: 0; }
  .mark { margin: 0 1.25rem 0.5rem; padding: 0.35rem 0.7rem; border-radius: var(--radius-sm); font-size: 0.85rem; border: 1px solid var(--line); }
  .stale { color: var(--error); border-color: currentColor; }
  .notice { color: var(--waiting); }
  .empty { padding: 1.25rem; color: var(--muted); }
</style>
