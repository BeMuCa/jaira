<script lang="ts">
  import Modal from './Modal.svelte';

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

<Modal label="Connect a milestone" onclose={oncancel}>
  <h2>Connect a milestone</h2>
  <p class="hint">It goes {where}.</p>
  {#if choices.length === 0}
    <p class="hint">No milestone can be connected here.</p>
  {:else}
    <ul>
      {#each choices as c (c.id)}
        <li><button onclick={() => onpick(c.id)}>{c.label}</button></li>
      {/each}
    </ul>
  {/if}
  {#if error}<p class="error" role="alert">{error}</p>{/if}
  <div class="actions"><button onclick={oncancel}>Cancel</button></div>
</Modal>

<style>
  h2 { margin: 0 0 0.4rem; }
  .hint { margin: 0 0 0.6rem; color: var(--muted); font-size: 0.85rem; }
  ul { list-style: none; margin: 0 0 0.8rem; padding: 0; display: grid; gap: 0.3rem; max-height: 50vh; overflow: auto; }
  li button { width: 100%; text-align: left; }
  .error { color: var(--error); overflow-wrap: anywhere; }
  .actions { display: flex; justify-content: flex-end; }
  button { font: inherit; color: inherit; background: var(--card); border: 1px solid var(--line); border-radius: 6px; padding: 0.3rem 0.9rem; cursor: pointer; }
  li button:hover { border-color: var(--accent); }
</style>
