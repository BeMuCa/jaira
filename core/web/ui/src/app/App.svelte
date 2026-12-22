<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import { EpicsPage } from '@/pages/epics';
  import { BellButton, notify, toggle as toggleNotify, watch as watchNotify } from '@/features/notify';
  import { NotesPage, release, UpdatePill, watchRelease } from '@/features/release-notes';
  import { BoardPage } from '@/pages/board';
  import { RoadmapPage, withMilestone } from '@/pages/roadmap';
  import { SettingsPage } from '@/pages/settings';
  import { Sidebar } from '@/widgets/sidebar';
  import { Header } from '@/widgets/header';
  import { PanelSlot } from '@/widgets/panel-slot';
  import { TicketPanel } from '@/widgets/ticket-panel';
  import { SessionsStrip } from '@/widgets/sessions-strip';
  import { isOpen, loadPanel, panel } from '@/entities/ticket';
  import { columns, cursor } from '@/entities/board';
  import { create, DraftForm, openBox, settle, undo, unsaved, watchSends as watchDraftSends, watchTyped, type Draft } from '@/features/create-ticket';
  import { draftsOf, sending, Unqueued } from '@/features/edit-ticket';
  import { watchSends as watchMoveSends } from '@/features/move-ticket';
  import { rows, TickPicker } from '@/features/filter-board';
  import { SearchDialog, type Hit } from '@/features/global-search';
  import { KeyMap } from '@/widgets/key-map';
  import { setTerm, splitTerm } from '@/shared/lib/filterterm';
  import { neighbour } from '@/shared/lib/neighbour';
  import { correction, correctionNotice, repoListState } from '@/shared/lib/live';
  import { globalKey, KEYS, searchKey } from '@/shared/lib/keys';
  import type { View } from '@/shared/lib/route';
  import { layout, setPanelW, toggleRail } from './model/layout.svelte';
  import { install, installApp } from './model/install.svelte';
  import { go, route } from './model/route.svelte';
  import { shell } from './model/shell.svelte';
  import { live, pause, refresh, resume, select, start } from './model/store.svelte';
  import { setMode, theme } from './model/theme.svelte';

  onMount(start);

  // The address is the source of truth: whatever it says is what the store is
  // asked for. The store answers with what actually exists...
  $effect(() => {
    select(route.repo, route.board, route.q);
  });
  // ...and when that differs (repo removed, board unknown) the address is
  // corrected in place, without a history entry.
  $effect(() => {
    const want = untrack(() => ({ repo: route.repo, board: route.board }));
    const fix = correction($state.snapshot(live), want);
    if (fix) {
      untrack(() => {
        shell.notice = correctionNotice(fix, want) || shell.notice;
        go(fix, true);
      });
    }
  });

  // A release nobody read yet opens the notes, once per page load.
  let notesOpened = false;
  $effect(() => {
    const repo = live.repo;
    if (!repo) return;
    return watchRelease(repo, () => {
      if (notesOpened) return;
      notesOpened = true;
      untrack(() => go({ view: 'notes' }));
    });
  });
  // A ticket that comes to need a person raises one browser notification.
  $effect(() => {
    const { repo, board, data } = live;
    untrack(() => watchNotify(repo, board, data, (r, b, id) => go({ repo: r, board: b, ticket: id })));
  });

  const repoInfo = $derived(live.repos.find((r) => r.key === live.repo));
  const listState = $derived(repoListState(live));
  const lanes = $derived(live.data?.lanes ?? []);
  const same = (x: { id: string; handle: string }) => isOpen(x, route.ticket, panel);
  const ticket = $derived.by(() => {
    if (!route.ticket || !live.data) return null;
    for (const l of lanes) {
      const t = live.data.tickets[l.id]?.find(same);
      if (t) return t;
    }
    return live.data.logbook?.find(same) ?? null;
  });
  // The open ticket is fetched in full for the panel. A change event for this
  // repo replaces live.data, which refetches it; the loader drops an answer
  // that is no longer the one in the address.
  $effect(() => {
    void live.data;
    const repo = live.repo;
    const id = route.ticket;
    const broken = untrack(() => !!repoInfo?.error);
    untrack(() => void loadPanel(broken ? '' : repo, id));
  });
  const panelError = $derived(repoInfo?.error || panel.error);
  const parking = $derived(lanes.find((l) => l.id === panel.ticket?.status)?.kind === 'parking');
  // What the board shows besides the filter's answer: needs-me, and the ticket
  // just created, whatever the filter says of it.
  const show = $derived({ needsMe: route.me, draft: create.made });
  // j and k step over what the board shows, the open ticket included.
  const step = (dir: 1 | -1) => {
    const cols = live.data ? columns(live.data, false, { ...show, open: ticket?.id }) : [];
    const lists = Object.fromEntries(cols.map((c) => [c.lane.id, c.cards.filter((x) => !x.filed).map((x) => x.ticket)]));
    const open = ticket?.id ?? route.ticket;
    const next = live.data ? neighbour(lists, open, dir) : null;
    if (next && next !== open) go({ ticket: next });
  };
  const error = $derived(
    live.reposError || (live.reposLoaded && !live.connected ? 'Live updates offline, retrying' : live.boardError),
  );
  const rail = $derived(layout.rail && !layout.narrow);

  // The notice belongs to the address that raised it: any step away ends it.
  const to = (next: Parameters<typeof go>[0]) => {
    shell.notice = '';
    go(next);
  };
  const pick = (v: View) => {
    to({ view: v, ticket: '' });
    layout.drawer = false;
  };

  let dialog = $state<'' | 'people' | 'milestone' | 'tags' | 'search' | 'help'>('');
  // The key that opens a picker closes it: read from the table that opens it.
  const keyOf = (name: string) => KEYS.find((k) => k.scope === 'board' && k.name === name)!.key;
  const PICKERS = {
    people: { key: 'user', own: keyOf('people'), title: 'People' },
    milestone: { key: 'milestone', own: keyOf('milestone'), title: 'Milestones' },
    tags: { key: 'tag', own: keyOf('tags'), title: 'Tags' },
  } as const;
  const picker = $derived(dialog === 'people' || dialog === 'milestone' || dialog === 'tags' ? PICKERS[dialog] : null);
  // A new filter lets go of the ticket kept on screen for having been created.
  const filterBy = (next: { q?: string; me?: boolean }) => {
    create.made = create.draft?.id ?? '';
    go(next);
  };

  const onDefaultBoard = () => (live.board === 'default' ? '' : live.board);
  function newTicket() {
    const lane = lanes.find((l) => l.default) ?? lanes[0];
    if (!lane) return;
    if (route.view !== 'board') to({ view: 'board', ticket: '' });
    openBox(live.repo, onDefaultBoard(), lane.id);
  }
  function created() {
    backToDraft();
    refresh();
  }
  function act(name: 'new' | 'filter' | 'people' | 'milestone' | 'tags' | 'needs-me' | 'clear') {
    if (name === 'new') newTicket();
    else if (name === 'filter') {
      const box = document.getElementById('board-filter') as HTMLInputElement | null;
      box?.focus();
      box?.select();
    } else if (name === 'needs-me') filterBy({ me: !route.me });
    else if (name === 'clear') filterBy({ q: '' });
    else dialog = name;
  }
  function openHit(h: Hit) {
    dialog = '';
    cursor.id = h.place === 'logbook' ? `log:${h.id}` : h.id;
    to({ repo: h.repo, board: h.board, view: 'board', ticket: h.id, q: '', me: false });
  }

  // The new ticket's form is left by every way the panel is: Esc, x, another
  // ticket, view, board or repo. One effect sees them all.
  const onDraft = $derived(
    !!create.draft && route.view === 'board' && same(create.draft) &&
    route.repo === create.draft.repo && route.board === create.draft.board,
  );
  // One editor a ticket: while it is the draft, the panel is the form, never
  // the ticket's own fields.
  const ourDraft = $derived(!!create.draft && same(create.draft) && route.repo === create.draft.repo);
  watchTyped((repo, id) => draftsOf(repo, id).length > 0);
  watchDraftSends(sending);
  watchMoveSends(sending);
  let shown: Draft | null = null;
  $effect(() => {
    const here = onDraft ? create.draft : null;
    untrack(() => {
      if (shown && shown !== here) void settle(shown).then(refresh);
      shown = here;
    });
  });
  const backToDraft = () => {
    const d = create.draft;
    if (d) to({ repo: d.repo, board: d.board, view: 'board', ticket: d.id });
  };
