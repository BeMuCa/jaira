<script lang="ts">
  import { create, discard, saveDraft } from '../model/draft.svelte';

  // The fields of a ticket just created, shown in the panel until saved. The
  // text lives in the draft, so leaving the form never loses it.
  let { people, tags, onclose }: { people: string[]; tags: string[]; onclose: () => void } = $props();

  function key(e: KeyboardEvent) {
    if (e.key !== 'Escape' || e.defaultPrevented || e.isComposing) return;
    e.preventDefault();
    onclose();
  }

  const focus = (node: HTMLTextAreaElement) => node.focus();
</script>

{#if create.draft}
  {@const d = create.draft}
  <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
  <form onkeydown={key} onsubmit={(e) => { e.preventDefault(); void saveDraft(); }}>
    <h2>{d.title}</h2>
    <label>Goal<textarea rows="2" bind:value={d.typed.goal} readonly={d.removing} use:focus></textarea></label>
    <label>Context<textarea rows="5" bind:value={d.typed.context} readonly={d.removing}></textarea></label>
    <label>Definition of done, one item a line<textarea rows="4" bind:value={d.typed.dod} readonly={d.removing}></textarea></label>
    <label>Assignee<input list="draft-people" bind:value={d.typed.assignee} readonly={d.removing} /></label>
    <label>Tags<input list="draft-tags" bind:value={d.typed.tags} readonly={d.removing} /></label>
    <datalist id="draft-people">{#each people as p}<option value={p}></option>{/each}</datalist>
    <datalist id="draft-tags">{#each tags as t}<option value={t}></option>{/each}</datalist>
    {#if create.error}<p class="err" role="alert">{create.error}</p>{/if}
    <div class="actions">
      <button type="submit" disabled={create.busy || d.removing}>{create.busy ? 'Saving…' : 'Save'}</button>
      <!-- Discard first: closing the panel settles the draft behind it. -->
      {#if d.gone}<button type="button" class="second" onclick={() => { void discard(); onclose(); }}>Discard</button>{/if}
    </div>
  </form>
{/if}

<style>
  form { display: flex; flex-direction: column; gap: 0.7rem; }
  h2 { margin: 0; font-size: 1.1rem; overflow-wrap: anywhere; }
  label { display: flex; flex-direction: column; gap: 0.25rem; font-size: 0.8rem; color: var(--muted); }
  textarea, input {
    width: 100%; padding: 0.45rem 0.55rem; border: 1px solid var(--line); border-radius: var(--radius-sm);
    background: var(--bg); color: var(--text); font: inherit; font-size: 0.9rem; resize: vertical;
  }
  .err { white-space: pre-wrap; margin: 0; color: var(--error); font-size: 0.85rem; overflow-wrap: anywhere; }
  .actions { display: flex; gap: 0.5rem; }
  .second { border-color: var(--line); background: transparent; color: var(--text); }
  button { padding: 0.4rem 1rem; border: 1px solid var(--text); border-radius: var(--radius-sm); background: var(--text); color: var(--bg); }
  button:disabled { opacity: 0.5; }
</style>
