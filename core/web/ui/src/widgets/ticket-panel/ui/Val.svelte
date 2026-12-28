<script lang="ts">
  // A declared field's value, or who still owes it; `from` adds the lanes that
  // declare it.
  import type { PanelData } from '@/entities/ticket';

  let { p, field, value, from = false }: { p: PanelData; field: string; value: string; from?: boolean } = $props();

  const src = $derived((p.sources[field] ?? []).join('/'));
</script>

{#if value.trim()}
  {#if from && src}<span class="muted">({src})</span>{/if}
  <span class="text">{value}</span>
{:else}<span class="muted">owed by {p.owed[field] ?? ''}</span>{/if}

<style>
  .muted { color: var(--text2); }
  .text { white-space: pre-wrap; overflow-wrap: anywhere; }
</style>