</script>

<svelte:window
  onkeydown={(e) => {
    if (searchKey(e)) { e.preventDefault(); dialog = 'search'; return; }
    const k = globalKey(e);
    if (k === 'roadmap' || k === 'settings') pick(k);
    else if (k === 'refresh') refresh();
    else if (k === 'help') dialog = 'help';
    else return;
    e.preventDefault();
  }}
  onbeforeunload={(e) => unsaved() && e.preventDefault()}
/>

<div class="shell">
  <Sidebar
    repos={live.repos}
    failed={listState === 'error'}
    repo={live.repo}
    boards={live.data?.boards ?? []}
    board={live.board}
    view={route.view}
    {rail}
    drawer={layout.drawer}
    mode={theme.mode}
    oninstall={install.prompt ? installApp : null}
    onrepo={(key) => to({ repo: key, board: '', ticket: '' })}
    onboard={(b) => to({ board: b, ticket: '', view: 'board' })}
    onview={pick}
    onmode={setMode}
    onrail={toggleRail}
    onclose={() => (layout.drawer = false)}
  />

  <div class="main" class:covered={route.ticket && route.wide && !layout.narrow}>
    <Header
      title={repoInfo?.name ?? 'jaira'}
      open={repoInfo && !repoInfo.error ? repoInfo.open : null}
      q={route.q}
      scope={live.repo}
      needsMe={route.me}
      onquery={(q) => filterBy({ q })}
      onneeds={() => filterBy({ me: !route.me })}
      onnew={newTicket}
      onpick={(which) => (dialog = which)}
      onsearch={() => (dialog = 'search')}
      search={route.view !== 'epics'}
      {error}
      warnings={live.data?.warnings ?? []}
      toFile={live.data?.to_file ?? 0}
      onmenu={() => (layout.drawer = true)}
    >
      {#snippet extra()}
        {#if release.info?.latest}
          <UpdatePill latest={release.info.latest} current={release.info.current} onclick={() => go({ view: 'notes' })} />
        {/if}
        <BellButton wanted={notify.wanted} permission={notify.permission} ontoggle={toggleNotify} />
      {/snippet}
    </Header>
    {#if route.view === 'board'}<SessionsStrip sessions={live.data?.sessions ?? []} staleAfterMs={live.data?.stale_after_ms ?? 0} />{/if}
    <main class="view">
      {#if route.view === 'epics'}
        {#if live.repo && !repoInfo?.error}
          <!-- Keyed on the repo: switching it in the sidebar mounts a fresh page. -->
          {#key live.repo}
            <EpicsPage repo={live.repo} rev={live.data} onopen={(id) => go({ ticket: id })} />
          {/key}
        {:else}
          <div class="state"><p class="muted">{repoInfo?.error ?? 'Select a repository.'}</p></div>
        {/if}
      {:else if route.view === 'board'}
        <div class="state" class:full={!!live.data && !repoInfo?.error}>
          {#if listState === 'loading'}
            <p class="muted">Loading…</p>
          {:else if listState === 'error'}
            <p>The repositories could not be loaded.</p>
            <p class="muted">{live.reposError}</p>
          {:else if listState === 'empty'}
            <p>No repositories yet.</p>
            <p class="muted">Run <code>jaira init</code> in a repository, then reload.</p>
          {:else if repoInfo?.error}
            <p>This repository cannot be opened.</p>
            <p class="muted">{repoInfo.error}</p>
          {:else if live.data}
            <BoardPage
              data={live.data}
              repo={live.repo}
              hold={(on) => (on ? pause() : resume())}
              {refresh}
              {show}
              filter={route.q}
              onaction={act}
              oncreated={created}
              stale={error}
              notice={shell.notice}
              ticket={ticket?.id ?? route.ticket}
              onopen={(id) => go({ ticket: id })}
              onboard={(b) => to({ board: b, ticket: '', view: 'board' })}
            />
          {:else}
            <p class="muted">Loading…</p>
          {/if}
        </div>
      {:else if route.view === 'roadmap'}
        {#if live.repo}
          <RoadmapPage
            repo={live.repo}
            refresh={live.data}
            onticket={(id) => go({ ticket: id })}
            onshow={(label) => {
              to({ view: 'board', ticket: '', q: withMilestone(route.q, label) });
            }}
          />
        {:else}
          <div class="state"><p class="muted">Loading…</p></div>
        {/if}
      {:else if route.view === 'notes'}
        <NotesPage repo={live.repo} />
      {:else if route.view === 'settings'}
        {#if live.repo}
          <SettingsPage repo={live.repo} board={live.board} mode={theme.mode} onmode={setMode} onwrite={refresh} />
        {:else}
          <div class="state"><p class="muted">Loading…</p></div>
        {/if}
      {:else}
        <div class="state"><p class="muted">The {route.view} view is coming.</p></div>
      {/if}
    </main>
  </div>

  {#if route.ticket}
    <PanelSlot
      id={route.ticket}
      ticket={panel.ticket ?? ticket}
      width={layout.panelW}
      narrow={layout.narrow}
      wide={route.wide}
      onclose={() => go({ ticket: '', wide: false })}
      onresize={setPanelW}
      onwide={() => go({ wide: !route.wide })}
    >
      {#if ourDraft}
        <Unqueued repo={live.repo} id={create.draft!.id} />
        <DraftForm
          people={live.data ? rows(live.data, 'user').map((r) => r.value) : []}
          tags={live.data ? rows(live.data, 'tag').map((r) => r.value) : []}
          onclose={() => go({ ticket: '', wide: false })}
        />
      {:else}
        <TicketPanel
          ticket={panel.ticket}
          id={route.ticket}
          loading={!panelError && (panel.loading || panel.id === '')}
          notFound={panel.notFound}
          error={panelError}
          {parking}
          repo={live.repo}
          data={live.data}
          onclose={() => go({ ticket: '', wide: false })}
          onopen={(id) => go({ ticket: id })}
          onstep={step}
        />
      {/if}
    </PanelSlot>
  {/if}
</div>

{#if picker && live.data}
  <TickPicker
    title={picker.title}
    own={picker.own}
    rows={rows(live.data, picker.key)}
    picked={splitTerm(route.q, picker.key).values}
    onapply={(values) => { filterBy({ q: setTerm(route.q, picker.key, values) }); dialog = ''; }}
    onclose={() => (dialog = '')}
  />
{:else if dialog === 'search'}
  <SearchDialog onopen={openHit} onclose={() => (dialog = '')} />
{:else if dialog === 'help'}
  <KeyMap onclose={() => (dialog = '')} />
{/if}

{#if create.removed.length || (create.error && !onDraft)}
  {@const gone = create.removed.at(-1)}
  <div class="toast" role="status">
    {#if gone}
      <span>Empty ticket removed: {gone.title}</span>
      {#if create.error && !onDraft}<span class="why">{create.error}</span>{/if}
      {#if create.draft && create.error && !onDraft}<button onclick={backToDraft}>Back to it</button>{/if}
      <button onclick={() => void undo().then((d) => d && created())}>Undo</button>
      <button onclick={() => { create.removed.pop(); create.error = ''; }}>Dismiss</button>
    {:else}
      <span>{create.error}</span>
      {#if create.draft}<button onclick={backToDraft}>Back to it</button>{/if}
      <button onclick={() => (create.error = '')}>Dismiss</button>
    {/if}
  </div>
{/if}

<style>
  .shell { display: flex; height: 100vh; height: 100dvh; overflow: hidden; }
  .main { flex: 1; min-width: 0; display: flex; flex-direction: column; }
  .main.covered { position: absolute; inset: 0; visibility: hidden; }
  .view { flex: 1; min-height: 0; overflow: auto; }
  .state { padding: 1.25rem; }
  .state.full { padding: 0; height: 100%; }
  .muted { color: var(--muted); }
  code { font-family: var(--mono); }
  .toast {
    position: fixed; z-index: 30; left: 50%; bottom: 1rem; transform: translateX(-50%); display: flex; align-items: center; gap: 0.6rem;
    max-width: 92vw; padding: 0.5rem 0.9rem; border: 1px solid var(--line); border-radius: var(--radius-sm); background: var(--panel); box-shadow: var(--shadow);
  }
  .toast span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .toast .why { color: var(--error); white-space: normal; }
  .toast button { padding: 0.2rem 0.7rem; border: 1px solid var(--line); border-radius: var(--radius-sm); background: var(--panel); }
</style>
