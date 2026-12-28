<script lang="ts">
  import { tick } from 'svelte';
  import { conditions } from '@/shared/lib/filterterm';
  import Icon from '@/shared/ui/Icon.svelte';

  // What the board is filtered by, one removable chip per condition.
  let { q, needsMe, shown, onquery, onneeds, onclear }: {
    q: string;
    needsMe: boolean;
    shown: number;
    onquery: (q: string) => void;
    onneeds: () => void;
    onclear: () => void;
  } = $props();

  const chips = $derived([
    ...(needsMe ? [{ id: 'needs-me', text: 'Needs me', drop: onneeds }] : []),
    // Keyed by what conditions() keeps apart: two chips may read the same.
    ...conditions(q).map((c) => ({ id: c.id, text: c.key ? `${c.key}: ${c.value}` : c.value, drop: () => onquery(c.without) })),
  ]);

  let row = $state<HTMLElement>();

  // The focus goes to the chip that moved up, else to Clear all.
  async function remove(i: number) {
    chips[i].drop();
    await tick();
    (row?.querySelectorAll<HTMLElement>('.chip button')[i] ?? row?.querySelector<HTMLElement>('.clear'))?.focus();
  }
</script>

{#if chips.length}
  <div class="chips" bind:this={row}>
    {#each chips as c, i (c.id)}
      <span class="chip"><span class="text">{c.text}</span><button aria-label="Remove filter {c.text}" onclick={() => remove(i)}><Icon name="close" size={12} /></button></span>
    {/each}
    <button class="btn ghost sm clear" onclick={onclear}>Clear all</button>
    <span class="shown" role="status">{shown} shown</span>
  </div>
{/if}

<style>
  .chips { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; padding: 0 20px 8px; }
  .chip { max-width: 100%; }
  .text { min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .shown { color: var(--text2); font-size: 12px; font-variant-numeric: tabular-nums; }
  @media (max-width: 759px) { .chips { padding: 0 12px 8px; gap: 12px 8px; } }
</style>
