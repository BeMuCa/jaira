<script lang="ts">
  import { choices } from '../model/choice';

  // boards are the names of the repository's; board is the one chosen, '' for all.
  let { boards, board, onpick }: { boards: string[]; board: string; onpick: (board: string) => void } = $props();

  const offered = $derived(choices(boards));
</script>

{#if offered.length > 0}
  <select class="field" aria-label="Board" value={board} onchange={(e) => onpick(e.currentTarget.value)}>
    {#each offered as c (c.value)}<option value={c.value}>{c.label}</option>{/each}
  </select>
{/if}

<style>
  select { max-width: 12rem; }
  @media (max-width: 759px) { select { min-height: 44px; } }
</style>
