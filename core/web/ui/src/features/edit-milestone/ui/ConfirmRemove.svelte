<script lang="ts">
  import Modal from './Modal.svelte';

  // x on a bubble: asked before it leaves the roadmap. Its tickets stay, and
  // what came after it comes after what came before it.
  let { label, error = '', onconfirm, oncancel }: {
    label: string;
    error?: string;
    onconfirm: () => void;
    oncancel: () => void;
  } = $props();
</script>

<Modal label="Remove from the roadmap" onclose={oncancel}>
  <h2>Remove {label} from the roadmap?</h2>
  <p class="hint">Its tickets stay in it. What came after it now comes after what came before it.</p>
  {#if error}<p class="error" role="alert">{error}</p>{/if}
  <div class="actions">
    <button class="danger" onclick={onconfirm}>Remove</button>
    <button onclick={oncancel}>Cancel</button>
  </div>
</Modal>

<style>
  h2 { margin: 0 0 0.4rem; overflow-wrap: anywhere; }
  .hint { margin: 0 0 0.8rem; color: var(--muted); font-size: 0.85rem; }
  .error { color: var(--error); overflow-wrap: anywhere; }
  .actions { display: flex; gap: 0.5rem; justify-content: flex-end; }
  button { font: inherit; color: inherit; background: var(--card); border: 1px solid var(--line); border-radius: 6px; padding: 0.3rem 0.9rem; cursor: pointer; }
  button.danger { border-color: var(--error); color: var(--error); }
</style>
