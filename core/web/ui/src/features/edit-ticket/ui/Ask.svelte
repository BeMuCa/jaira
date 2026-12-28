<script lang="ts">
  // Accept with open criteria, Give back, Reject and Delete ask in a dialog.
  // Text typed for Give back or Reject is a draft: Escape and Cancel keep it.
  import type { FullTicket } from '@/entities/ticket';
  import { closeBeside } from '@/shared/lib/beside';
  import { accept, giveBack, reject, remove, type Seen } from '../model/actions.svelte';
  import { keyOf } from '../model/drafts';
  import { confirms, giveBackLanes, startLane, tickKey } from '../model/panel';
  import { busyOf, draftOf, drafts, pickedLane, pickLane, refusalOf, showing } from '../model/store.svelte';
  import { autogrow } from './autogrow';

  let { repo, ticket, kind, from, shown, seen, onclose, ongone }: {
    repo: string;
    ticket: FullTicket;
    kind: 'accept' | 'give-back' | 'reject' | 'delete';
    // The lane and question shown when the dialog opened: what the write names.
    from: string;
    shown: string;
    // The version the dialog opened on; a refusal moves it on.
    seen: Seen;
    onclose: () => void;
    // The deleted ticket is named: the panel may show another one by now.
    ongone: (repo: string, id: string) => void;
  } = $props();

  let dlg = $state<HTMLDialogElement>();
  // The close event arrives late. An instance already replaced no longer
  // listens, so it cannot close the dialog asked for after it.
  $effect(() => {
    const d = dlg!;
    const closed = () => onclose();
    d.showModal();
    d.addEventListener('close', closed);
    return () => d.removeEventListener('close', closed);
  });

  const id = $derived(ticket.id);
  // Only this dialog says why a delete was refused.
  $effect(() => (kind === 'delete' ? showing(repo, id, 'delete') : undefined));
  const lanes = $derived(giveBackLanes(ticket.panel.lanes, from));
  const to = $derived(startLane(lanes, pickedLane(repo, id, 'give-back', ticket.question)));
  const slot = $derived({ kind: 'new' as const, name: kind });
  const draft = $derived(draftOf(repo, id, keyOf(slot))); // none for delete
  const text = $derived(draft?.text ?? '');
  const busy = $derived(draft?.status === 'saving' || ((kind === 'delete' || kind === 'accept') && busyOf(repo, id, kind)));
  // Accept: nothing is ticked in advance.
  const open = $derived(confirms(ticket));
  let ticked = $state<string[]>([]);
  // A refusal from before the dialog is not this press's.
  let pressed = $state(false);
  let handle = $state('');

  const TITLES = { accept: 'Accept', 'give-back': 'Give back', reject: 'Reject', delete: 'Delete' };
  const type = (v: string) => drafts.type(repo, id, slot, v, '');
  const ready = $derived(
    kind === 'accept' ? true : kind === 'delete' ? handle.trim().toUpperCase() === ticket.handle.toUpperCase() : !!text.trim() && (kind === 'reject' || !!to),
  );

  async function go() {
    if (!ready || busy) return;
    if (kind === 'accept') {
      pressed = true;
      const picked = open.filter((i) => ticked.includes(tickKey(i))).map(({ n, text }) => ({ n, text }));
      if (await accept(repo, ticket, picked, from, shown, seen)) dlg?.close();
    } else if (kind === 'delete') {
      // Read before the await: this dialog may be gone after it.
      const at = repo;
      const of = id;
      const { ok, gone } = await remove(at, of, from, handle, seen);
      if (!ok) return;
      dlg?.close();
      if (gone) ongone(at, of);
    } else if (await (kind === 'reject' ? reject(repo, ticket, from, seen) : giveBack(repo, ticket, to, from, shown, seen))) dlg?.close();
  }
  function onkeydown(e: KeyboardEvent) {
    if (e.key !== 'Enter' || e.isComposing) return;
    if (kind === 'give-back' && !e.ctrlKey && !e.metaKey) return; // Enter is a new line there
    e.preventDefault();
    void go();
  }
  // A write under way cannot be called off, so nothing here may look like it.
  // On the window: with every box disabled the focus is no longer in the dialog.
  function hold(e: KeyboardEvent) {
    if (busy && e.key === 'Escape') e.preventDefault();
  }
  const error = $derived(
    kind === 'accept' ? (pressed ? refusalOf(repo, id, 'accept') : '')
    : kind === 'delete' ? refusalOf(repo, id, 'delete')
    : draft?.status === 'failed' ? draft.error : '',
  );
</script>

<svelte:window onkeydowncapture={hold} />

<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<dialog class="modal" use:closeBeside bind:this={dlg} aria-label="{TITLES[kind]} {ticket.handle}" aria-busy={busy} oncancel={(e) => busy && e.preventDefault()}>
  <h2>{TITLES[kind]} {ticket.handle}</h2>
  {#if kind === 'accept'}
    <p>Tick what you checked yourself. Accept records that you confirmed it.</p>
    {#each open as item (tickKey(item))}
      <label class="check">
        <input type="checkbox" value={tickKey(item)} bind:group={ticked} disabled={busy} />
        <span>{item.text}{#if item.proof}<small>{item.proof}</small>{/if}</span>
      </label>
    {/each}
  {:else if kind === 'give-back'}
    <label>Move to
      <select class="field" value={to} disabled={busy} onchange={(e) => pickLane(repo, id, 'give-back', ticket.question, e.currentTarget.value)}>
        {#if !to}<option value="">choose a lane</option>{/if}
        {#each lanes as l}<option value={l.id}>{l.name}</option>{/each}
      </select>
    </label>
    <label>What is still open
      <textarea class="field" rows="3" value={text} disabled={busy} use:autogrow={text} oninput={(e) => type(e.currentTarget.value)} {onkeydown}></textarea>
    </label>
  {:else if kind === 'reject'}
    <label>Reason to reject
      <input class="field" value={text} disabled={busy} placeholder="one line: why nobody will do this" oninput={(e) => type(e.currentTarget.value)} {onkeydown} />
    </label>
  {:else}
    <p>This removes the ticket for good.</p>
    <label>Type {ticket.handle} to delete
      <input class="field" bind:value={handle} disabled={busy} {onkeydown} />
    </label>
  {/if}
  {#if error}<p class="err" role="alert">{error}</p>{/if}
  <div class="row">
    <button class="btn ghost" disabled={busy} onclick={() => dlg?.close()}>Cancel</button>
    <button class="btn {kind === 'give-back' || kind === 'accept' ? 'primary' : 'bad'}" disabled={!ready || busy} onclick={go}>
      {kind === 'delete' ? 'Delete for good' : TITLES[kind]}
    </button>
  </div>
</dialog>

<style>
  dialog { width: min(28rem, calc(100vw - 2rem)); overflow-wrap: anywhere; }
  label { display: flex; flex-direction: column; gap: 4px; margin-bottom: 0.6rem; font-weight: 500; }
  textarea { resize: none; }
  .check { flex-direction: row; align-items: flex-start; gap: 8px; font-weight: normal; }
  .check input { flex: none; width: 18px; height: 18px; margin: 2px 0 0; }
  .check span { display: grid; min-width: 0; }
  .check small { color: var(--text2); }
  @media (max-width: 759px) {
    .check { min-height: 44px; }
  }
  p { margin: 0 0 0.6rem; }
  .err { color: var(--err-t); }
  .row { display: flex; justify-content: flex-end; gap: 8px; }
</style>
