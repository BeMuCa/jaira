<script lang="ts">
  // What moves a ticket on or off the board: accept, follow-up, reject,
  // archive, file away, delete and restore. Each is offered where the API
  // takes it, and a refusal shows beside its button.
  import type { FullTicket } from '@/entities/ticket';
  import { createTicket, send } from '../api/write';
  import { keyOf } from '../model/drafts';
  import { takes } from '../model/places';
  import { act, busyOf, draftOf, drafts, post, refusalOf, unqueuedOf } from '../model/store.svelte';
  import NewText from './NewText.svelte';

  let { repo, address, ticket, onopen, onclose }: {
    repo: string;
    // The ticket the address names now, '' when the panel is closed: the id or
    // the handle. After an await only this says where the person is; `ticket`
    // is empty once a live update has taken it away.
    address: string;
    ticket: FullTicket;
    onopen: (id: string) => void;
    onclose: () => void;
  } = $props();

  const p = $derived(ticket.panel);
  const id = $derived(ticket.id);
  const busy = (name: string) => busyOf(repo, id, name);
  const NAMES = ['accept', 'archive', 'logbook', 'delete', 'restore'];
  const errors = $derived(NAMES.map((n) => refusalOf(repo, id, n)).filter(Boolean));

  // Accept, File away and Archive: not while typed text would be left behind.
  // repo and id are the ones at the click, as post takes them.
  const close = (repo: string, id: string, name: string, path: string, body?: unknown) =>
    act(repo, id, name, () => {
      drafts.requireSaved(repo, id);
      return send(repo, id, 'POST', path, body);
    });

  const stillOn = (at: string, of: string) => repo === at && !!address && of.endsWith(address.toUpperCase());

  // The follow-up is a draft: nothing is written until Save.
  const FOLLOW = ['title', 'goal', 'context', 'assignee', 'dod'] as const;
  type Field = (typeof FOLLOW)[number];
  const slot = (name: string) => ({ kind: 'new' as const, name: `follow-up:${name}` });
  const draft = (name: string) => draftOf(repo, id, keyOf(slot(name)));
  const open = $derived(draft('open'));
  const saving = $derived(open?.status === 'saving');
  const text = (f: Field) => draft(f)?.text ?? '';
  const type = (f: Field, v: string) => drafts.type(repo, id, slot(f), v, '');

  function raise() {
    const f = p.follow_up;
    if (!f) return;
    drafts.type(repo, id, slot('open'), 'open', '');
    type('title', f.title);
    type('context', f.context);
    type('assignee', f.assignee);
  }
  function discard() {
    for (const f of ['open', ...FOLLOW]) drafts.discard(repo, id, keyOf(slot(f)));
  }
  async function save() {
    const at = repo;
    const src = id;
    const body = {
      title: text('title'), goal: text('goal'), context: text('context'), assignee: text('assignee'),
      // The ticket's own board: follow_up is gone once it left the sign-off lane.
      dod: text('dod').split('\n').filter((l) => l.trim()), follows: src, board: ticket.board ?? '',
    };
    let made = '';
    const ok = await drafts.submit(at, src, keyOf(slot('open')), async () => {
      const t = await createTicket(at, body);
      made = t.id;
      return t;
    });
    if (!ok) return;
    for (const f of FOLLOW) drafts.discard(at, src, keyOf(slot(f)));
    // Only where the person still is: they may have gone on.
    if (stillOn(at, src)) onopen(made);
  }

  let handle = $state('');
  let deleting = $state(false);
  async function remove() {
    const at = repo;
    const src = id;
    const confirm = handle;
    const ok = await act(at, src, 'delete', () => send(at, src, 'DELETE', '', { confirm }));
    if (!ok) return;
    for (const d of drafts.list(at, src)) drafts.discard(at, src, d.key);
    // A delete that could not be queued leaves the ticket on its ref: the panel
    // stays, shows it from there and says why.
    if (stillOn(at, src) && !unqueuedOf(at, src).some(([milestone]) => !milestone)) onclose();
  }
</script>

