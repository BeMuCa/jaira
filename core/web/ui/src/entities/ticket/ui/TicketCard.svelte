<script lang="ts">
  import { age, date } from '@/shared/lib';
  import Icon from '@/shared/ui/Icon.svelte';
  import type { Ticket } from '../model/types';
  import { placeLabel, badgeLane, fate } from '../model/place';
  import { shortAssignee } from '../model/assignee';
  import { handleOf } from '../model/handle';
  import { LaneBadge } from '@/entities/lane';

  // One ticket on the Epics page, one line where it fits: the title is cut,
  // the marks stay. What the line has no room for is in the row's tooltip and
  // in text for a screen reader.
  let { ticket, draggable = false, ondragstart, onopen, onremove, removeLabel = 'Remove' }: {
    ticket: Ticket;
    draggable?: boolean;
    ondragstart?: (e: DragEvent) => void;
    onopen?: (id: string) => void;
    // Set, the row carries a button that takes the ticket out of where it
    // is listed: a tap does what a drag does, where there is no drag.
    onremove?: () => void;
    // What the button says to a screen reader.
    removeLabel?: string;
  } = $props();

  const how = $derived(fate(ticket));
  const place = $derived(ticket.place && ticket.place !== 'board' ? placeLabel(ticket.place) : '');
  // The row's mark is the short word; the tooltip has the whole one.
  const MARKS: Record<string, string> = { ref: 'only on ref', logbook: 'logbook', archive: 'archive' };
  const more = $derived(
    [
      `lane ${badgeLane(ticket)}`,
      ticket.board && `board ${ticket.board}`,
      ticket.assignee && `assignee ${ticket.assignee}`,
      ticket.short_path && `${ticket.short_path}, not checked: ${ticket.not_checked?.join(', ')}`,
      place,
      how === 'left' && 'left unfinished',
      how === 'rejected' && `rejected: ${ticket.rejected}${ticket.rejected_why ? ` – ${ticket.rejected_why}` : ''}`,
      ticket.created_at && `created ${date(ticket.created_at)}`,
      ticket.updated_at && `untouched ${age(ticket.updated_at)}`,
      !ticket.direct && `counted through ${ticket.via ? handleOf(ticket.via) : 'follows/parent'}: take that one out to remove this`,
    ].filter(Boolean) as string[],
  );
  // A button of the row does its own thing, not the row's.
  const own = (e: Event, act: () => void) => {
    e.stopPropagation();
    act();
  };
</script>

<!-- The whole row opens on a click, and Enter on the title button bubbles here.
     The button takes no pointer: Firefox starts no drag from one. -->
<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
<li
  class="mini"
  class:done={how === 'done'}
  class:left={how === 'left'}
  class:rejected={how === 'rejected'}
  class:indirect={!ticket.direct}
  title={[ticket.title, ...more].join('\n')}
  onclick={() => onopen?.(ticket.id)}
  {draggable}
  {ondragstart}
>
  <span class="handle">{ticket.handle}</span>
  <button class="title">{ticket.title}</button>
  <span class="sr">{more.join(', ')}</span>
  {#if !ticket.direct}
    <!-- It has no line in the epic to take out: the member it hangs off has. -->
    {#if ticket.via}
      <button class="mark via" title="Counted through {handleOf(ticket.via)}: open it" onclick={(e) => own(e, () => onopen?.(ticket.via!))}>via {handleOf(ticket.via)}</button>
    {:else}
      <span class="mark">via follows/parent</span>
    {/if}
  {/if}
  {#if place}<span class="mark" class:where={how === 'rejected' || how === 'left'}>{MARKS[ticket.place] ?? place}</span>{/if}
  {#if ticket.short_path}<span class="mark warn">{ticket.short_path}</span>{/if}
  {#if how === 'left'}<span class="mark">unfinished</span>{/if}
  {#if how === 'rejected'}<span class="mark bad">rejected</span>{/if}
  {#if ticket.assignee}<span class="who">{shortAssignee(ticket.assignee)}</span>{/if}
  <span class="lane" class:off={place !== '' && ticket.place !== 'ref'}><LaneBadge lane={badgeLane(ticket)} /></span>
  {#if onremove}
    <button class="btn ghost ico sm" aria-label={removeLabel} title={removeLabel} onclick={(e) => own(e, onremove)}><Icon name="close" size={14} /></button>
  {/if}
</li>

<style>
  .mini {
    position: relative; display: flex; flex-wrap: wrap; align-items: center; gap: 6px 10px; min-width: 0; min-height: 40px; padding: 6px 10px; list-style: none;
    border-radius: var(--r-el); background: var(--surface); box-shadow: 0 0 0 1px var(--line); cursor: pointer; user-select: none;
  }
  .mini:hover { box-shadow: 0 0 0 1px var(--line), var(--sh-low); }
  .mini[draggable='true'] { cursor: grab; }
  .mini:has(.title:focus-visible) { outline: 2px solid var(--accent); outline-offset: 1px; }
  .handle { flex: none; font-family: var(--mono); font-size: 12px; color: var(--text2); }
  .title { all: unset; pointer-events: none; flex: 1 1 3rem; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .mark, .who { white-space: nowrap; font-size: 12px; color: var(--text2); }
  .mark { flex: none; }
  /* Title and name give way, then the row takes a second line. The lane pill
     never shrinks: any share of a shortage, however small, cuts letters. */
  .who { flex: 1 1 3rem; max-width: max-content; overflow: hidden; text-overflow: ellipsis; }
  .lane { flex: none; max-width: min(12rem, 100%); display: inline-flex; }
  /* Alone on a second line, the button still stands at the right. */
  .btn.ico { margin-left: auto; }
  .via { padding: 0; border: 0; background: none; text-decoration: underline; cursor: pointer; }
  .warn { color: var(--t-orange); }
  .bad { color: var(--err-t); }
  .done .title { text-decoration: line-through; color: var(--text2); }
  .left { opacity: 0.6; }
  .rejected { border-left: 3px solid var(--err); }
  .indirect { box-shadow: none; border: 1px dashed var(--line2); }
  .sr { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); }
  @media (max-width: 759px) {
    .mini { gap: 6px; padding: 6px 8px; }
    /* A row off the board keeps its title: the marks say where it went. */
    .who, .where, .lane.off { display: none; }
    .btn.ico { min-width: 44px; height: 44px; margin: -6px -8px -6px auto; }
  }
  @media (forced-colors: active) { .mini { outline: 1px solid transparent; } }
</style>
