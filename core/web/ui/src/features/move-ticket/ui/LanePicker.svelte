<script lang="ts">
  import type { BoardLane } from '@/entities/board';

  // The keyboard's drag (TUI m): the lanes of the board, the current one
  // preselected, arrows or j/k and Enter; Escape closes.
  let { lanes, current, onpick, onclose }: {
    lanes: BoardLane[];
    current: string;
    onpick: (id: string) => void;
    onclose: () => void;
  } = $props();

  let dlg = $state<HTMLDialogElement>();

  $effect(() => {
    if (!dlg || dlg.open) return;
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
<dialog bind:this={dlg} {onclose} onkeydown={key} aria-label="Move to lane">
  <h2>Move to lane</h2>
  {#each lanes.filter((l) => !l.unknown) as l (l.id)}
    <button aria-current={l.id === current ? 'true' : undefined} onclick={() => onpick(l.id)}>{l.name}</button>
  {/each}
</dialog>

<style>
  dialog {
    width: min(18rem, calc(100vw - 2rem)); max-height: calc(100vh - 2rem); padding: 1rem 1.1rem; overflow: auto;
    color: var(--text); background: var(--panel); border: 1px solid var(--line); border-radius: 10px; box-shadow: var(--shadow);
  }
  dialog::backdrop { background: rgb(0 0 0 / 0.4); }
  h2 { margin: 0 0 0.5rem; }
  button { display: block; width: 100%; text-align: left; background: none; border: 0; border-radius: 6px; padding: 0.3rem 0.6rem; }
  button:hover, button:focus-visible { background: var(--hover); }
  button[aria-current] { font-weight: 700; }
</style>
