<script lang="ts">
  // The milestones a [+] may connect: the server leaves out the bubble itself,
  // what already comes after the same predecessor and what would close a loop.
  let { where, choices, error = '', onpick, oncancel }: {
    where: string;
    choices: { id: string; label: string }[];
    error?: string;
    onpick: (id: string) => void;
    oncancel: () => void;
  } = $props();
</script>

<h2>Connect a milestone</h2>
<p class="hint">It goes {where}.</p>
{#if choices.length === 0}
  <p class="hint">No milestone can be connected here.</p>
{:else}
  <ul>
    {#each choices as c (c.id)}
      <li><button class="btn choice" onclick={() => onpick(c.id)}>{c.label}</button></li>
    {/each}
  </ul>
{/if}
{#if error}<p class="error" role="alert">{error}</p>{/if}
<div class="actions"><button class="btn" onclick={oncancel}>Cancel</button></div>

<style>
  h2 { margin: 0 0 6px; }
  .hint { margin: 0 0 10px; color: var(--text2); font-size: 12px; }
  ul { list-style: none; margin: 0 0 12px; padding: 2px; display: grid; gap: 4px; max-height: 50vh; overflow: auto; }
  .choice { width: 100%; height: auto; min-height: 32px; justify-content: flex-start; text-align: left; white-space: normal; overflow-wrap: anywhere; }
  .error { color: var(--err-t); overflow-wrap: anywhere; }
  .actions { display: flex; justify-content: flex-end; }
</style>
