<script lang="ts">
  import { untrack } from 'svelte';
  import type { MilestoneFields } from '@/entities/milestone';
  import { afterTokens } from '../model/after';

  // The form behind a new milestone (name, goal) and behind e (name, goal and
  // what it comes after). What the server refuses stays in the dialog as it
  // said it; the page re-reads the roadmap, since a rename can land
  // while the rest is refused.
  let { mode, where = '', placed = true, initial, places, onsubmit, oncancel }: {
    mode: 'create' | 'edit';
    where?: string; // what a [+] would create, in words
    placed?: boolean; // an unplaced milestone has no predecessors to edit
    initial: { name: string; goal: string; after: string };
    // Where a new one can go, when no [+] has decided it.
    places?: { id: string; label: string }[];
    // Resolves when written; throws with the server's message.
    onsubmit: (f: MilestoneFields) => Promise<void>;
    oncancel: () => void;
  } = $props();

  // The form opens on what it was given; later changes to the prop are not ours.
  const opened = untrack(() => initial);
  let name = $state(opened.name);
  let goal = $state(opened.goal);
  let after = $state(opened.after);
  // The list as it was when the form opened: a choice must not move under it.
  const offered = untrack(() => places);
  let place = $state('');
  let error = $state('');
  let busy = $state(false);

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    busy = true;
    error = '';
    try {
      await onsubmit({
        name, goal,
        ...(mode === 'edit' && placed ? { after: afterTokens(after) } : {}),
        ...(offered ? { after: place ? [place] : [] } : {}), // else the page sends the [+]'s after
      });
    } catch (err) {
      error = (err as Error).message;
    } finally {
      busy = false;
    }
  }
</script>

<form onsubmit={submit}>
  <h2>{mode === 'create' ? 'Create milestone' : 'Edit milestone'}</h2>
  {#if mode === 'create' && where}<p class="hint">Goes {where}.</p>{/if}
  <label>Name <input class="field" bind:value={name} required placeholder="q4" autocomplete="off" /></label>
  <label>Goal <input class="field" bind:value={goal} placeholder="what this round of work is for" autocomplete="off" /></label>
  {#if offered}
    <label>
      Place <select class="field" bind:value={place}>
        <option value="">A swimlane of its own</option>
        {#each offered as p (p.id)}<option value={p.id}>After {p.label}</option>{/each}
      </select>
    </label>
  {/if}
  {#if mode === 'edit' && placed}
    <label>
      After <input class="field" bind:value={after} placeholder="none: a swimlane of its own" autocomplete="off" />
      <span class="hint">Milestone names, comma separated.</span>
    </label>
  {/if}
  {#if error}<p class="error" role="alert">{error}</p>{/if}
  <div class="actions">
    <button type="submit" class="btn primary" disabled={busy}>{mode === 'create' ? 'Create' : 'Save'}</button>
    <button class="btn" type="button" onclick={oncancel}>Cancel</button>
  </div>
</form>

<style>
  form { display: grid; gap: 10px; }
  h2 { margin: 0; }
  label { display: grid; gap: 4px; font-size: 12px; color: var(--text2); }
  input, select { font-size: 14px; }
  .hint { margin: 0; font-size: 12px; color: var(--text2); }
  .error { margin: 0; color: var(--err-t); overflow-wrap: anywhere; }
  .actions { display: flex; gap: 8px; justify-content: flex-end; }
</style>
