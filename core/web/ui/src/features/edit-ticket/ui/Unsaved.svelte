<script lang="ts">
  // Text that has no box to sit in: the item or the ticket it was typed for is
  // gone, read only or not loaded. It stays here until discarded.
  import type { Draft } from '../model/drafts';
  import { drafts } from '../model/store.svelte';

  let { list }: { list: Draft[] } = $props();

  const what = (d: Draft) =>
    d.slot.kind === 'field' ? d.slot.name : d.slot.kind === 'new' ? d.slot.name : `${d.slot.section} item '${d.slot.item}' ${d.slot.part}`;
</script>

{#if list.length > 0}
  <section class="unsaved" aria-label="Unsaved text">
    <h3>Unsaved text</h3>
    {#each list as d (d.key)}
      <p class="what">{what(d)}{d.error ? `: ${d.error}` : ''}</p>
      <textarea readonly rows="3" aria-label="Unsaved {what(d)}" value={d.text}></textarea>
      <button onclick={() => drafts.discard(d.repo, d.id, d.key)}>Discard</button>
    {/each}
  </section>
{/if}

<style>
  .unsaved { border: 1px solid var(--waiting); border-radius: var(--radius-sm); padding: 0.5rem 0.6rem; margin-top: 0.75rem; }
  h3 { margin: 0; font-size: 0.85rem; }
  .what { margin: 0.4rem 0 0.2rem; font-size: 0.85rem; color: var(--muted); overflow-wrap: anywhere; }
  textarea { width: 100%; font: inherit; color: inherit; background: var(--well); border: 1px solid var(--line); border-radius: var(--radius-sm); }
  button { border: 1px solid var(--line); border-radius: 4px; background: none; padding: 0.1rem 0.5rem; }
</style>
