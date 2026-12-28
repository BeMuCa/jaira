<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import { fetchBoards, lanesOf, onBoard, settled, withBoard, type Board as ProjectBoard } from '@/entities/board';
  import { fetchEpics, type Epic } from '@/entities/epic';
  import { fetchTicket, fetchTickets, fetchUnassigned, type OpenTickets, type Ticket, type TicketDetail } from '@/entities/ticket';
  import { fetchSync, type SyncState } from '@/entities/sync';
  import { setLanes } from '@/entities/lane';
  import { withProject, type Project } from '@/entities/project';
  import { assignToEpic, removeFromEpic } from '@/features/assign-to-epic';
  import { closeEpic, reopenEpic } from '@/features/close-epic';
  import { createEpic } from '@/features/create-epic';
  import { setEpic, type EpicEdit } from '@/features/edit-epic';
  import { FilterBar, choices, epicPasses, fromQuery, matches, narrows, openOnly, toQuery, wantsFiled } from '@/features/filter-tickets';
  import { NewTicketForm } from '@/features/write-ticket';
  import { Board } from '@/widgets/board';
  import { EpicList } from '@/widgets/epic-list';
  import { UnassignedList } from '@/widgets/unassigned-list';
  import { SyncStatus } from '@/widgets/sync-status';
  import { TicketDetails } from '@/widgets/ticket-details';
  import * as Dialog from '@/shared/ui/dialog';
  import * as Tabs from '@/shared/ui/tabs';
  import { clock } from '@/shared/lib';
  import { tabOf, TABS } from '../model/tab';

  let { project, board = $bindable(), boards = $bindable() }: {
    project: Project;
    // The board shown, '' for all of them.
    board: string;
    // The names to choose from, as last read here.
    boards: string[];
  } = $props();

  // The server fetches once a minute; the page rereads on the same beat, so
  // what a teammate changed shows up without a reload.
  const REFRESH_MS = 60_000;
  // How often the page asks whether 'jaira web' still answers. Short, so a
  // page whose command is gone says so before anybody drags onto it.
  const HEARTBEAT_MS = 10_000;

  let allEpics = $state<Epic[]>([]);
  // The tickets of each tab, of every board, undefined until its first answer:
  // until then the page does not say there are none.
  let unassigned = $state<Ticket[]>();
  let opens = $state.raw<OpenTickets>();
  let known = $state.raw<ProjectBoard[]>([]);
  let tab = $state(tabOf(location.hash));
  let sync = $state<SyncState>({});
  let error = $state('');
  // When the page last failed to reach the command; null while it answers.
  let lostSince = $state<string | null>(null);
  let opened = $state<TicketDetail | null>(null);
  let isOpen = $state(false);
  // The filter starts from the address and is written back to it, so a link
  // opens the same list.
  let filter = $state(fromQuery(location.search));

  // Of the board shown from here on. An epic belongs to the project: it stays,
  // and its progress counts all of it; only its list is the board's.
  const lanes = $derived(lanesOf(known, board));
  $effect.pre(() => setLanes(lanes));
  const tickets = $derived(onBoard(opens?.tickets ?? [], board));
  const loose = $derived(onBoard(unassigned ?? [], board));
  const epics = $derived(allEpics.map((e) => ({ ...e, tickets: onBoard(e.tickets, board) })));
  const options = $derived(choices(tab === 'tickets' ? tickets : [...loose, ...epics.flatMap((e) => e.tickets)]));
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
  const shown = $derived(loose.filter((t) => matches(t, filter, keysOf.get(t.id))));
  const openFilter = $derived(openOnly(filter));
  const shownOpen = $derived(tickets.filter((t) => matches(t, openFilter, keysOf.get(t.id))));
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

  function writeAddress() {
    const q = withProject(withBoard(toQuery(filter), board), project.key);
    if (q !== location.search) history.replaceState(null, '', location.pathname + q + location.hash);
  }
  $effect(writeAddress);

  // Whether the server is asked for the filed tickets as well. Derived, so
  // only a change of the answer reloads, not every chip.
  const filed = $derived(wantsFiled(filter));

  // Loads at once, and again whenever that answer or the tab changes.
  $effect(() => {
    void filed;
    void tab;
    untrack(load);
  });

  // Loads overlap — the place filter, a tab, the minute's reload, a drop — and they need
  // not answer in order. Only the one started last may write the page, or a
  // slow answer to the filter's old places would put it back.
  let loads = 0;
  async function load() {
    const n = ++loads;
    try {
      // The epics on both tabs: the key filter reads them.
      const answers = await Promise.all([fetchEpics(), tab === 'tickets' ? fetchTickets() : fetchUnassigned(filed), fetchSync(), fetchBoards()]);
      if (n !== loads) return;
      [allEpics, , sync, known] = answers;
      if ('problems' in answers[1]) opens = answers[1];
      else unassigned = answers[1];
      boards = known.map((b) => b.name);
      board = settled(board, boards);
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
      isOpen = true;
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
    // Back may lead to an entry from before the filter: the filter stays, so
    // the address has to say it there too.
    // popstate: where the filter differs as well, no hashchange comes.
    const go = () => { tab = tabOf(location.hash); writeAddress(); };
    addEventListener('popstate', go);
    return () => {
      clearInterval(t);
      clearInterval(h);
      removeEventListener('popstate', go);
    };
  });
