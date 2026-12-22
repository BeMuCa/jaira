<script lang="ts">
  import { create, submit } from '../model/draft.svelte';
  import { oneLine, type Draft } from '../model/draft';

  // The title box in a lane: Enter creates the ticket, Esc or an empty title
  // closes it.
  let { oncreated }: { oncreated: (d: Draft) => void } = $props();

  async function enter() {
    const d = await submit();
    if (d) oncreated(d);
  }

  function key(e: KeyboardEvent) {
    if (e.key === 'Enter' && !e.isComposing) {
      e.preventDefault();
      void enter();
    } else if (e.key === 'Escape' && !e.isComposing) {
      e.preventDefault(); // this press closes the box and nothing else
      create.box = null;
    }
  }

  function paste(e: ClipboardEvent) {
    const text = e.clipboardData?.getData('text/plain');
    if (!text || !/[\r\n]/.test(text)) return;
    e.preventDefault();
    const input = e.currentTarget as HTMLInputElement;
    input.setRangeText(oneLine(text), input.selectionStart ?? 0, input.selectionEnd ?? 0, 'end');
    input.dispatchEvent(new Event('input'));
  }

  const focus = (node: HTMLInputElement) => node.focus();
</script>

{#if create.box}
  <div class="box">
    <input
      use:focus bind:value={create.box.title} readonly={create.box.busy} onkeydown={key} onpaste={paste}
      placeholder="Title, then Enter" aria-label="Title of the new ticket"
    />
    {#if create.box.error}<p role="alert">{create.box.error}</p>{/if}
  </div>
{/if}

<style>
  .box { padding: 0 0.55rem 0.45rem; }
  input {
    width: 100%; padding: 0.45rem 0.55rem; border: 1px solid var(--accent); border-radius: 8px;
    background: var(--card); color: var(--text);
  }
  p { margin: 0.25rem 0 0; font-size: 0.8rem; color: var(--error); }
</style>
