<script lang="ts">
  import { onMount, tick, untrack } from 'svelte';
  import { BoardSwitch, fetchBoards, lanesOf, onBoard, settled, type BoardLanes } from '@/entities/board';
  import { fetchEpics, type Epic } from '@/entities/epic';
  import { fetchUnassigned, type Ticket } from '@/entities/ticket';
  import { fetchSync, type SyncState } from '@/entities/sync';
  import { setLanes } from '@/entities/lane';
  import { assignToEpic, removeFromEpic } from '@/features/assign-to-epic';
  import { closeEpic, reopenEpic } from '@/features/close-epic';
  import { forgetFresh, fresh } from '@/features/create-epic';
  import { setEpic, type EpicEdit } from '@/features/edit-epic';
  import { FiltersMenu, choices, epicPasses, fromQuery, matches, narrows, toQuery, wantsFiled } from '@/features/filter-tickets';
  import { EpicList } from '@/widgets/epic-list';
  import { UnassignedList } from '@/widgets/unassigned-list';
  import { SyncStatus } from '@/widgets/sync-status';
  import { HttpError } from '@/shared/api';
  import { clock } from '@/shared/lib';

  // The server fetches once a minute; the page rereads on the same beat, so
  // what a teammate changed shows up without a reload.
  const REFRESH_MS = 60_000;
  // How often the page asks whether 'jaira web' still answers. Short, so a
  // page whose command is gone says so before anybody drags onto it.
  const HEARTBEAT_MS = 10_000;

  // The repository of the sidebar: the page is keyed on it, so switching the
  // repo mounts a fresh page. rev changes whenever the live board data does (a
  // ticket moved, a lane changed), which moves what an epic counts. asked is
  // the board in the address, '' for all of them.
  let { repo, rev, board: asked, onboard, onopen }: {
    repo: string; rev: unknown; board: string; onboard: (board: string) => void; onopen: (id: string) => void;
  } = $props();

  // Of every board, as read.
  let allEpics = $state<Epic[]>([]);
  let allLoose = $state<Ticket[]>([]);
  let known = $state.raw<BoardLanes[]>([]);
  let sync = $state<SyncState>({});
  let error = $state('');
  // When the page last failed to reach the command; null while it answers.
  let lostSince = $state<string | null>(null);
  // The filter starts from the address and is written back to it, so a link
  // opens the same list.
  let filter = $state(fromQuery(location.search));

  // Of the board shown from here on. An epic belongs to the repository: it
  // stays, and its progress counts all of it; only its list is the board's.
  const names = $derived(known.map((b) => b.name));
  const board = $derived(settled(asked, names));
  $effect.pre(() => {
    if (known.length) setLanes(lanesOf(known, board));
  });
  const unassigned = $derived(onBoard(allLoose, board));
  const epics = $derived(
    allEpics.map((e) => {
      const tickets = onBoard(e.tickets, board);
      return { ...e, tickets, elsewhere: e.tickets.length - tickets.length };
    }),
  );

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
  // with one. An epic just created stays whatever the filter says.
  const isFresh = (name: string) => fresh.made.some((m) => m.repo === repo && m.name === name);
  const shownEpics = $derived(
    epics
      .filter((e) => isFresh(e.name) || epicPasses((e.external ?? []).map((x) => x.key), filter))
      .map((e) => {
        const tickets = e.tickets.filter((t) => matches(t, filter, keysOf.get(t.id)));
        return { ...e, tickets, hidden: e.tickets.length - tickets.length };
      })
      .filter((e) => isFresh(e.name) || !narrows(filter) || e.tickets.length > 0),
  );

  // The filter as this page last saw it: a change from here on is the person's.
  let seen = untrack(() => toQuery(filter));
  $effect(() => {
    const q = toQuery(filter);
    if (q !== seen) untrack(forgetFresh);
    seen = q;
    if (q !== location.search) history.replaceState(null, '', location.pathname + q + location.hash);
  });

  // Whether the server is asked for the filed tickets as well. Derived, so
  // only a change of the answer reloads, not every chip.
  const filed = $derived(wantsFiled(filter));

  // Loads at once, and again whenever that answer or the board changes.
  $effect(() => {
    void filed;
    void rev;
    untrack(load);
  });
  // An epic was just created here; load() clears the mark, which reads nothing.
  $effect(() => {
    if (fresh.scroll) untrack(load);
  });

  // Loads overlap — the place filter, the minute's reload, a drop — and they need
  // not answer in order. Only the one started last may write the page, or a
  // slow answer to the filter's old places would put it back.
  let loads = 0;
  // Set when the page closes: a load still in flight must not write the shared
  // lane colours of whatever view or repo came after it.
  let gone = false;
  async function load() {
    const n = ++loads;
    try {
      const answers = await Promise.all([fetchEpics(repo), fetchUnassigned(repo, filed), fetchSync(repo), fetchBoards(repo)]);
      if (n !== loads || gone) return;
      [allEpics, allLoose, sync, known] = answers;
      error = '';
      if (fresh.scroll?.repo === repo) {
        const { name } = fresh.scroll;
        await tick();
        const el = document.querySelector(`[data-epic="${CSS.escape(name)}"]`);
        el?.scrollIntoView({ block: 'nearest' });
        if (el) fresh.scroll = null;
      }
    } catch (e) {
      if (n === loads && !gone) error = (e as Error).message;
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

  // A refused edit reloads as well: a 409 means somebody else changed the
  // epic, and the page should show what it says now behind the open form.
  async function edit(name: string, e: EpicEdit) {
    try {
      sync = await setEpic(repo, name, e);
    } finally {
      await load();
    }
  }

  // On the way back the page rereads everything: what it shows is from
  // before the gap, and the command may be a new one on a fresh board. So it
  // does after every fetch the command made since the last beat, the first
  // one included: what the fetch brought — a teammate's sorting, a person
  // renamed — shows within a beat instead of waiting for the next minute's
  // reread.
  // The message the last beat left in error, so a good beat clears that one
  // and not the message of a failed write.
  let beatError = '';
  async function heartbeat() {
    const fetched = sync.last_fetch;
    try {
      sync = await fetchSync(repo);
    } catch (e) {
      // An HTTP error is an answer: the command runs and says what is wrong.
      if (e instanceof HttpError) {
        // Contact is back, so the page rereads first; the message goes on after
        // it, as a successful load clears error.
        if (lostSince) {
          lostSince = null;
          await load();
        }
        // The slot is shared with a failed write: the beat takes it only when
        // it is free or already the beat's own, never over a write's message.
        if (!error || error === beatError) beatError = error = `jaira web answered ${e.status}: ${e.message}`;
      } else {
        lostSince ??= new Date().toISOString();
      }
      return;
    }
    if (error === beatError) error = '';
    beatError = '';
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
      gone = true;
      clearInterval(t);
      clearInterval(h);
    };
  });
