<script lang="ts">
  import { parts } from '@/shared/lib/marks';

  // text with the filter's words marked, drawn as text, never as markup.
  let { text, words }: { text: string; words: string[] } = $props();
</script>

{#each parts(text, words) as p, i}{#if i % 2}<mark>{p}</mark>{:else}{p}{/if}{/each}

<style>
  mark { background: color-mix(in srgb, var(--t-orange) 35%, transparent); color: inherit; border-radius: 2px; }
</style>
