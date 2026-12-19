<script lang="ts">
  import type { Snippet } from 'svelte';
  import { closesPanel } from '@/shared/lib/keys';
  import Icon from '@/shared/ui/Icon.svelte';

  // The right panel. It is open while a ticket id is in the route; what is
  // inside is TicketPanel, which fills `children`.
  let { id, ticket, width, narrow, wide = false, onclose, onresize, onwide, children }: {
    id: string;
    ticket: { handle: string; title: string } | null;
    width: number;
    narrow: boolean;
    // The panel covers the main area (the page hides it).
    wide?: boolean;
    onclose: () => void;
    onresize: (w: number) => void;
    onwide?: () => void;
    children?: Snippet;
  } = $props();

  let dragging = $state(false);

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

<svelte:window onkeydown={(e) => closesPanel(e) && onclose()} />

<aside class="panel" class:narrow class:wide style:width={narrow ? '100%' : wide ? undefined : `${width}px`} aria-label="Ticket {ticket?.handle ?? id}">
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
    <span class="handle">{ticket?.handle ?? id}</span>
    <span class="grow"></span>
    {#if !narrow && onwide}
      <button class="x" onclick={onwide} aria-pressed={wide} aria-label="Wide panel" title={wide ? 'Narrow panel' : 'Wide panel'}>
        <Icon name={wide ? 'narrow' : 'wide'} />
      </button>
    {/if}
    <button class="x" onclick={onclose} aria-label="Close panel" title="Close (Esc)"><Icon name="close" /></button>
  </div>
  <div class="body">
    {#if children}
      {@render children()}
    {:else}
      <h2>{ticket?.title ?? 'Ticket not on this board'}</h2>
    {/if}
  </div>
</aside>

<style>
  .panel {
    position: relative; display: flex; flex-direction: column; flex: none; height: 100%;
    background: var(--panel); border-left: 1px solid var(--line);
  }
  .panel.wide { flex: 1; min-width: 0; }
  .panel.narrow { position: fixed; z-index: 20; inset: 0; border: 0; }
  .grip { position: absolute; left: -3px; top: 0; bottom: 0; width: 6px; cursor: col-resize; z-index: 2; touch-action: none; }
  .grip:hover, .grip.dragging, .grip:focus-visible { background: var(--accent); opacity: 0.5; }
  .bar { display: flex; align-items: center; gap: 0.5rem; padding: 0.9rem 1.25rem 0.4rem; }
  .handle { font-family: var(--mono); font-size: 0.85rem; color: var(--muted); }
  .grow { flex: 1; }
  .x { display: grid; place-items: center; width: 30px; height: 30px; border: 0; border-radius: var(--radius-sm); background: none; color: var(--muted); }
  .x:hover { background: var(--hover); color: var(--text); }
  .body { flex: 1; min-width: 0; overflow-y: auto; padding: 0 1.25rem 1.25rem; }
  .body h2 { font-size: 1.25rem; font-weight: 650; }
</style>
