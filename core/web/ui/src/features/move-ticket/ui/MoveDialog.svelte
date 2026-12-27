<script lang="ts">
  import { neededFields, ready } from '../model/moves';
  import { close, retry, type Dialog } from '../model/move.svelte';
  import { handleOf } from '@/entities/ticket';
  import type { BoardLane } from '@/entities/board';
  import Icon from '@/shared/ui/Icon.svelte';

  // What a move has to say: moved and refused tickets with their reasons, the
  // fields the refusals ask for, and the force behind a second confirm.
  // Everything of the ticket and the server is drawn as text.
  let { d, lanes, now }: {
    d: Dialog;
    lanes: BoardLane[];
    // Where the board shows each ticket now.
    now: Record<string, string>;
  } = $props();

  // Said under a refusal whose ticket is no longer where the person saw it.
  const since = (id: string) => {
    if (d.stale || now[id] === d.from[id]) return '';
    return now[id] ? `It is in ${lanes.find((l) => l.id === now[id])?.name ?? now[id]} now.` : 'It is not on the board now.';
  };

  const LABELS: Record<string, string> = {
    question: 'Question for the person', reason: 'What it waits on', note: 'What is still open', what: 'What was done', why: 'Why',
    resolves: 'How it resolves the ticket',
  };
  const refused = $derived(d.results.filter((r) => r.refusal));
  const needed = $derived(d.stale ? [] : neededFields(refused, d.asked));
  const forcible = $derived(d.stale ? [] : refused.filter((r) => r.refusal!.force_allowed));
  const reasons = $derived(forcible.reduce((n, r) => n + r.refusal!.refused.length, 0));
  const rest = $derived(d.results.filter((r) => !r.refusal));
  const title = $derived(
    !refused.length ? `Move to ${d.lane}`
      : `${refused.length === 1 ? handleOf(refused[0].id) : `${refused.length} tickets`} cannot move to ${d.lane} yet`,
  );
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
    // It only asks: the override takes a press of its own.
    confirming = true;
  }
</script>

<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<dialog class="modal" tabindex="-1" bind:this={dlg} onclose={() => close(d)} onkeydown={key} aria-label="Move to {d.lane}">
  <h2>{title}</h2>
  {#if d.failed}<p class="error" role="alert">{d.failed}</p>{/if}
  {#if d.pushError}<p class="error" role="alert">Not pushed yet: {d.pushError}</p>{/if}
  {#if d.stale}<p class="muted">The repository or board was switched before you saw this. Go back there to move it again.</p>{/if}
  {#each refused as r (r.id)}
    <div class="refuse">
      <span class="warn"><Icon name="warn" /></span>
      <div>
        <strong>{d.names[r.id] ?? handleOf(r.id)}</strong>
        <!-- Not the refusal itself: what rejected the last retry of it. -->
        {#if r.rejected}<p role="alert">{r.rejected}</p>{/if}
        {#each r.refusal!.refused as v}<p>{v.message}</p>{/each}
        {#if since(r.id)}<p role="status">{since(r.id)}</p>{/if}
        {#if r.not_queued}<p role="status">{r.not_queued}</p>{/if}
      </div>
    </div>
  {/each}
  {#if rest.length}
    <ul>
      {#each rest as r (r.id)}
        <li>
          <strong>{d.names[r.id] ?? handleOf(r.id)}</strong>
          {#if r.error}
            <span class="error">{r.error}</span>
          {:else}
            <span class="muted">{r.moved ? 'moved' : 'already there'}</span>
            {#if r.trim_error}<p class="error">{r.trim_error}</p>{/if}
            {#if r.fetch_error && !r.refusal}<p class="error">The branches could not be fetched: {r.fetch_error}</p>{/if}
            {#if r.overrode?.length}<p class="muted">Overrode: {r.overrode.map((v) => v.message).join('; ')}</p>{/if}
          {/if}
          {#if r.not_queued}<p class="error" role="status">{r.not_queued}</p>{/if}
        </li>
      {/each}
    </ul>
  {/if}
  {#each needed as name (name)}
    <label>{LABELS[name] ?? name}<textarea class="field" rows="2" bind:value={d.values[name]}></textarea></label>
  {/each}
  {#if confirming}
    <p role="alert">Force {forcible.map((r) => d.names[r.id] ?? handleOf(r.id)).join(', ')} into {d.lane}? This overrides {reasons} {reasons === 1 ? 'refusal' : 'refusals'}.</p>
    <div class="actions">
      <button class="btn bad" onclick={() => { confirming = false; retry(d, true); }}>Yes, override {reasons === 1 ? 'the rule' : 'these rules'}</button>
      <button class="btn" onclick={() => (confirming = false)}>No</button>
    </div>
  {:else}
    <div class="actions">
      <button class="btn ghost" onclick={() => dlg?.close()}>{refused.length && !d.stale ? 'Leave it there' : 'Close'}</button>
      {#if forcible.length}
        <button class="btn bad" disabled={d.busy} aria-keyshortcuts="f" onclick={() => (confirming = true)}>Move anyway<span class="kbd" aria-hidden="true">f</span></button>
      {/if}
      {#if refused.length && !d.stale}
        <button class="btn primary" disabled={d.busy || !ready(needed, d.values)} onclick={() => retry(d, false)}>Move it</button>
      {/if}
    </div>
  {/if}
</dialog>

<style>
  dialog { width: min(520px, calc(100vw - 2rem)); padding: 20px; overflow-wrap: anywhere; }
  h2 { margin: 0 0 16px; }
  ul { margin: 0 0 16px; padding-left: 1.1rem; }
  p { margin: 0 0 4px; }
  .refuse { display: flex; gap: 10px; margin-bottom: 16px; padding: 12px; border-radius: var(--r-el); background: var(--b-red); color: var(--t-red); }
  .refuse > div { min-width: 0; }
  .warn { display: flex; flex: none; margin-top: 2px; }
  label { display: flex; flex-direction: column; gap: 4px; margin-bottom: 16px; font-weight: 500; }
  textarea { width: 100%; font-weight: 400; resize: vertical; }
  .error { color: var(--err-t); }
  .muted { color: var(--text2); }
  .actions { display: flex; flex-wrap: wrap; gap: 8px; justify-content: flex-end; }
  @media (forced-colors: active) { .refuse { outline: 1px solid transparent; } }
</style>