</script>

<h1 class="sr-only">Board</h1>
<!-- The tab stands in the address: Back leaves it, a link opens it. -->
<Tabs.Root bind:value={() => tab, (v) => (location.hash = v)} class="min-w-0 flex-1 gap-0" data-fill={tab === 'tickets' ? '' : undefined}>
<header class="flex flex-wrap items-center justify-between gap-x-4 gap-y-1">
  <Tabs.List aria-label="Views" class="max-md:w-full">
    {#each TABS as t (t.tab)}<Tabs.Trigger value={t.tab} class="md:px-3">{t.label}</Tabs.Trigger>{/each}
  </Tabs.List>
  <SyncStatus {sync} />
</header>
{#if lostSince}
  <p class="border-destructive text-destructive mt-4 rounded-lg border px-3 py-2" role="alert">
    jaira web has not answered since {clock(lostSince)} — is the command still running? What you see may be out of date; retrying every {HEARTBEAT_MS / 1000} s.
  </p>
{/if}
{#if tab !== 'new'}<FilterBar bind:filter lanes={options.lanes} tags={options.tags} people={options.people} keys={keyOptions} isOpenOnly={tab === 'tickets'} />{/if}
{#if error}<p class="text-destructive mt-3" role="alert">{error}</p>{/if}
<Tabs.Content tabindex={-1} value="tickets" class="mt-4 flex min-w-0 flex-col gap-2 text-[length:inherit]">
  {#if opens?.problems.length}
    <details class="text-destructive text-sm"><summary>Problems with ticket files: {opens.problems.length}. The list may be short.</summary>
      <ul>{#each opens.problems as p, i (i)}<li>{p}</li>{/each}</ul></details>
  {/if}
  {#if shownOpen.length > 0}
    {#key board}<Board project={project.key} {lanes} tickets={shownOpen} filter={narrows(openFilter) ? toQuery(openFilter) : ''} onopen={open} />{/key}
  {:else}
    <p class="text-muted-foreground">{!opens ? (error ? '' : 'Loading…') : narrows(openFilter) ? 'No open ticket matches the filter.' : opens.problems.length ? 'No open ticket could be read.' : board ? 'No open ticket on this board.' : 'No open ticket.'}</p>
  {/if}
</Tabs.Content>
<Tabs.Content tabindex={-1} value="epics" class="mx-auto mt-5 grid w-full max-w-7xl gap-6 text-[length:inherit] lg:grid-cols-2">
  <UnassignedList
    tickets={shown}
    empty={!unassigned ? (error ? '' : 'Loading…') : narrows(filter) ? 'No ticket in no epic matches the filter.' : board ? 'Every open ticket on this board belongs to an epic.' : 'Every open ticket belongs to an epic.'}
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
</Tabs.Content>
<Tabs.Content tabindex={-1} value="new" class="mt-5 w-full max-w-3xl text-[length:inherit]">
  <NewTicketForm {board} isShown={tab === 'new'} oncreated={load} onopen={open} />
</Tabs.Content>
</Tabs.Root>

<Dialog.Root bind:open={isOpen}>
  {#if opened}
    <Dialog.Content showCloseButton={false} class="grid-cols-1 pt-0 sm:max-w-3xl">
      {#key opened}<TicketDetails ticket={opened} onclose={() => (isOpen = false)} onchanged={load} />{/key}
    </Dialog.Content>
  {/if}
</Dialog.Root>
