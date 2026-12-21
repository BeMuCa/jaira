<script lang="ts">
  import Modal from './Modal.svelte';

  // Enter on a [+]: a new milestone, or one that exists already.
  let { where, onnew, onconnect, oncancel }: {
    where: string;
    onnew: () => void;
    onconnect: () => void;
    oncancel: () => void;
  } = $props();
</script>

<Modal label="Add a milestone" onclose={oncancel}>
  <h2>Add a milestone</h2>
  <p class="hint">It goes {where}.</p>
  <div class="actions">
    <button class="primary" onclick={onnew}>New milestone</button>
    <button onclick={onconnect}>Connect an existing one</button>
    <button onclick={oncancel}>Cancel</button>
  </div>
</Modal>

<style>
  h2 { margin: 0 0 0.4rem; }
  .hint { margin: 0 0 0.8rem; color: var(--muted); font-size: 0.85rem; }
  .actions { display: flex; flex-wrap: wrap; gap: 0.5rem; }
  button { font: inherit; color: inherit; background: var(--card); border: 1px solid var(--line); border-radius: 6px; padding: 0.3rem 0.9rem; cursor: pointer; }
  button.primary { border-color: var(--accent); color: var(--accent); }
</style>
