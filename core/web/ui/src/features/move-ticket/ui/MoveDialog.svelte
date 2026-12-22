<script lang="ts">
  import { neededFields, ready } from '../model/moves';
  import { close, retry, type Dialog } from '../model/move.svelte';

  // What a move has to say: moved and refused tickets with their reasons, the
  // fields the refusals ask for, and the force behind a second confirm.
  // Everything of the ticket and the server is drawn as text.
  let { d }: { d: Dialog } = $props();

  const LABELS: Record<string, string> = {
    question: 'Question', reason: 'Reason', note: 'What is still open', what: 'What was done', why: 'Why', resolves: 'How it resolves the ticket',
  };
  const refused = $derived(d.results.filter((r) => r.refusal));
  const needed = $derived(d.stale ? [] : neededFields(refused, d.asked));
  const forcible = $derived(d.stale ? [] : refused.filter((r) => r.refusal!.force_allowed));
  const reasons = $derived(forcible.reduce((n, r) => n + r.refusal!.refused.length, 0));
  let confirming = $state(false);
  let dlg = $state<HTMLDialogElement>();

  $effect(() => dlg?.showModal());
  $effect(() => {
    if (!d.busy) d.seen = true;
  });

  // A button that is disabled or taken off drops the focus to the page, where
  // m and b would work again: the dialog takes it back.
  $effect(() => {
    void d.busy;
    void confirming;
    const a = document.activeElement as HTMLButtonElement | null;
    if (dlg && (a?.disabled || !dlg.contains(a))) dlg.focus();
  });

  function key(e: KeyboardEvent) {
    if (e.key !== 'f' || e.ctrlKey || e.metaKey || e.altKey || !forcible.length || d.busy) return;
    if ((e.target as Element).closest('textarea')) return;
    e.preventDefault();
    confirming = true;
  }
</script>

<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<dialog class="modal" tabindex="-1" bind:this={dlg} onclose={() => close(d)} onkeydown={key} aria-label="Move to {d.lane}">
  <h2>Move to {d.lane}</h2>
  {#if d.failed}<p class="error" role="alert">{d.failed}</p>{/if}
  {#if d.pushError}<p class="error" role="alert">Not pushed yet: {d.pushError}</p>{/if}
  {#if d.stale}<p class="muted">The repository or board was switched before you saw this. Go back there to move it again.</p>{/if}
  <ul>
    {#each d.results as r (r.id)}
      <li>
        <strong>{d.names[r.id] ?? r.id}</strong>
        {#if r.refusal}
          <span class="error">refused</span>
          <!-- Not the refusal itself: what rejected the last retry of it. -->
          {#if r.rejected}<p class="error" role="alert">{r.rejected}</p>{/if}
          <ul>
            {#each r.refusal.refused as v}<li>{v.message}</li>{/each}
          </ul>
        {:else if r.error}
          <span class="error">{r.error}</span>
        {:else}
          <span class="muted">{r.moved ? 'moved' : 'already there'}</span>
          {#if r.trim_error}<p class="error">{r.trim_error}</p>{/if}
          {#if r.overrode?.length}<p class="muted">Overrode: {r.overrode.map((v) => v.message).join('; ')}</p>{/if}
        {/if}
        {#if r.not_queued}<p class="error" role="status">{r.not_queued}</p>{/if}
      </li>
    {/each}
  </ul>
  {#each needed as name (name)}
    <label>{LABELS[name] ?? name}<textarea rows="2" bind:value={d.values[name]}></textarea></label>
  {/each}
  {#if confirming}
    <p role="alert">Force {forcible.map((r) => d.names[r.id] ?? r.id).join(', ')} into {d.lane}? This overrides {reasons} {reasons === 1 ? 'refusal' : 'refusals'}.</p>
    <div class="actions">
      <button class="danger" onclick={() => { confirming = false; retry(d, true); }}>Yes, force</button>
      <button onclick={() => (confirming = false)}>No</button>
    </div>
  {:else}
    <div class="actions">
      {#if refused.length && !d.stale}
        <button disabled={d.busy || !ready(needed, d.values)} onclick={() => retry(d, false)}>Retry</button>
      {/if}
      {#if forcible.length}
        <button class="danger" disabled={d.busy} onclick={() => (confirming = true)}>Force (f)</button>
      {/if}
      <button onclick={() => dlg?.close()}>Close</button>
    </div>
  {/if}
</dialog>

<style>
  dialog { width: min(32rem, calc(100vw - 2rem)); overflow-wrap: anywhere; }
  h2 { margin: 0 0 0.5rem; }
  ul { margin: 0 0 0.7rem; padding-left: 1.1rem; }
  p { margin: 0.2rem 0 0.5rem; }
  label { display: flex; flex-direction: column; gap: 0.2rem; margin-bottom: 0.6rem; font-size: 0.85rem; }
  textarea { font: inherit; color: inherit; background: var(--card); border: 1px solid var(--line); border-radius: 6px; padding: 0.3rem 0.5rem; resize: vertical; }
  .error { color: var(--error); }
  .muted { color: var(--muted); }
  .actions { display: flex; gap: 0.5rem; justify-content: flex-end; }
  button { background: var(--card); border: 1px solid var(--line); border-radius: 6px; padding: 0.3rem 0.9rem; }
  button.danger { border-color: var(--error); color: var(--error); }
  button:disabled { opacity: 0.5; cursor: default; }
</style>
