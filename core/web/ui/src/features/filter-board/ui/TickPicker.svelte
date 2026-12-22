<script lang="ts">
  import { slots } from '@/entities/board';
  import type { Row } from '../model/rows';

  // The terminal board's ticking picker: space ticks, enter applies, x clears,
  // Esc leaves the filter as it was. It opens with what the filter holds.
  let { title, own, rows, picked, onapply, onclose }: {
    title: string;
    own: string; // the key that opened it, which also closes it
    rows: Row[];
    picked: string[]; // lower-cased, as splitTerm reads them
    onapply: (values: string[]) => void;
    onclose: () => void;
  } = $props();

  // svelte-ignore state_referenced_locally
  const ticked = $state(Object.fromEntries(rows.map((r) => [r.value, picked.includes(r.value.toLowerCase())])));
  let list: HTMLElement;

  const open = (dlg: HTMLDialogElement) => {
    dlg.showModal();
    list.querySelector('input')?.focus();
  };
  const apply = () => onapply(rows.filter((r) => ticked[r.value]).map((r) => r.value));

  function key(e: KeyboardEvent) {
    if (e.ctrlKey || e.metaKey || e.altKey) return;
    const boxes = [...list.querySelectorAll('input')];
    const at = boxes.indexOf(document.activeElement as HTMLInputElement);
    const to = e.key === 'j' || e.key === 'ArrowDown' ? at + 1 : e.key === 'k' || e.key === 'ArrowUp' ? at - 1 : null;
    if (to !== null) boxes[(to + boxes.length) % boxes.length]?.focus();
    else if (e.key === 'Enter') {
      if ((e.target as Element).closest('button')) return; // the button's own press
      apply();
    } else if (e.key === 'x') onapply([]);
    else if (e.key === own || e.key === 'q') onclose();
    else return;
    e.preventDefault();
  }
</script>

<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<dialog use:open onclose={onclose} onkeydown={key} aria-label={title}>
  <h2>{title}</h2>
  <ul bind:this={list}>
    {#each rows as r (r.value)}
      {@const colour = slots([r.colour])[0]}
      <li>
        <label>
          <input type="checkbox" bind:checked={ticked[r.value]} />
          {#if colour}<span class="dot" style:--d={colour.dark} style:--l={colour.light}></span>{/if}
          <span class="name">{r.value}</span>
          <span class="n">{r.count}</span>
        </label>
      </li>
    {:else}
      <li class="none">Nothing to pick on this board.</li>
    {/each}
  </ul>
  <p class="hint">space ticks · enter applies · x clears · esc leaves</p>
  <div class="actions">
    <button onclick={apply}>Apply</button>
    <button onclick={() => onapply([])}>Clear</button>
    <button onclick={onclose}>Cancel</button>
  </div>
</dialog>

<style>
  dialog { width: min(24rem, 92vw); max-height: 80vh; padding: 1rem; border: 1px solid var(--line); border-radius: 10px; background: var(--panel); color: var(--text); box-shadow: var(--shadow); }
  dialog::backdrop { background: #0006; }
  ul { list-style: none; margin: 0; padding: 0; max-height: 50vh; overflow-y: auto; }
  label { display: flex; align-items: center; gap: 0.5rem; padding: 0.25rem 0.35rem; border-radius: var(--radius-sm); cursor: pointer; }
  label:hover, label:focus-within { background: var(--hover); }
  .dot { width: 10px; height: 10px; border-radius: 50%; background: var(--d); flex: none; }
  :global([data-theme='light']) .dot { background: var(--l); }
  .name { flex: 1; overflow-wrap: anywhere; }
  .n, .hint, .none { color: var(--muted); font-size: 0.8rem; }
  .actions { display: flex; gap: 0.5rem; }
  button { padding: 0.3rem 0.8rem; border: 1px solid var(--line); border-radius: var(--radius-sm); background: var(--panel); }
</style>
