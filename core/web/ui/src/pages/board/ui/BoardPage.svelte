<script lang="ts">
  import { untrack } from 'svelte';
  import {
    boardView, columns, cursor, isCursorKey, moveCursor, nextBoard, toggleBand, toggleWiden, type BoardData, type Shown,
  } from '@/entities/board';
  import { setLanes } from '@/entities/lane';
  import { Board } from '@/widgets/board';
  import { canDrag, draggable, endDrag, LanePicker, lanesOf, move, MoveDialog, moveTo, overlay, prune, scope, settled } from '@/features/move-ticket';
  import type { Draft } from '@/features/create-ticket';
  import { boardKey, closesPanel } from '@/shared/lib/keys';

  // The lanes of the selected board with their cards. The last board stays on
  // screen when a refresh fails or the live stream drops, with a mark saying
  // so; the store refetches by itself when the stream is back.
  let { data, repo, hold, refresh, show, filter = '', stale = '', notice = '', ticket = '', onopen, onboard, onaction, oncreated }: {
    data: BoardData;
    repo: string;
    hold: (on: boolean) => void;
    refresh: () => void;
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
  const cols = $derived(columns(shown, boardView.widen, show));
  const none = $derived(!!(filter || show.needsMe) && cols.every((c) => c.cards.length === 0));
  // The cards a person can see and move: a filter hides, so it unpicks too.
  const visible = () =>
    new Set(cols.flatMap((c) => c.cards).filter((x) => canDrag(x.ticket, x.filed, move.pending)).map((x) => x.ticket.id));

  // A picked card a refresh or filter took off the board is no longer picked.
  $effect(() => {
    const on = visible();
    untrack(() => {
      const kept = prune(move.picked, on);
      if (kept.length !== move.picked.length) move.picked = kept;
    });
  });
  // A drag whose card left the page never says dragend.
  $effect(() => endDrag);

  // m moves the picked cards, else the open ticket, else the current card (the
  // keyboard cursor). The open ticket is in sight in its panel, filtered or not.
  function pick() {
    const ids = move.picked.length
      ? move.picked // pruned above
      : ticket ? prune([ticket], draggable(shown, move.pending)) : prune([cursor.id], visible());
    if (ids.length) move.picking = lanesOf(shown.tickets, ids);
  }

  // What the picker would move, so m never moves a card out of sight.
  const movingName = (ids: string[]) => {
    if (ids.length > 1) return `${ids.length} cards`;
    const t = Object.values(shown.tickets).flat().find((t) => t.id === ids[0]);
    return t ? `${t.handle} ${t.title}` : '';
  };

  function key(e: KeyboardEvent) {
    // Esc, after the dialog, the title box and the panel: the selection, then the filter.
    if (closesPanel(e) && !ticket && (move.picked.length || filter)) {
      e.preventDefault();
      if (move.picked.length) move.picked = [];
      else onaction('clear');
      return;
    }
    const k = boardKey(e);
    if (k === 'widen') toggleWiden();
    else if (k === 'move') pick();
    else if (k === 'band') toggleBand();
    else if (ticket) return; // an open ticket's panel owns the keys: b is its first blocker
    else if (k === 'board') onboard(untrack(() => nextBoard(data.boards, data.board)));
    else if (k === 'new' || k === 'filter' || k === 'people' || k === 'milestone' || k === 'tags' || k === 'needs-me') onaction(k);
    else if (isCursorKey(k)) {
      const id = moveCursor(cols, cursor.id, k);
      if (!id) return;
      cursor.id = id;
      const card = document.querySelector<HTMLElement>(`[data-card="${id}"]:not([inert]) button.title`); // not the crossfade twin
      card?.focus({ preventScroll: true });
      card?.scrollIntoView({ block: 'nearest', inline: 'nearest' });
    } else return; // Enter is the focused card's own press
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
{#if none}<p class="mark" role="status">No ticket matches.</p>{/if}
{#if data.lanes.length === 0}
  <p class="empty">No lanes are installed.</p>
{:else}
  <Board data={shown} {repo} {cols} band={boardView.band} selected={ticket} {onopen} {oncreated} />
{/if}
{#if move.picking}
  <LanePicker
    what={movingName(Object.keys(move.picking))}
    lanes={data.lanes}
    current={Object.values(move.picking)[0]}
    onpick={(to) => {
      const from = move.picking ?? {};
      move.picking = null;
      void moveTo(shown, from, to);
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
