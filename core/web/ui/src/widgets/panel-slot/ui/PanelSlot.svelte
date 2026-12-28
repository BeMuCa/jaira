<script lang="ts">
  import type { Snippet } from 'svelte';
  import { closesPanel, panelKey } from '@/shared/lib/keys';
  import Icon from '@/shared/ui/Icon.svelte';

  // The right panel. It is open while a ticket id is in the route; what is
  // inside is TicketPanel, which fills `children` with a scrolling part and a
  // fixed foot.
  let { id, ticket, lane, tint, width, narrow, wide, onclose, onresize, onwide, onstep, children }: {
    id: string;
    ticket: { id?: string; handle: string; title: string } | null;
    // The lane the badge names, and the colour of its kind.
    lane: string;
    tint: '' | 'blue' | 'orange' | 'green' | 'red';
    width: number;
    narrow: boolean;
    // The panel covers the main area (the page hides it).
    wide: boolean;
    onclose: () => void;
    onresize: (w: number) => void;
    onwide: () => void;
    // j and k: the next or previous ticket of this one's lane.
    onstep: (dir: 1 | -1) => void;
    children: Snippet;
  } = $props();

  let dragging = $state(false);
  let copied = $state(false);
  // Another ticket starts uncopied.
  $effect(() => {
    void id;
    copied = false;
  });

  async function copy() {
    if (!ticket?.id) return;
    try {
      await navigator.clipboard.writeText(ticket.id);
      copied = true;
      setTimeout(() => (copied = false), 1500);
    } catch {
      copied = false; // no clipboard on a plain-http page: the id stays selectable
    }
  }

  function keys(e: KeyboardEvent) {
    if (closesPanel(e)) {
      // preventDefault: this press closed the panel and neither clears the selection nor the filter.
      e.preventDefault();
      onclose();
      return;
    }
    if (panelKey(e) === 'y' && ticket) {
      e.preventDefault();
      void copy();
    }
  }

  function down(e: PointerEvent) {
    (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
    dragging = true;
  }
  function move(e: PointerEvent) {
    if (dragging) onresize(innerWidth - e.clientX); // the panel hugs the right edge
  }
  function key(e: KeyboardEvent) {
    const step = e.shiftKey ? 96 : 24;
    if (e.key === 'ArrowLeft') onresize(width + step);
    else if (e.key === 'ArrowRight') onresize(width - step);
    else return;
    e.preventDefault();
  }
</script>

<svelte:window onkeydown={keys} />

<aside class="panel" data-ticket-panel class:narrow class:wide style:width={narrow ? '100%' : wide ? undefined : `${width}px`} aria-label="Ticket {ticket?.handle ?? id}">
  {#if !narrow && !wide}
    <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
    <!-- A focusable separator is the ARIA pattern for a resizable split. -->
    <div
      class="grip" class:dragging role="separator" aria-orientation="vertical" tabindex="0"
      aria-label="Resize panel" aria-valuenow={width}
      onpointerdown={down} onpointermove={move} onpointerup={() => (dragging = false)}
      onpointercancel={() => (dragging = false)} onkeydown={key}
    ></div>
  {/if}
  <div class="bar">
    <button class="btn ghost sm id" onclick={copy} title="Copy the id (y)" disabled={!ticket?.id}>
      <span class="handle">{ticket?.handle ?? id}</span><Icon name={copied ? 'check' : 'copy'} />
    </button>
    <span class="said" role="status">{copied ? 'copied' : ''}</span>
    {#if lane}<span class="badge {tint}">{lane}</span>{/if}
    <span class="grow"></span>
    <button class="btn ghost ico sm" onclick={() => onstep(-1)} aria-label="Previous ticket in the lane" title="Previous (k)"><Icon name="up" /></button>
    <button class="btn ghost ico sm" onclick={() => onstep(1)} aria-label="Next ticket in the lane" title="Next (j)"><Icon name="down" /></button>
    {#if !narrow}
      <button class="btn ghost ico sm" onclick={onwide} aria-pressed={wide} aria-label="Wide panel" title={wide ? 'Narrow panel' : 'Wide panel'}>
        <Icon name={wide ? 'narrow' : 'wide'} />
      </button>
    {/if}
    <button class="btn ghost ico sm" onclick={onclose} aria-label="Close panel" title="Close (Esc)"><Icon name="close" /></button>
  </div>
  {@render children()}
</aside>

<style>
  .panel {
    position: relative; display: flex; flex-direction: column; flex: none; height: 100%; min-width: 0;
    background: var(--surface); border-left: 1px solid var(--line);
  }
  .panel.wide { flex: 1; }
  .panel.narrow { position: fixed; z-index: 20; inset: 0; border: 0; }
  .grip { position: absolute; left: -3px; top: 0; bottom: 0; width: 6px; cursor: col-resize; z-index: 4; touch-action: none; }
  .grip:hover, .grip.dragging, .grip:focus-visible { background: var(--accent); opacity: 0.5; }
  .bar { display: flex; align-items: center; gap: 4px; height: 56px; padding: 0 12px 0 20px; flex: none; min-width: 0; }
  .id { margin-left: -10px; gap: 6px; }
  .handle { font-family: var(--mono); font-size: 0.85rem; }
  .said { font-size: 12px; color: var(--ok-t); }
  .badge { min-width: 0; flex: 0 1 auto; overflow: hidden; text-overflow: ellipsis; display: block; line-height: 20px; }
  .grow { flex: 1; }
  @media (max-width: 759px) {
    .bar { padding: 0 8px 0 16px; gap: 0; }
    .bar .btn { min-width: 44px; height: 44px; }
  }
</style>
