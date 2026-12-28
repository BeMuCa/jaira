<script lang="ts">
  // One saved slot: a field, or an item's text, proof or state. It always is
  // the box itself, styled as text until pointed at, so leaving one field for
  // the next moves nothing under the pointer. Leaving it saves.
  import type { Snippet } from 'svelte';
  import { keyOf, type Draft, type Slot } from '../model/drafts';
  import { draftOf, drafts } from '../model/store.svelte';
  import { autogrow } from './autogrow';

  let {
    repo, id, target, value, label, readonly = false, multiline = false, emptyReverts = false,
    placeholder = '', options = null, suggest = undefined, draft = undefined, big = false, oneLine = false, control,
  }: {
    repo: string;
    id: string;
    target: Slot;
    value: string;
    label: string;
    readonly?: boolean;
    multiline?: boolean;
    // The API writes no empty title, item text or proof: an emptied box goes back.
    emptyReverts?: boolean;
    placeholder?: string;
    options?: [string, string][] | null;
    // Words a one-line box proposes while it is typed into.
    suggest?: string[];
    // The draft this row found for itself (a checklist item that moved).
    draft?: Draft;
    big?: boolean;
    // A text box that wraps but where Enter saves.
    oneLine?: boolean;
    // A control of the caller's in place of the box: given the value and a pick.
    control?: Snippet<[string, (text: string) => void]>;
  } = $props();

  const listId = $props.id();
  let focused = $state(false);
  const d = $derived(draft ?? draftOf(repo, id, keyOf(target)));
  const shown = $derived(d?.text ?? value);
  const key = () => d?.key ?? keyOf(target);

  function type(text: string) {
    drafts.type(repo, id, target, text, value, key());
  }
  // A one-line box folds a pasted line break as the server would.
  function input(box: HTMLTextAreaElement) {
    const fold = (s: string) => s.replace(/\s*\n\s*/g, ' ');
    if (oneLine && box.value.includes('\n')) {
      const caret = fold(box.value.slice(0, box.selectionStart)).length;
      box.value = fold(box.value);
      box.setSelectionRange(caret, caret);
    }
    type(box.value);
  }
  function leave() {
    focused = false;
    if (emptyReverts && d && d.text.trim() === '') drafts.discard(repo, id, key());
    else void drafts.save(repo, id, key());
  }
  function onkeydown(e: KeyboardEvent) {
    const box = e.currentTarget as HTMLElement;
    if (e.isComposing) return;
    if (e.key === 'Escape') {
      // As in the terminal board: the old text comes back, the panel stays.
      e.preventDefault();
      drafts.discard(repo, id, key());
      box.blur();
    } else if (e.key === 'Enter' && (e.ctrlKey || e.metaKey || oneLine || !multiline)) {
      e.preventDefault();
      box.blur();
    }
  }
  function pick(text: string) {
    type(text);
    void drafts.save(repo, id, key());
  }
  // A button here must not blur the box first, which would save what it drops.
  const keep = (e: Event) => e.preventDefault();
</script>

<div class="slot">
  {#if control}
    {@render control(shown, pick)}
  {:else if options}
    <select aria-label={label} value={shown} disabled={readonly} onchange={(e) => pick(e.currentTarget.value)}>
      {#each options as [v, text]}<option value={v}>{text}</option>{/each}
    </select>
  {:else if multiline}
    <textarea
      aria-label={label} rows="1" value={shown} {readonly} {placeholder} class:big use:autogrow={shown}
      oninput={(e) => input(e.currentTarget)} onfocus={() => (focused = true)} onblur={leave} {onkeydown}
    ></textarea>
  {:else}
    <input
      aria-label={label} value={shown} {readonly} {placeholder} class:big list={suggest && !readonly ? listId : undefined}
      oninput={(e) => type(e.currentTarget.value)} onfocus={() => (focused = true)} onblur={leave} {onkeydown}
    />
    {#if suggest}<datalist id={listId}>{#each suggest as word (word)}<option value={word}></option>{/each}</datalist>{/if}
  {/if}

  {#if d}
    {#if d.status === 'conflict'}
      <div class="box" role="alert">
        <strong>{label} was changed elsewhere. It now reads:</strong>
        <p class="theirs">{d.theirs || '(empty)'}</p>
        <span>Yours is in the box above. Nothing is written until you pick one.</span>
        <p class="row">
          <button onmousedown={keep} onclick={() => drafts.resolve(repo, id, key(), 'theirs')}>Use theirs</button>
          <button onmousedown={keep} onclick={() => drafts.resolve(repo, id, key(), 'mine')} disabled={readonly}>Write mine</button>
        </p>
      </div>
    {:else if d.status === 'saving'}
      <span class="muted">saving…</span>
    {:else if d.status === 'failed' || readonly || !focused}
      <p class="row" role="status">
        <span class="err">{d.error ? `Not saved: ${d.error}` : 'Not saved yet.'}</span>
        {#if !readonly}<button onmousedown={keep} onclick={() => drafts.save(repo, id, key())}>Save</button>{/if}
        <button onmousedown={keep} onclick={() => drafts.discard(repo, id, key())}>Discard</button>
      </p>
    {/if}
  {/if}
</div>

<style>
  .slot { flex: 1; min-width: 0; display: grid; gap: 0.2rem; }
  textarea, input, select {
    width: 100%; margin: 0; padding: 0.15rem 0.35rem; font: inherit; color: inherit;
    background: none; border: 1px solid transparent; border-radius: var(--r-in);
  }
  textarea { resize: none; overflow: auto; overflow-wrap: anywhere; }
  select { width: auto; justify-self: start; border-color: var(--line); background: var(--surface); }
  textarea:not([readonly]):hover, input:not([readonly]):hover { border-color: var(--line); }
  textarea:focus, input:focus { border-color: var(--accent); background: var(--body); }
  .big { font-size: 1.25rem; font-weight: 650; }
  .row { display: flex; flex-wrap: wrap; align-items: center; gap: 0.4rem; margin: 0; font-size: 0.85rem; }
  .err { color: var(--err-t); overflow-wrap: anywhere; }
  .muted { color: var(--text2); font-size: 0.85rem; }
  .box { border: 1px solid var(--t-orange); border-radius: var(--r-in); padding: 0.5rem 0.6rem; display: grid; gap: 0.3rem; font-size: 0.85rem; }
  .theirs { margin: 0; max-height: 12rem; overflow: auto; white-space: pre-wrap; overflow-wrap: anywhere; background: var(--body); padding: 0.35rem; }
  button { border: 1px solid var(--line); border-radius: 4px; background: none; padding: 0.1rem 0.5rem; }
  button:hover { background: var(--hover); }
</style>