</script>

<div class="page">
  <div class="bar">
    <div class="choose">
      <BoardSwitch boards={names} {board} onpick={onboard} />
      <FiltersMenu bind:filter lanes={options.lanes} tags={options.tags} people={options.people} keys={keyOptions} />
    </div>
    <SyncStatus {sync} />
  </div>
  {#if lostSince}
    <p class="lost" role="alert">
      jaira web has not answered since {clock(lostSince)} — is the command still running? What you see may be out of date; retrying every {HEARTBEAT_MS / 1000} s.
    </p>
  {/if}
  {#if error}<p class="error" role="alert">{error}</p>{/if}
  <div class="cols">
    <UnassignedList
      tickets={shown}
      empty={narrows(filter) ? 'No ticket in no epic matches the filter.' : `Every open ticket${board && ' of this board'} belongs to an epic.`}
      {onopen}
      onremove={(epic, id) => change(() => removeFromEpic(repo, epic, id))}
    />
    <EpicList
      {repo}
      epics={shownEpics}
      expanded={narrows(filter)}
      {onopen}
      onedit={edit}
      onassign={(epic, id, from, force) => change(() => assignToEpic(repo, epic, id, from, force))}
      onclose={(epic, force) => change(() => closeEpic(repo, epic, force))}
      onreopen={(epic) => change(() => reopenEpic(repo, epic))}
      onremove={(epic, id) => change(() => removeFromEpic(repo, epic, id))}
    />
  </div>
</div>

<style>
  .page { padding: 4px 20px 40px; }
  .bar { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 8px 16px; margin-bottom: 16px; }
  .choose { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; }
  .cols { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 24px; align-items: start; }
  @media (max-width: 1179px) { .cols { grid-template-columns: minmax(0, 1fr); } }
  @media (max-width: 759px) { .page { padding: 4px 12px 24px; } }
  .error { color: var(--err-t); }
  .lost {
    margin: 0 0 0.9rem;
    padding: 0.6rem 0.9rem;
    color: var(--err-t);
    border: 1px solid var(--err-t);
    border-radius: 12px;
  }
</style>
