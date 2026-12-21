<script lang="ts">
  import { untrack } from 'svelte';
  import type { MilestoneFields } from '@/entities/milestone';
  import { afterTokens } from '../model/after';
  import Modal from './Modal.svelte';

  // The form behind a new milestone (name, goal) and behind e (name, goal and
  // what it comes after). What the server refuses stays in the dialog as it
  // said it; the page has re-read the roadmap by then, since a rename can land
  // while the rest is refused.
  let { mode, where = '', initial, onsubmit, oncancel }: {
    mode: 'create' | 'edit';
    where?: string; // what a [+] would create, in words
    initial: { name: string; goal: string; after: string };
    // Resolves when written; throws with the server's message.
    onsubmit: (f: MilestoneFields) => Promise<void>;
    oncancel: () => void;
  } = $props();

  // The form opens on what it was given; later changes to the prop are not ours.
  const opened = untrack(() => initial);
  let name = $state(opened.name);
  let goal = $state(opened.goal);
  let after = $state(opened.after);
  let error = $state('');
  let busy = $state(false);

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    busy = true;
    error = '';
    try {
      await onsubmit({ name, goal, after: mode === 'edit' ? afterTokens(after) : [] });
    } catch (err) {
      error = (err as Error).message;
    } finally {
      busy = false;
    }
  }
</script>

<Modal label={mode === 'create' ? 'New milestone' : 'Edit milestone'} onclose={oncancel}>
  <form onsubmit={submit}>
    <h2>{mode === 'create' ? 'New milestone' : 'Edit milestone'}</h2>
    {#if mode === 'create' && where}<p class="hint">Goes {where}.</p>{/if}
    <label>Name <input bind:value={name} required placeholder="q4" autocomplete="off" /></label>
    <label>Goal <input bind:value={goal} placeholder="what this round of work is for" autocomplete="off" /></label>
    {#if mode === 'edit'}
      <label>
        After <input bind:value={after} placeholder="none: a swimlane of its own" autocomplete="off" />
        <span class="hint">Milestone names, comma separated.</span>
      </label>
    {/if}
    {#if error}<p class="error" role="alert">{error}</p>{/if}
    <div class="actions">
      <button type="submit" class="primary" disabled={busy}>{mode === 'create' ? 'Create' : 'Save'}</button>
      <button type="button" onclick={oncancel}>Cancel</button>
    </div>
  </form>
</Modal>

<style>
  form { display: grid; gap: 0.6rem; }
  h2 { margin: 0; }
  label { display: grid; gap: 0.2rem; font-size: 0.85rem; color: var(--muted); }
  input { font: inherit; color: var(--text); background: var(--card); border: 1px solid var(--line); border-radius: 6px; padding: 0.4rem 0.5rem; }
  .hint { margin: 0; font-size: 0.8rem; color: var(--muted); }
  .error { margin: 0; color: var(--error); overflow-wrap: anywhere; }
  .actions { display: flex; gap: 0.5rem; justify-content: flex-end; }
  button { font: inherit; color: inherit; background: var(--card); border: 1px solid var(--line); border-radius: 6px; padding: 0.3rem 0.9rem; cursor: pointer; }
  button.primary { border-color: var(--accent); color: var(--accent); }
  button:disabled { opacity: 0.6; cursor: default; }
</style>
