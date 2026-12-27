<script lang="ts">
  import { untrack } from 'svelte';
  import {
    boardView, columns, cursor, isCursorKey, moveCursor, nextBoard, toggleBand, toggleWiden, type BoardData, type Shown,
  } from '@/entities/board';
  import { setLanes } from '@/entities/lane';
  import { Board } from '@/widgets/board';
  import { canDrag, draggable, endDrag, move, openPicker, overlay, prune } from '@/features/move-ticket';
  import { FilterChips } from '@/features/filter-board';
  import { boardKey, closesPanel } from '@/shared/lib/keys';
  import Hollow from '@/shared/ui/Hollow.svelte';

  // The lanes of the selected board with their cards. The last board stays on
  // screen when a refresh fails or the live stream drops; the notice above
  // says so, and the store refetches by itself when the stream is back.
  let { data, repo, show, filter = '', onquery, onclear, notice = '', ticket = '', onopen, onboard, onaction, onfile, onnew }: {
    data: BoardData;
    repo: string;
    // What the needs-me toggle and the just created ticket let through.
    show: Shown;
    filter?: string;
    onquery: (q: string) => void;
    onclear: () => void; // the filter and needs-me
    notice?: string;
    ticket?: string;
    onopen: (id: string) => void;
    onboard: (name: string) => void;
    onfile: () => void; // File away was pressed on the last lane
    onnew?: () => void; // Create ticket on the empty board; absent where nothing can be written
    onaction: (name: 'filter' | 'people' | 'milestone' | 'tags' | 'needs-me' | 'clear') => void;
  } = $props();

  // Lane colours come from the board's order.
  $effect(() => setLanes($state.snapshot(data.lanes) as typeof data.lanes));

  // The cards as the page shows them: moved ones already in their new lane.
  const shown = $derived(overlay(data, move.pending));

  const cols = $derived(columns(shown, boardView.widen, show));
  const count = $derived(cols.reduce((n, c) => n + c.cards.length, 0));
  const none = $derived(!!(filter || show.needsMe) && count === 0);
  // Nothing at all, filtered out or not.
  const empty = $derived(!data.logbook?.length && Object.values(shown.tickets).every((l) => !l.length));
  // The cards a person can see and move: a filter hides, so it unpicks too.
  const visible = (lanes = cols) =>
    new Set(lanes.flatMap((c) => c.cards).filter((x) => canDrag(x.ticket, x.filed, move.pending)).map((x) => x.ticket.id));

  let board = $state<ReturnType<typeof Board>>();
  // Not the cards of a folded lane: the keys only reach what is on screen.
  const inSight = () => board?.inSight() ?? cols;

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
      : ticket ? prune([ticket], draggable(shown, move.pending)) : prune([cursor.id], visible(inSight()));
    if (ids.length) openPicker(shown.tickets, ids);
  }

  function key(e: KeyboardEvent) {
    // Esc, after the dialog and the panel: the selection, then the filter.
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
    else if (k === 'filter' || k === 'people' || k === 'milestone' || k === 'tags' || k === 'needs-me') onaction(k);
    else if (isCursorKey(k)) {
      const id = moveCursor(inSight(), cursor.id, k);
      if (!id) return;
      cursor.id = id;
      const card = document.querySelector<HTMLElement>(`[data-card="${id}"]:not([inert]) button.title`); // not the crossfade twin
      card?.focus({ preventScroll: true });
      // The whole card, not only its title; the board's scroll padding keeps it clear of the lane header.
      card?.closest('li')?.scrollIntoView({ block: 'nearest', inline: 'nearest' });
    } else return; // Enter is the focused card's own press
    e.preventDefault();
  }
</script>

<!-- A mouse move with no button down means the drag is over, whatever was lost.
     (With a button down it may not: Firefox can send one right after dragstart.) -->
<svelte:window onkeydown={key} onmousemove={(e) => e.buttons || endDrag()} ondrop={endDrag} ondragend={endDrag} />

<div class="page">
{#if notice}<p class="mark notice" role="status">{notice}</p>{/if}
<FilterChips q={filter} needsMe={!!show.needsMe} shown={count} {onquery} onneeds={() => onaction('needs-me')} {onclear} />
{#if move.picked.length}
  <div class="bar">
    <span class="count" role="status">{move.picked.length} picked</span>
    <button class="btn sm" onclick={pick}>Move <span class="kbd" aria-hidden="true">m</span></button>
    <button class="btn ghost sm" onclick={() => (move.picked = [])}>Clear</button>
    <span class="hint">Drag one to move them all</span>
  </div>
{/if}
{#if data.lanes.length === 0}
  <p class="nolanes">No lanes are installed.</p>
{:else}
  <Board bind:this={board} data={shown} {repo} {cols} filter={show.needsMe ? `needs-me ${filter}` : filter} band={boardView.band} selected={ticket} {onopen} {onfile} lead={empty ? blank : none ? nomatch : undefined} />
{/if}
{#snippet blank()}
  <Hollow title="No tickets on this board yet" action={onnew && 'Create ticket'} primary onact={onnew}>
    {onnew ? 'Write the first one here, or describe an epic on the Epics page and an agent writes the tickets from it.' : 'This address only reads. Tickets are created where jaira web runs.'}
  </Hollow>
{/snippet}
{#snippet nomatch()}
  <Hollow title="No ticket matches" action="Clear the filter" onact={onclear}>
    Nothing on this board fits every filter. Search looks through all repositories.
  </Hollow>
{/snippet}
</div>

<style>
  .page { display: flex; flex-direction: column; height: 100%; min-height: 0; }
  .mark { margin: 0 1.25rem 0.5rem; padding: 0.35rem 0.7rem; border-radius: var(--r-in); font-size: 0.85rem; border: 1px solid var(--line); }
  .notice { color: var(--t-orange); }
  .nolanes { padding: 1.25rem; color: var(--text2); }
  .bar { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; padding: 0 20px 8px; }
  .count { font-weight: 600; font-variant-numeric: tabular-nums; }
  .hint { color: var(--text2); font-size: 12px; }
  @media (max-width: 759px) { .bar { padding: 0 12px 8px; } .hint, .bar .kbd { display: none; } }
</style>
