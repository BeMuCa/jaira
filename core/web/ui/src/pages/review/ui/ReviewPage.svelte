<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import { fetchEpics, type Epic } from '@/entities/epic';
  import { fetchTicket, fetchUnassigned, type Ticket, type TicketDetail } from '@/entities/ticket';
  import { fetchSync, type SyncState } from '@/entities/sync';
  import { fetchLanes, setLanes } from '@/entities/lane';
  import { projectHref, withProject, type Project } from '@/entities/project';
  import { assignToEpic, removeFromEpic } from '@/features/assign-to-epic';
  import { closeEpic, reopenEpic } from '@/features/close-epic';
  import { createEpic } from '@/features/create-epic';
  import { setEpic, type EpicEdit } from '@/features/edit-epic';
  import { FilterBar, choices, epicPasses, fromQuery, matches, narrows, toQuery, wantsFiled } from '@/features/filter-tickets';
  import { EpicList } from '@/widgets/epic-list';
  import { UnassignedList } from '@/widgets/unassigned-list';
  import { SyncStatus } from '@/widgets/sync-status';
  import { TicketDetails } from '@/widgets/ticket-details';
  import { clock } from '@/shared/lib';

  let { project }: { project: Project } = $props();

  // The server fetches once a minute; the page rereads on the same beat, so
  // what a teammate changed shows up without a reload.
  const REFRESH_MS = 60_000;
  // How often the page asks whether 'jaira web' still answers. Short, so a
  // page whose command is gone says so before anybody drags onto it.
  const HEARTBEAT_MS = 10_000;

  let epics = $state<Epic[]>([]);
  let unassigned = $state<Ticket[]>([]);
  let sync = $state<SyncState>({});
  let error = $state('');
  // When the page last failed to reach the command; null while it answers.
  let lostSince = $state<string | null>(null);
  let opened = $state<TicketDetail | null>(null);
  let dialog = $state<HTMLDialogElement>();
  // The filter starts from the address and is written back to it, so a link
  // opens the same list.
  let filter = $state(fromQuery(location.search));

  const options = $derived(choices([...unassigned, ...epics.flatMap((e) => e.tickets)]));
  // The keys a ticket carries are those of every epic counting it, closed
  // ones too: the key asks what was done for a task, not what is open.
  const keysOf = $derived.by(() => {
    const m = new Map<string, string[]>();
    for (const e of epics) {
      const keys = (e.external ?? []).map((x) => x.key);
      for (const t of e.tickets) m.set(t.id, [...(m.get(t.id) ?? []), ...keys]);
    }
    return m;
  });
  // One option per key, in the case it was first written in.
  const keyOptions = $derived.by(() => {
    const seen = new Map<string, string>();
    for (const e of epics) for (const x of e.external ?? []) if (!seen.has(x.key.toUpperCase())) seen.set(x.key.toUpperCase(), x.key);
    return [...seen.values()].sort((a, b) => a.localeCompare(b));
  });
  const shown = $derived(unassigned.filter((t) => matches(t, filter, keysOf.get(t.id))));
  // An epic none of whose tickets match has nothing to show while a filter
  // narrows the page; unfiltered, every epic stays, empty ones too. A key
  // filter shows the epics carrying the key, not every epic sharing a ticket
  // with one.
  const shownEpics = $derived(
    epics
      .filter((e) => epicPasses((e.external ?? []).map((x) => x.key), filter))
      .map((e) => ({ ...e, tickets: e.tickets.filter((t) => matches(t, filter, keysOf.get(t.id))) }))
      .filter((e) => !narrows(filter) || e.tickets.length > 0),
  );

  $effect(() => {
    const q = withProject(toQuery(filter), project.key);
    if (q !== location.search) history.replaceState(null, '', location.pathname + q + location.hash);
  });

  // Whether the server is asked for the filed tickets as well. Derived, so
  // only a change of the answer reloads, not every chip.
  const filed = $derived(wantsFiled(filter));

  // Loads at once, and again whenever that answer changes.
  $effect(() => {
    void filed;
    untrack(load);
  });

  // Loads overlap — the place filter, the minute's reload, a drop — and they need
  // not answer in order. Only the one started last may write the page, or a
  // slow answer to the filter's old places would put it back.
  let loads = 0;
  async function load() {
    const n = ++loads;
    try {
      const answers = await Promise.all([fetchEpics(), fetchUnassigned(filed), fetchSync(), fetchLanes()]);
      if (n !== loads) return;
      [epics, unassigned, sync] = answers;
      setLanes(answers[3]);
      error = '';
    } catch (e) {
      if (n === loads) error = (e as Error).message;
    }
  }

  // A write that failed still reloads: half of a move may have landed, and
  // the page has to show where the ticket actually is beside the message.
  async function change(write: () => Promise<SyncState>) {
    let failed = '';
    try {
      sync = await write();
    } catch (e) {
      failed = (e as Error).message;
    }
    await load();
    if (failed) error = failed;
  }

  async function create(name: string, title: string, description: string) {
    sync = await createEpic(name, title, description);
    await load();
  }

  // A refused edit reloads as well: a 409 means somebody else changed the
  // epic, and the page should show what it says now behind the open form.
  async function edit(name: string, e: EpicEdit) {
    try {
      sync = await setEpic(name, e);
    } finally {
      await load();
    }
  }

  async function open(id: string) {
    try {
      opened = await fetchTicket(id);
      dialog?.showModal();
    } catch (e) {
      error = (e as Error).message;
    }
  }

  // On the way back the page rereads everything: what it shows is from
  // before the gap, and the command may be a new one on a fresh board. So it
  // does after every fetch the command made since the last beat, the first
  // one included: what the fetch brought — a teammate's sorting, a person
  // renamed — shows within a beat instead of waiting for the next minute's
  // reread.
  async function heartbeat() {
    const fetched = sync.last_fetch;
    try {
      sync = await fetchSync();
    } catch {
      lostSince ??= new Date().toISOString();
      return;
    }
    if (lostSince) {
      lostSince = null;
      await load();
    } else if (sync.last_fetch !== fetched) {
      await load();
    }
  }

  onMount(() => {
    const t = setInterval(load, REFRESH_MS);
    const h = setInterval(heartbeat, HEARTBEAT_MS);
    return () => {
      clearInterval(t);
      clearInterval(h);
    };
  });
