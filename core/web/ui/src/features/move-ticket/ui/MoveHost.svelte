<script lang="ts">
  // The lane picker and the refusal dialog of a move. App draws this beside
  // every page, so the panel's Move works on Epics and Roadmap too.
  import { untrack } from 'svelte';
  import type { BoardData } from '@/entities/board';
  import { handleOf } from '@/entities/ticket';
  import { say } from '@/shared/lib/toast.svelte';
  import { move, moveTo, scope } from '../model/move.svelte';
  import { answered, movedText, overlay, settled, there } from '../model/moves';
  import { lanesOf } from '../model/select';
  import LanePicker from './LanePicker.svelte';
  import MoveDialog from './MoveDialog.svelte';

  let { data, repo, hold, refresh }: {
    data: BoardData;
    repo: string;
    hold: (on: boolean) => void;
    refresh: () => void;
  } = $props();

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

  // What the picker would move, so a press never moves a card out of sight.
  const movingName = (ids: string[]) => {
    if (ids.length > 1) return `${ids.length} cards`;
    const t = Object.values(shown.tickets).flat().find((t) => t.id === ids[0]);
    return t ? `${t.handle} ${t.title}` : handleOf(ids[0] ?? '');
  };
  // Where the cards are now, not where they were when m was pressed: the marks
  // and the words follow the server. What is sent names the noted lanes.
  const known = $derived(overlay(data, answered(move.pending)));
  const at = $derived(move.picking ? lanesOf(known.tickets, Object.keys(move.picking)) : {});
  const here = $derived.by(() => {
    const lanes = Object.keys(move.picking ?? {}).map((id) => at[id]);
    return new Set(lanes).size === 1 ? (lanes[0] ?? '') : '';
  });
</script>

{#if move.picking}
  <LanePicker
    what={movingName(Object.keys(move.picking))}
    lanes={data.lanes}
    current={at[Object.keys(move.picking)[0]] ?? ''}
    {here}
    onpick={(to) => {
      const from = move.picking ?? {};
      const now = at;
      move.picking = null;
      // Picking the lane the cards are in moves nothing, and says so.
      const ids = Object.keys(from);
      if (ids.length && ids.every((id) => there(from, now, to, id))) {
        const lane = data.lanes.find((l) => l.id === to)?.name ?? to;
        say(movedText(ids.map((id) => ({ id, moved: false })), lane, handleOf));
      } else void moveTo(shown, from, to);
    }}
    onclose={() => (move.picking = null)}
  />
{/if}
{#if move.dialogs[0]}
  {#key move.dialogs[0]}<MoveDialog d={move.dialogs[0]} lanes={data.lanes} now={lanesOf(known.tickets, move.dialogs[0].results.map((r) => r.id))} />{/key}
{/if}
