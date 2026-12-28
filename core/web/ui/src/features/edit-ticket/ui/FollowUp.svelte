<script module lang="ts">
  import type { FullTicket } from '@/entities/ticket';
  import { drafts } from '../model/store.svelte';

  const slot = (name: string) => ({ kind: 'new' as const, name: `follow-up:${name}` });

  // The follow-up is a draft: nothing is written until Save.
  export function raiseFollowUp(repo: string, t: FullTicket) {
    const f = t.panel.follow_up;
    if (!f) return;
    const type = (name: string, v: string) => drafts.type(repo, t.id, slot(name), v, '');
    type('open', 'open');
    type('title', f.title);
    type('context', f.context);
    type('assignee', f.assignee);
  }
</script>

<script lang="ts">
  import { createTicket } from '../api/write';
  import { keyOf } from '../model/drafts';
  import { takes } from '../model/places';
  import { draftOf } from '../model/store.svelte';

  let { repo, stillOn, ticket, onopen }: {
    repo: string;
    // Whether the panel still names that ticket: asked after an await.
    stillOn: (repo: string, id: string) => boolean;
    ticket: FullTicket;
    onopen: (id: string) => void;
  } = $props();

  const id = $derived(ticket.id);

  const FIELDS = ['title', 'goal', 'context', 'assignee', 'dod'] as const;
  type Field = (typeof FIELDS)[number];
  const draft = (name: string) => draftOf(repo, id, keyOf(slot(name)));
  const open = $derived(draft('open'));
  const saving = $derived(open?.status === 'saving');
  const text = (f: Field) => draft(f)?.text ?? '';
  const type = (f: Field, v: string) => drafts.type(repo, id, slot(f), v, '');

  function discard() {
    for (const f of ['open', ...FIELDS]) drafts.discard(repo, id, keyOf(slot(f)));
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
    for (const f of FIELDS) drafts.discard(at, src, keyOf(slot(f)));
    // Only where the person still is: they may have gone on.
    if (stillOn(at, src)) onopen(made);
  }
</script>

{#if open && takes(ticket, 'follow-up')}
  <form class="follow" aria-label="Follow-up" onsubmit={(e) => e.preventDefault()}>
    <label>Title <input class="field" value={text('title')} disabled={saving} oninput={(e) => type('title', e.currentTarget.value)} /></label>
    <label>Goal <textarea class="field" rows="2" value={text('goal')} disabled={saving} oninput={(e) => type('goal', e.currentTarget.value)}></textarea></label>
    <label>Context <textarea class="field" rows="5" value={text('context')} disabled={saving} oninput={(e) => type('context', e.currentTarget.value)}></textarea></label>
    <label>Assignee <input class="field" value={text('assignee')} disabled={saving} oninput={(e) => type('assignee', e.currentTarget.value)} /></label>
    <label>Done when (one per line) <textarea class="field" rows="3" value={text('dod')} disabled={saving} oninput={(e) => type('dod', e.currentTarget.value)}></textarea></label>
    {#if open.status === 'failed'}<p class="err" role="alert">Not saved: {open.error}</p>{/if}
    <div class="row">
      <button class="btn primary" disabled={saving || !text('title').trim()} onclick={save}>Save follow-up</button>
      <button class="btn" disabled={saving} onclick={discard}>Discard</button>
    </div>
  </form>
{/if}

<style>
  .follow { display: grid; gap: 0.4rem; border: 1px solid var(--line2); border-radius: var(--r-box); padding: 0.75rem; }
  .follow label { display: grid; gap: 0.15rem; font-size: 0.85rem; color: var(--text2); }
  .follow label > * { color: var(--text); }
  .row { display: flex; gap: 8px; }
  .err { color: var(--err-t); font-size: 0.85rem; margin: 0; overflow-wrap: anywhere; }
</style>
