<script lang="ts">
  import type { Snippet } from 'svelte';

  // A dialog over the page. Escape closes it here and goes no further, so it
  // does not also close the ticket panel behind it.
  let { label, onclose, children }: { label: string; onclose: () => void; children: Snippet } = $props();

  function key(e: KeyboardEvent) {
    if (e.key !== 'Escape') return;
    e.preventDefault();
    e.stopPropagation();
    onclose();
  }

  // Focus goes to the first thing that takes it, and the dialog keeps it.
  function focus(node: HTMLElement) {
    node.querySelector<HTMLElement>('input, textarea, button')?.focus();
  }
</script>

<div class="scrim" role="presentation" onmousedown={(e) => e.target === e.currentTarget && onclose()}>
  <div class="dialog" role="dialog" aria-modal="true" aria-label={label} tabindex="-1" onkeydown={key} use:focus>
    {@render children()}
  </div>
</div>

<style>
  .scrim { position: fixed; inset: 0; z-index: 30; display: grid; place-items: center; background: #00000066; padding: 1rem; }
  .dialog {
    width: min(30rem, 100%); max-height: 100%; overflow: auto; padding: 1rem 1.1rem;
    background: var(--panel); color: var(--text); border: 1px solid var(--line); border-radius: 10px; box-shadow: var(--shadow);
  }
</style>
