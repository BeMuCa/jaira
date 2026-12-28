<script lang="ts">
  import { closeBeside } from '@/shared/lib/beside';
  import { KEYS, type Scope } from '@/shared/lib/keys';

  // ?: the key map, the table the handlers themselves look keys up in.
  // create is what n makes on the page behind; '' leaves its row out.
  let { create, onclose }: { create: string; onclose: () => void } = $props();
  const listed = $derived(KEYS.flatMap((k): { scope: Scope; key: string; text: string }[] => (k.name !== 'new' ? [k] : create ? [{ ...k, text: create.toLowerCase() }] : [])));

  const GROUPS: [Scope, string][] = [['global', 'Everywhere'], ['board', 'Board'], ['panel', 'Open ticket']];
  // How a key is drawn; the table keeps the names the browser gives.
  const SIGNS: Record<string, string> = { ArrowUp: '↑', ArrowDown: '↓', ArrowLeft: '←', ArrowRight: '→', Escape: 'Esc' };
  // Close takes the focus and is at the foot: the list opens at its top.
  const open = (dlg: HTMLDialogElement) => {
    dlg.showModal();
    dlg.scrollTop = 0;
  };
</script>

<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<dialog class="modal" use:closeBeside use:open onclose={onclose} onkeydown={(e) => e.key === '?' && (e.preventDefault(), onclose())} aria-label="Key map">
  <h2>Keys</h2>
  <div class="groups">
    {#each GROUPS as [scope, name]}
      <section>
        <h3>{name}</h3>
        <dl>
          {#each listed.filter((k) => k.scope === scope) as k}
            <dt><kbd class="kbd">{SIGNS[k.key] ?? k.key}</kbd></dt>
            <dd>{k.text}</dd>
          {/each}
        </dl>
      </section>
    {/each}
  </div>
  <p>Filter words must all match. <code>key:value</code> narrows to one field: title, goal, context, user, assignee, tag, milestone, epic, lane, id, body.</p>
  <p><code>a,b</code> is either. <code>"two words"</code> stays whole.</p>
  <button class="btn" onclick={onclose}>Close</button>
</dialog>

<style>
  dialog.modal { width: min(52rem, calc(100vw - 32px)); max-height: 85vh; padding: 20px; }
  h2 { margin: 0 0 12px; }
  h3 { margin: 0 0 8px; }
  .groups { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 20px; margin-bottom: 16px; }
  dl { display: grid; grid-template-columns: auto minmax(0, 1fr); gap: 8px 12px; align-items: center; margin: 0; }
  dt { display: flex; }
  dd { margin: 0; }
  code { font-family: var(--mono); font-size: 12px; }
  p { margin: 0 0 4px; font-size: 12px; color: var(--text2); }
  button { margin-top: 12px; }
  @media (max-width: 759px) { .groups { grid-template-columns: minmax(0, 1fr); } }
</style>
