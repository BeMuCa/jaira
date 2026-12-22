<script lang="ts">
  import { untrack } from 'svelte';
  import { nextBoard, boardView, toggleBand, toggleWiden, type BoardData } from '@/entities/board';
  import { setLanes } from '@/entities/lane';
  import { Board } from '@/widgets/board';
  import { boardKey } from '@/shared/lib/keys';

  // The lanes of the selected board with their cards. The last board stays on
  // screen when a refresh fails or the live stream drops, with a mark saying
  // so; the store refetches by itself when the stream is back.
  let { data, stale = '', notice = '', ticket = '', onopen, onboard }: {
    data: BoardData;
    stale?: string;
    notice?: string;
    ticket?: string;
    onopen: (id: string) => void;
    onboard: (name: string) => void;
  } = $props();

  // Lane colours come from the board's order.
  $effect(() => setLanes($state.snapshot(data.lanes) as typeof data.lanes));

  function key(e: KeyboardEvent) {
    const k = boardKey(e);
    if (k === 'board' && ticket) return; // an open ticket's panel owns b: its first blocker
    if (k === 'widen') toggleWiden();
    else if (k === 'band') toggleBand();
    else if (k === 'board') onboard(untrack(() => nextBoard(data.boards, data.board)));
    else return;
    e.preventDefault();
  }
</script>

<svelte:window onkeydown={key} />

<div class="page">
{#if notice}<p class="mark notice" role="status">{notice}</p>{/if}
{#if stale}
  <p class="mark stale" role="alert">Showing the last board that loaded. Updates are paused: {stale}</p>
{/if}
{#if data.lanes.length === 0}
  <p class="empty">No lanes are installed.</p>
{:else}
  <Board {data} widen={boardView.widen} band={boardView.band} selected={ticket} {onopen} />
{/if}
</div>

<style>
  .page { display: flex; flex-direction: column; height: 100%; min-height: 0; }
  .mark { margin: 0 1.25rem 0.5rem; padding: 0.35rem 0.7rem; border-radius: var(--radius-sm); font-size: 0.85rem; border: 1px solid var(--line); }
  .stale { color: var(--error); border-color: currentColor; }
  .notice { color: var(--waiting); }
  .empty { padding: 1.25rem; color: var(--muted); }
</style>
