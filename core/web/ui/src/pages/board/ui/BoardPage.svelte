<script lang="ts">
  import { untrack } from 'svelte';
  import { nextBoard, boardView, toggleBand, toggleWiden, type BoardData } from '@/entities/board';
  import { setLanes } from '@/entities/lane';
  import { Board } from '@/widgets/board';
  import { draggable, endDrag, LanePicker, move, MoveDialog, moveTo, overlay, prune, scope, settled } from '@/features/move-ticket';
  import { boardKey, keyTaken } from '@/shared/lib/keys';

  // The lanes of the selected board with their cards. The last board stays on
  // screen when a refresh fails or the live stream drops, with a mark saying
  // so; the store refetches by itself when the stream is back.
  let { data, repo, hold, refresh, stale = '', notice = '', ticket = '', onopen, onboard }: {
    data: BoardData;
    repo: string;
    hold: (on: boolean) => void;
    refresh: () => void;
    stale?: string;
    notice?: string;
    ticket?: string;
    onopen: (id: string) => void;
    onboard: (name: string) => void;
  } = $props();

  // Lane colours come from the board's order.
  $effect(() => setLanes($state.snapshot(data.lanes) as typeof data.lanes));

  // The cards as the page shows them: moved ones already in their new lane.
  const shown = $derived(overlay(data, move.pending));

  $effect.pre(() => {
    const next = { repo, board: data.board, hold, refresh };
    untrack(() => scope(next));
  });
  // Each new board answer settles the overlay.
  $effect(() => {
    const d = data;
    untrack(() => (move.pending = settled(move.pending, d)));
  });
  // A picked card a refresh or filter took off the board is no longer picked.
  $effect(() => {
    const on = draggable(shown, move.pending);
    untrack(() => {
      const kept = prune(move.picked, on);
      if (kept.length !== move.picked.length) move.picked = kept;
    });
  });
  // A drag whose card left the page never says dragend.
  $effect(() => endDrag);

  // m moves the picked cards, else the open ticket, else the focused card. With
  // the panel open the focus may still be on the card j or k stepped away from.
  function pick(e: KeyboardEvent) {
    const focused = (e.target as Element | null)?.closest?.('li[data-id]')?.getAttribute('data-id');
    const on = draggable(shown, move.pending);
    const ids = prune(move.picked.length ? move.picked : [ticket || (focused ?? '')], on);
    if (ids.length) move.picking = ids;
  }

  const laneOf = (id: string) => Object.keys(shown.tickets).find((l) => shown.tickets[l].some((t) => t.id === id)) ?? '';

  function key(e: KeyboardEvent) {
    if (e.key === 'Escape' && !keyTaken(e) && !ticket && move.picked.length) {
      move.picked = [];
      e.preventDefault();
      return;
    }
    const k = boardKey(e);
    if (k === 'board' && ticket) return; // an open ticket's panel owns b: its first blocker
    if (k === 'move') pick(e);
    else if (k === 'widen') toggleWiden();
    else if (k === 'band') toggleBand();
    else if (k === 'board') onboard(untrack(() => nextBoard(data.boards, data.board)));
    else return;
    e.preventDefault();
  }
</script>

<!-- A mouse move with no button down means the drag is over, whatever was lost.
     (With a button down it may not: Firefox can send one right after dragstart.) -->
<svelte:window onkeydown={key} onmousemove={(e) => e.buttons || endDrag()} ondrop={endDrag} ondragend={endDrag} />

<div class="page">
{#if notice}<p class="mark notice" role="status">{notice}</p>{/if}
{#if stale}
  <p class="mark stale" role="alert">Showing the last board that loaded. Updates are paused: {stale}</p>
{/if}
{#if data.lanes.length === 0}
  <p class="empty">No lanes are installed.</p>
{:else}
  <Board data={shown} widen={boardView.widen} band={boardView.band} selected={ticket} {onopen} />
{/if}
{#if move.picking}
  <LanePicker
    lanes={data.lanes}
    current={laneOf(move.picking[0])}
    onpick={(to) => {
      const ids = move.picking ?? [];
      move.picking = null;
      void moveTo(shown, ids, to);
    }}
    onclose={() => (move.picking = null)}
  />
{/if}
{#if move.dialogs[0]}
  {#key move.dialogs[0]}<MoveDialog d={move.dialogs[0]} />{/key}
{/if}
</div>

<style>
  .page { display: flex; flex-direction: column; height: 100%; min-height: 0; }
  .mark { margin: 0 1.25rem 0.5rem; padding: 0.35rem 0.7rem; border-radius: var(--radius-sm); font-size: 0.85rem; border: 1px solid var(--line); }
  .stale { color: var(--error); border-color: currentColor; }
  .notice { color: var(--waiting); }
  .empty { padding: 1.25rem; color: var(--muted); }
</style>