<section aria-label="Actions">
  <h3>Actions</h3>
  <div class="row">
    {#if p.accept_to && takes(ticket, 'move')}
      <button class="primary" disabled={busy('accept')} onclick={() => close(repo, id, 'accept', '/move', { to: p.accept_to, from: ticket.status })}>Accept</button>
    {/if}
    {#if p.follow_up && takes(ticket, 'follow-up') && !open}
      <button onclick={raise}>Raise follow-up</button>
    {/if}
    {#if p.terminal && takes(ticket, 'archive')}
      <button disabled={busy('logbook')} onclick={() => close(repo, id, 'logbook', '/logbook')}>File away</button>
    {/if}
    {#if takes(ticket, 'archive')}
      <button disabled={busy('archive')} onclick={() => close(repo, id, 'archive', '/archive')}>Archive</button>
    {/if}
    {#if takes(ticket, 'delete')}
      <button class="danger" aria-expanded={deleting} onclick={() => ((deleting = !deleting), (handle = ''))}>Delete…</button>
    {/if}
    {#if takes(ticket, 'restore')}
      <button disabled={busy('restore')} onclick={() => post(repo, id, 'restore', '/restore')}>Restore</button>
    {/if}
  </div>
  {#each errors as e}<p class="err" role="alert">{e}</p>{/each}

  {#if deleting && takes(ticket, 'delete')}
    <div class="row">
      <input aria-label="Type {ticket.handle} to delete" placeholder="type {ticket.handle} to delete" bind:value={handle} />
      <button class="danger" disabled={handle.trim().toUpperCase() !== ticket.handle.toUpperCase() || busy('delete')} onclick={remove}>Delete for good</button>
    </div>
  {/if}

  {#if takes(ticket, 'reject')}
    <div class="row">
      <NewText {repo} {id} name="reject" label="Reason to reject" placeholder="one line: why nobody will do this" button="Reject"
        send={(r, i, why) => {
          drafts.requireSaved(r, i, keyOf({ kind: 'new', name: 'reject' }));
          return send(r, i, 'POST', '/reject', { why });
        }} />
    </div>
  {/if}

  {#if open && takes(ticket, 'follow-up')}
    <form class="follow" aria-label="Follow-up" onsubmit={(e) => e.preventDefault()}>
      <label>Title <input value={text('title')} disabled={saving} oninput={(e) => type('title', e.currentTarget.value)} /></label>
      <label>Goal <textarea rows="2" value={text('goal')} disabled={saving} oninput={(e) => type('goal', e.currentTarget.value)}></textarea></label>
      <label>Context <textarea rows="5" value={text('context')} disabled={saving} oninput={(e) => type('context', e.currentTarget.value)}></textarea></label>
      <label>Assignee <input value={text('assignee')} disabled={saving} oninput={(e) => type('assignee', e.currentTarget.value)} /></label>
      <label>Done when (one per line) <textarea rows="3" value={text('dod')} disabled={saving} oninput={(e) => type('dod', e.currentTarget.value)}></textarea></label>
      {#if open.status === 'failed'}<p class="err" role="alert">Not saved: {open.error}</p>{/if}
      <div class="row">
        <button class="primary" disabled={saving || !text('title').trim()} onclick={save}>Save follow-up</button>
        <button disabled={saving} onclick={discard}>Discard</button>
      </div>
    </form>
  {/if}
</section>

<style>
  h3 { margin: 1.1rem 0 0.35rem; font-size: 0.8rem; font-weight: 650; color: var(--muted); text-transform: uppercase; letter-spacing: 0.03em; }
  .row { display: flex; flex-wrap: wrap; gap: 0.4rem; align-items: flex-start; margin-bottom: 0.4rem; }
  button { border: 1px solid var(--line); border-radius: 4px; background: none; padding: 0.2rem 0.6rem; }
  button:hover:enabled { background: var(--hover); }
  button:disabled { color: var(--muted); cursor: default; }
  .primary:enabled { border-color: var(--accent); color: var(--accent); }
  .danger:enabled { color: var(--error); }
  input, textarea { font: inherit; color: inherit; background: var(--well); border: 1px solid var(--line); border-radius: var(--radius-sm); padding: 0.25rem 0.4rem; }
  .follow { display: grid; gap: 0.4rem; border: 1px solid var(--line); border-radius: var(--radius-sm); padding: 0.6rem; }
  .follow label { display: grid; gap: 0.15rem; font-size: 0.85rem; color: var(--muted); }
  .follow label > * { color: var(--text); }
  .err { color: var(--error); font-size: 0.85rem; margin: 0.2rem 0; overflow-wrap: anywhere; }
</style>
