<script lang="ts">
  // x on a bubble: asked before it leaves the roadmap. Its tickets stay, and
  // what came after it comes after what came before it.
  let { label, error = '', onconfirm, oncancel }: {
    label: string;
    error?: string;
    onconfirm: () => void;
    oncancel: () => void;
  } = $props();
</script>

<h2>Remove {label} from the roadmap?</h2>
<p class="hint">Its tickets stay in it. What came after it now comes after what came before it.</p>
{#if error}<p class="error" role="alert">{error}</p>{/if}
<div class="actions">
  <button class="btn bad" onclick={onconfirm}>Remove</button>
  <button class="btn" onclick={oncancel}>Cancel</button>
</div>

<style>
  h2 { margin: 0 0 6px; overflow-wrap: anywhere; }
  .hint { margin: 0 0 12px; color: var(--text2); font-size: 12px; }
  .error { color: var(--err-t); overflow-wrap: anywhere; }
  .actions { display: flex; gap: 8px; justify-content: flex-end; }
</style>
