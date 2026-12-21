<script lang="ts">
  // The ticket's tags, milestones, epics and claim, as rows of the panel's
  // field list.
  import type { BoardData } from '@/entities/board';
  import { slots } from '@/entities/board';
  import type { Epic } from '@/entities/epic';
  import type { FullTicket } from '@/entities/ticket';
  import Picker from '@/shared/ui/Picker.svelte';
  import { epicMember, epicsOf, send } from '../api/write';
  import { takes } from '../model/places';
  import { act, notices, refusalOf, under } from '../model/store.svelte';

  let { repo, ticket, data }: { repo: string; ticket: FullTicket; data: BoardData } = $props();

  let epics = $state<Epic[]>([]);
  let epicsError = $state('');
  let loads = 0;
  function loadEpics(at: string) {
    const mine = ++loads;
    epicsOf<Epic[]>(at).then(
      (e) => mine === loads && ((epics = e), (epicsError = '')),
      (e) => mine === loads && (epicsError = e.message),
    );
  }
  // A change on the board (another session, the CLI) replaces data.
  $effect(() => {
    void data;
    void ticket.version;
    loadEpics(repo);
  });

  // The card's colours; light-dark() follows the theme's color-scheme.
  const colour = (n: number | undefined) => {
    const s = slots([n])[0];
    return s ? `light-dark(${s.light}, ${s.dark})` : undefined;
  };
  const busy = (name: string) => !!under[`${repo}/${ticket.id}/${name}`];
  const err = (name: string) => refusalOf(repo, ticket.id, name);
  // Bound at the click: the write runs in line, maybe after another ticket is open.
  function post(name: string, path: string, body?: unknown) {
    const at = repo;
    const of = ticket.id;
    return act(at, of, name, () => send(at, of, 'POST', path, body));
  }

  // Most used on the open tickets first.
  const tagRows = $derived.by(() => {
    const open = new Set(data.lanes.filter((l) => l.kind !== 'terminal').map((l) => l.id));
    const used: Record<string, number> = {};
    for (const [lane, list] of Object.entries(data.tickets)) {
      if (open.has(lane)) for (const t of list) for (const g of t.tags ?? []) used[g] = (used[g] ?? 0) + 1;
    }
    const names = new Set([...Object.keys(data.tags), ...(ticket.tags ?? [])]);
    return [...names]
      .sort((a, b) => (used[b] ?? 0) - (used[a] ?? 0) || a.localeCompare(b))
      .map((n) => ({ id: n, label: n, on: !!ticket.tags?.includes(n), colour: colour(data.tags[n]) }));
  });
  const milestoneRows = $derived(
    data.milestones.map((m) => ({ id: m.id, label: m.name, on: !!m.members?.includes(ticket.id), colour: colour(m.colour) })),
  );
  const epicRows = $derived(
    epics.flatMap((e) => {
      const t = e.tickets.find((t) => t.id === ticket.id);
      if (e.closed && !t) return [];
      const fixed = t && !t.direct ? `Counted through ${t.via ?? 'a follow-up'}; take that one out instead.` : undefined;
      return [{ id: e.name, label: e.name, on: !!t, fixed }];
    }),
  );

  async function epic(name: string, on: boolean) {
    const at = repo;
    const of = ticket.id;
    const taken = await act(at, of, 'epics', async () => {
      const r = await epicMember(at, name, of, on);
      // Written, so the box keeps it; only the push is owed.
      if (r.push_error) notices[`${at}/${of}`] = `Saved here, not pushed yet: ${r.push_error}`;
    });
    loadEpics(at);
    return taken;
  }
  const claim = $derived(ticket.panel.claim);
</script>

<dt>tags</dt>
<dd>
  <Picker label="tags" rows={tagRows} create readonly={!takes(ticket, 'tags')} busy={busy('tags')}
    onpick={(n, on) => post('tags', '/tags', on ? { add: [n] } : { remove: [n] })} />
  {#if err('tags')}<span class="err">{err('tags')}</span>{/if}
</dd>
<dt>milestones</dt>
<dd>
  <Picker label="milestones" rows={milestoneRows} readonly={!takes(ticket, 'milestones')} busy={busy('milestones')}
    onpick={(m, on) => post('milestones', '/milestones', on ? { add: [m] } : { remove: [m] })} />
  {#if err('milestones')}<span class="err">{err('milestones')}</span>{/if}
</dd>
<dt>epics</dt>
<dd>
  <Picker label="epics" rows={epicRows} readonly={!takes(ticket, 'epics')} busy={busy('epics')} onpick={epic} />
  {#if err('epics') || epicsError}<span class="err">{err('epics') || epicsError}</span>{/if}
</dd>
<dt>claim</dt>
<dd>
  <span>{claim.by ? `${claim.mine ? 'this page' : claim.by}${claim.live ? '' : ' (expired)'}` : 'nobody'}</span>
  {#if takes(ticket, 'claim')}
    {#if claim.mine || (claim.by && !claim.live)}
      <button disabled={busy('claim')} onclick={() => post('claim', '/release')}>Release</button>
    {/if}
    {#if !claim.live}
      <button disabled={busy('claim')} onclick={() => post('claim', '/claim')}>Claim</button>
    {/if}
  {/if}
  {#if err('claim')}<span class="err">{err('claim')}</span>{/if}
</dd>

<style>
  dt { color: var(--muted); }
  dd { margin: 0; min-width: 0; display: flex; flex-wrap: wrap; align-items: baseline; gap: 0.25rem 0.5rem; overflow-wrap: anywhere; }
  button { border: 1px solid var(--line); border-radius: 4px; background: none; padding: 0 0.45rem; font-size: 0.8rem; }
  button:hover { background: var(--hover); }
  .err { color: var(--error); font-size: 0.85rem; flex-basis: 100%; }
</style>
