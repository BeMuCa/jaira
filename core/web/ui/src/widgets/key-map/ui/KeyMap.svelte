<script lang="ts">
  import { KEYS, type Scope } from '@/shared/lib/keys';

  // ?: the key map, the table the handlers themselves look keys up in.
  let { onclose }: { onclose: () => void } = $props();

  const GROUPS: [Scope, string][] = [['global', 'Everywhere'], ['board', 'Board'], ['panel', 'Open ticket']];
  const open = (dlg: HTMLDialogElement) => dlg.showModal();
</script>

<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<dialog use:open onclose={onclose} onkeydown={(e) => e.key === '?' && (e.preventDefault(), onclose())} aria-label="Key map">
  {#each GROUPS as [scope, name]}
    <h2>{name}</h2>
    <dl>
      {#each KEYS.filter((k) => k.scope === scope) as k}
        <dt><kbd>{k.key}</kbd></dt>
        <dd>{k.text}</dd>
      {/each}
    </dl>
  {/each}
  <h2>Filter</h2>
  <p>Words must all match. <code>key:value</code> narrows to one field: title, goal, context, user, assignee, tag, milestone, epic, lane, id, body.</p>
  <p><code>a,b</code> is either. <code>"two words"</code> stays whole.</p>
  <button onclick={onclose}>Close</button>
</dialog>

<style>
  dialog { width: min(30rem, 92vw); max-height: 85vh; padding: 1rem 1.25rem; border: 1px solid var(--line); border-radius: 10px; background: var(--panel); color: var(--text); box-shadow: var(--shadow); }
  dialog::backdrop { background: #0006; }
  h2 { margin: 0.75rem 0 0.35rem; font-size: 0.9rem; }
  dl { display: grid; grid-template-columns: 7rem 1fr; gap: 0.15rem 0.75rem; margin: 0; font-size: 0.85rem; }
  dd { margin: 0; color: var(--muted); }
  kbd, code { font-family: var(--mono); font-size: 0.8rem; }
  p { margin: 0 0 0.35rem; font-size: 0.85rem; color: var(--muted); }
  button { margin-top: 0.5rem; padding: 0.3rem 0.9rem; border: 1px solid var(--line); border-radius: var(--radius-sm); background: var(--panel); }
</style>
