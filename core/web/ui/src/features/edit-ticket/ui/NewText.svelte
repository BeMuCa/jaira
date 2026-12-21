<script lang="ts">
  // A text that only adds (a note, an item, a reason): kept until the server
  // took it, sent by the button or Ctrl+Enter.
  import { keyOf } from '../model/drafts';
  import { draftOf, drafts, landed } from '../model/store.svelte';
  import type { Answer } from '../api/write';
  import { autogrow } from './autogrow';

  let { repo, id, name, label, button, placeholder = label, multiline = false, send }: {
    repo: string;
    id: string;
    name: string;
    label: string;
    button: string;
    placeholder?: string;
    multiline?: boolean;
    // Takes the repository and ticket as they were when the button was pressed:
    // the write may run after the person has gone to another ticket.
    send: (repo: string, id: string, text: string) => Promise<Answer>;
  } = $props();

  const key = $derived(keyOf({ kind: 'new', name }));
  const d = $derived(draftOf(repo, id, key));
  const text = $derived(d?.text ?? '');

  function type(v: string) {
    drafts.type(repo, id, { kind: 'new', name }, v, '');
  }
  function submit() {
    if (!text.trim()) return;
    const at = repo;
    const of = id;
    const to = send;
    void drafts.submit(at, of, key, async (t) => {
      const answer = await to(at, of, t);
      landed(at, answer);
    });
  }
  function onkeydown(e: KeyboardEvent) {
    if (e.isComposing) return;
    if (e.key === 'Enter' && (e.ctrlKey || e.metaKey || !multiline)) {
      e.preventDefault();
      submit();
    }
  }
</script>

<div class="new">
  <div class="row">
    {#if multiline}
      <textarea aria-label={label} rows="2" value={text} {placeholder} use:autogrow={text} oninput={(e) => type(e.currentTarget.value)} {onkeydown}></textarea>
    {:else}
      <input aria-label={label} value={text} {placeholder} oninput={(e) => type(e.currentTarget.value)} {onkeydown} />
    {/if}
    <button onclick={submit} disabled={!text.trim() || d?.status === 'saving'}>{button}</button>
  </div>
  {#if d?.status === 'failed'}
    <p class="err" role="alert">Not saved: {d.error} <button onclick={() => drafts.discard(repo, id, key)}>Discard</button></p>
  {/if}
</div>

<style>
  .new { min-width: 0; flex: 1; }
  .row { display: flex; gap: 0.4rem; align-items: flex-start; }
  textarea, input {
    flex: 1; min-width: 0; margin: 0; padding: 0.25rem 0.4rem; font: inherit; color: inherit;
    background: var(--well); border: 1px solid var(--line); border-radius: var(--radius-sm); resize: vertical;
  }
  button { border: 1px solid var(--line); border-radius: 4px; background: none; padding: 0.2rem 0.6rem; }
  button:hover:enabled { background: var(--hover); }
  button:disabled { color: var(--muted); cursor: default; }
  .err { color: var(--error); font-size: 0.85rem; margin: 0.25rem 0 0; overflow-wrap: anywhere; }
</style>