</script>

<header class="top">
  <h1>jaira</h1>
  <a href={projectHref('/waiting', project.key)}>Waiting for me</a>
  <SyncStatus {sync} />
</header>
{#if lostSince}
  <p class="lost" role="alert">
    jaira web has not answered since {clock(lostSince)} — is the command still running? What you see may be out of date; retrying every {HEARTBEAT_MS / 1000} s.
  </p>
{/if}
<FilterBar bind:filter lanes={options.lanes} tags={options.tags} people={options.people} keys={keyOptions} />
{#if error}<p class="error" role="alert">{error}</p>{/if}
<main>
  <UnassignedList
    tickets={shown}
    empty={narrows(filter) ? 'No ticket in no epic matches the filter.' : 'Every open ticket belongs to an epic.'}
    onopen={open}
    onremove={(epic, id) => change(() => removeFromEpic(epic, id))}
  />
  <EpicList
    epics={shownEpics}
    expanded={narrows(filter)}
    onopen={open}
    oncreate={create}
    onedit={edit}
    onassign={(epic, id, from, force) => change(() => assignToEpic(epic, id, from, force))}
    onclose={(epic, force) => change(() => closeEpic(epic, force))}
    onreopen={(epic) => change(() => reopenEpic(epic))}
    onremove={(epic, id) => change(() => removeFromEpic(epic, id))}
  />
</main>

<dialog bind:this={dialog} onclose={() => (opened = null)}>
  {#if opened}
    <TicketDetails ticket={opened} onclose={() => dialog?.close()} />
  {/if}
</dialog>

<style>
  .top { display: flex; justify-content: space-between; align-items: center; gap: 1rem; flex-wrap: wrap; }
  h1 { margin: 0; font-size: 1.25rem; }
  .top a { margin-right: auto; padding: 0.7rem 0.25rem; color: var(--accent); }
  main { display: grid; grid-template-columns: 1fr 1fr; gap: 1.5rem; margin-top: 1rem; }
  @media (max-width: 720px) { main { grid-template-columns: 1fr; } }
  .error { color: var(--error); }
  .lost {
    margin: 1rem 0 0;
    padding: 0.6rem 0.9rem;
    color: var(--error);
    border: 1px solid var(--error);
    border-radius: 8px;
  }
  dialog {
    width: min(48rem, calc(100vw - 2rem));
    max-height: calc(100vh - 4rem);
    padding: 1rem 1.25rem;
    color: inherit;
    background: var(--panel);
    border: 1px solid var(--line);
    border-radius: 10px;
  }
  dialog::backdrop { background: rgb(0 0 0 / 0.4); }
</style>
