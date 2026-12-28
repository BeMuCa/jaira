<script lang="ts">
  import * as NativeSelect from '@/shared/ui/native-select';
  import { choices } from '../model/choice';

  // boards are the names of the project's; board is the one chosen, '' for all.
  let { boards, board = $bindable(), class: classes = '' }: { boards: string[]; board: string; class?: string } = $props();

  const offered = $derived(choices(boards));
</script>

{#if offered.length > 0}
  <NativeSelect.Root bind:value={board} aria-label="Board" class={classes}>
    {#each offered as c (c.value)}<NativeSelect.Option value={c.value}>{c.label}</NativeSelect.Option>{/each}
  </NativeSelect.Root>
{/if}
