<script lang="ts">
  import { closeBeside } from '@/shared/lib/beside';
  import type { BoardLane } from '@/entities/board';
  import { laneColour, laneIcon } from '@/entities/lane';
  import Icon from '@/shared/ui/Icon.svelte';

  // The keyboard's drag (TUI m): the lanes of the board, the current one
  // preselected, arrows or j/k and Enter; Escape closes.
  let { what, lanes, current, here, onpick, onclose }: {
    what: string;
    lanes: BoardLane[];
    current: string;
    // The lane that holds every picked card, '' when they differ.
    here: string;
    onpick: (id: string) => void;
    onclose: () => void;
  } = $props();

  let dlg = $state<HTMLDialogElement>();

  $effect(() => {
    if (!dlg) return;
    dlg.showModal();
    (dlg.querySelector<HTMLElement>('[aria-current]') ?? dlg.querySelector('button'))?.focus();
  });

  function key(e: KeyboardEvent) {
    const step = e.key === 'ArrowDown' || e.key === 'j' ? 1 : e.key === 'ArrowUp' || e.key === 'k' ? -1 : 0;
    if (!step || !dlg) return;
    e.preventDefault();
    const all = [...dlg.querySelectorAll('button')];
    all[(all.indexOf(document.activeElement as HTMLButtonElement) + step + all.length) % all.length]?.focus();
  }
</script>

<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<dialog class="modal" use:closeBeside bind:this={dlg} {onclose} onkeydown={key} aria-label="Move to lane" aria-describedby="move-what">
  <h2 id="move-what">Move {what}</h2>
  {#each lanes.filter((l) => !l.unknown) as l (l.id)}
    <button aria-current={l.id === current ? 'true' : undefined} onclick={() => onpick(l.id)}>
      <span class="icon" style:color={laneColour(l.id)}><Icon name={laneIcon(l)} /></span>
      <span class="name">{l.name}</span>
      {#if l.id === here}<span class="note" aria-hidden="true">it is here</span>{/if}
    </button>
  {/each}
</dialog>

<style>
  dialog { width: min(22rem, calc(100vw - 2rem)); padding: 20px; overflow-wrap: anywhere; }
  h2 { margin: 0 0 12px; }
  button { display: flex; align-items: center; gap: 10px; width: 100%; min-height: 32px; padding: 6px 8px; text-align: left; background: none; border: 0; border-radius: var(--r-in); }
  button:hover, button:focus-visible { background: var(--hover); }
  button[aria-current] { font-weight: 700; }
  .icon { display: flex; flex: none; }
  .name { flex: 1; min-width: 0; }
  .note { flex: none; color: var(--text2); font-size: 12px; font-weight: 400; }
  @media (max-width: 759px) { button { min-height: 44px; } }
</style>
