<script lang="ts">
  // What of a ticket could not be queued for the remote, until dismissed.
  import { dismissUnqueued, unqueuedOf } from '../model/store.svelte';

  let { repo, id }: { repo: string; id: string } = $props();
</script>

{#each unqueuedOf(repo, id) as [milestone, message] (milestone)}
  <div class="warning" role="status">
    {message} <button onclick={() => dismissUnqueued(repo, id, milestone)}>Dismiss</button>
  </div>
{/each}

<style>
  .warning { margin: 0.75rem 0 0; color: var(--error); font-size: 0.9rem; overflow-wrap: anywhere; }
  button { margin-bottom: 0.4rem; background: none; border: 1px solid var(--line); border-radius: 4px; padding: 0.2rem 0.6rem; }
</style>
