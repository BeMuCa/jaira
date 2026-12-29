<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import { EpicsPage } from '@/pages/epics';
  import { BellButton, notify, toggle as toggleNotify, watch as watchNotify } from '@/features/notify';
  import { NotesPage, release, UpdatePill, watchRelease } from '@/features/release-notes';
  import { BoardPage } from '@/pages/board';
  import { MoveHost } from '@/features/move-ticket';
  import { LogbookPage } from '@/pages/logbook';
  import { MessagesPage } from '@/pages/messages';
  import { askFileAway, fileAway, FileAwayDialog } from '@/features/file-away';
  import { RoadmapPage, withMilestone } from '@/pages/roadmap';
  import { SettingsPage } from '@/pages/settings';
  import { Sidebar } from '@/widgets/sidebar';
  import { Header } from '@/widgets/header';
  import { PanelSlot } from '@/widgets/panel-slot';
  import { TicketPanel } from '@/widgets/ticket-panel';
  import { AgentsMenu } from '@/widgets/agents-menu';
  import { badgeLane, isOpen, loadPanel, panel, placeOf, stateBadge, workOf } from '@/entities/ticket';
  import { watchUnread } from '@/entities/message';
  import { columns, cursor, needsMe, ticketState } from '@/entities/board';
  import { ChooseName } from '@/features/choose-name';
  import { CreateTicketDialog } from '@/features/create-ticket';
  import { addFresh, CreateEpicDialog } from '@/features/create-epic';
  import { FiltersMenu, rows, type PickerKey } from '@/features/filter-board';
  import { recent, SearchDialog, type Command, type Hit } from '@/features/global-search';
  import { KeyMap } from '@/widgets/key-map';
  import { neighbour } from '@/shared/lib/neighbour';
  import { correction, correctionNotice, repoListState } from '@/shared/lib/live';
  import { isLocalHost } from '@/shared/lib/host';
  import { globalKey, heldPress, KEYS, searchKey, type Scope } from '@/shared/lib/keys';
  import Toast from '@/shared/ui/Toast.svelte';
  import type { View } from '@/shared/lib/route';
  import Hollow from '@/shared/ui/Hollow.svelte';
  import Notice from './ui/Notice.svelte';
  import { layout, setPanelW, toggleRail } from './model/layout.svelte';
  import { install, installApp } from './model/install.svelte';
  import { createLabel, createOf } from './model/create';
  import { go, route } from './model/route.svelte';
  import { shell } from './model/shell.svelte';
  import { live, pause, reconnect, refresh, resume, select, start } from './model/store.svelte';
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

  // What is not read in Messages; undefined while nobody knows.
  let unread = $state<number>();
  $effect(() => {
    const project = messagesOf;
    unread = undefined;
    if (project) return watchUnread(project, (n) => (unread = n));
  });

  const repoInfo = $derived(live.repos.find((r) => r.key === live.repo));
  // Messages belong to the project, whichever of its worktrees is shown.
  const messagesOf = $derived(repoInfo && !repoInfo.error ? repoInfo.project : '');
  const listState = $derived(repoListState(live));
  // The store follows the address only after the page is drawn, so the settings
  // page takes the repo the address names; an absent or unknown one is the store's.
  const settingsRepo = $derived(live.repos.some((r) => r.key === route.repo) ? route.repo : live.repo);
  const needs = $derived(needsMe(repoInfo?.error ? null : live.data));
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
  // The panel's badge: the open ticket's lane, named and tinted by its kind.
  const TINTS = { work: 'blue', human: 'orange', terminal: 'green', parking: 'red' } as const;
  const panelLane = $derived.by(() => {
    const t = panel.ticket;
    if (!t) return { name: '', tint: '' as const };
    const place = placeOf(t);
    const l = place === 'logbook' ? undefined : t.panel.lanes.find((l) => l.id === t.status);
    return { name: badgeLane({ lane: l?.name ?? t.status, place }), tint: l ? TINTS[l.kind] : '' as const };
  });
  // The ticket made here, shown whatever filter and needs-me say, until the
  // person changes one of them.
  let made = $state<{ id: string; repo: string; q: string; me: boolean } | null>(null);
  // What the board shows besides the filter's answer: needs-me and that ticket.
  const show = $derived({
    needsMe: route.me,
    made: made && made.repo === live.repo && made.q === route.q && made.me === route.me ? made.id : undefined,
  });
  // j and k step over what the board shows, the open ticket included.
  const step = (dir: 1 | -1) => {
    const cols = live.data ? columns(live.data, false, { ...show, open: ticket?.id }) : [];
    const lists = Object.fromEntries(cols.map((c) => [c.lane.id, c.cards.filter((x) => !x.filed).map((x) => x.ticket)]));
    const open = ticket?.id ?? route.ticket;
    const next = live.data ? neighbour(lists, open, dir) : null;
    if (next && next !== open) go({ ticket: next });
  };
  const opens = $derived(listState === 'ready' && !repoInfo?.error);
  // The board and epics views show what is wrong themselves while they have
  // nothing else to show; beside data, and on every other view, the notice does.
  const hollow = $derived(
    route.view === 'board' ? !opens || !live.data : (route.view === 'epics' || route.view === 'logbook' || route.view === 'messages') && !!repoInfo?.error,
  );
  const readError = $derived(hollow ? '' : live.reposError || live.boardError);
  // "Run jaira init there" only for what it mends: no board, as opening says it
  // (ErrNoStore), on opening and on the rescan alike.
  const noBoard = $derived(/no \.jaira directory/.test(repoInfo?.error ?? ''));

  // Try again stays busy until both reads have answered.
  let trying = $state(false);
  async function retry() {
    trying = true;
    try {
      await refresh();
    } finally {
      trying = false;
    }
  }
  const rail = $derived(layout.rail && !layout.narrow);

  // The notice belongs to the address that raised it: any step away ends it.
  const to = (next: Parameters<typeof go>[0]) => {
    shell.notice = '';
    layout.drawer = false;
    go(next);
  };
  const pick = (v: View) => to({ view: v, ticket: '' });

  let dialog = $state<'' | 'search' | 'help'>('');
  // The group the Filters menu is open at; another place closes it.
  let menu = $state<PickerKey | ''>('');
  $effect(() => {
    void [route.repo, route.board, route.view];
    menu = '';
  });
  // Keys shown beside the commands are read from the table that handles them.
  const keyOf = (scope: Scope, name: string) => KEYS.find((k) => k.scope === scope && k.name === name)!.key;
  // Each page's button, n, command and empty board make what the page shows.
  const usable = $derived(!!live.repo && !repoInfo?.error);
  const readOnly = !isLocalHost();
  const makes = $derived(createOf(route.view, readOnly));
  let roadmap = $state<RoadmapPage>();
  let roadmapReady = $state(false);
  const off = $derived(!usable || !live.data || (makes === 'milestone' && !roadmapReady));
  // The repository an open dialog writes to, fixed while it is open.
  let epicRepo = $state('');
  let ticketAt = $state<{ repo: string; project: string; board: string; me: string; people: string[]; tags: string[] } | null>(null);
  function create() {
    if (!makes || off) return;
    layout.drawer = false;
    const data = live.data!;
    if (makes === 'epic') epicRepo = live.repo;
    else if (makes === 'milestone') roadmap?.create();
    else {
      ticketAt = {
        repo: live.repo, project: repoInfo?.project ?? '', board: data.board, me: data.me,
        people: rows(data, 'user').map((r) => r.value), tags: Object.keys(data.tags ?? {}).sort(),
      };
    }
  }
  function ticketMade(id: string) {
    made = { id, repo: ticketAt!.repo, q: route.q, me: route.me };
    void refresh();
  }
  function ticketOpen(id: string) {
    const { repo, board } = ticketAt!;
    ticketAt = null;
    to({ repo, board: board === 'default' ? '' : board, view: 'board', ticket: id });
    made = { id, repo, q: route.q, me: route.me };
  }
  function created(name: string) {
    const repo = epicRepo;
    addFresh(repo, name);
    epicRepo = '';
    to({ repo, view: 'epics', ticket: '', ...(repo === live.repo ? {} : { board: '' }) });
  }
  function askFile() {
    if (live.data) askFileAway(live.repo, live.data, route.me);
  }
  function act(name: 'filter' | 'people' | 'milestone' | 'tags' | 'needs-me' | 'clear') {
    if (name === 'filter') {
      const box = document.getElementById('board-filter') as HTMLInputElement | null;
      box?.focus();
      box?.select();
    } else if (name === 'needs-me') go({ me: !route.me });
    else if (name === 'clear') go({ q: '' });
    else menu = name === 'people' ? 'user' : name === 'tags' ? 'tag' : name;
  }
  // What Ctrl K offers beside tickets.
  function commands(): Command[] {
    const page = (view: View, text: string, key?: string): Command => ({ text, key, run: () => pick(view) });
    return [
      page('board', 'Go to the board', keyOf('global', 'board')),
      page('epics', 'Go to Epics', keyOf('global', 'epics')),
      page('roadmap', 'Go to the roadmap', keyOf('global', 'roadmap')),
      page('logbook', 'Go to the logbook'),
      page('messages', 'Go to Messages'),
      page('settings', 'Go to Settings', keyOf('global', 'settings')),
      page('notes', 'Go to the release notes'),
      { text: 'Show only what needs me', key: keyOf('board', 'needs-me'), run: () => to({ view: 'board', ticket: '', me: true }) },
      // Not first: it comes with the board, and a row that comes late must not take the choice.
      ...(makes && !off ? [{ text: createLabel(makes), key: keyOf('global', 'new'), run: create }] : []),
      {
        text: 'Switch between light and dark',
        run: () => setMode(document.documentElement.dataset.theme === 'dark' ? 'light' : 'dark'),
      },
      { text: 'Show the keys', key: keyOf('global', 'help'), run: () => (dialog = 'help') },
    ];
  }
  const touched = (): Hit[] => {
    if (!repoInfo || repoInfo.error) return [];
    const data = live.data;
    const work = workOf(data?.sessions ?? [], data?.stale_after_ms ?? 0);
    // All of them, newest first: the dialog keeps the rows it opened with.
    return recent(Object.values(data?.tickets ?? {}).flat()).map((t) => {
      // The card's own badge; a hit the server finds carries no card facts.
      const lane = data!.lanes.find((l) => l.id === t.status);
      const badge = lane && stateBadge(t, lane, ticketState(t, lane, work.has(t.id)));
      return { repo: repoInfo.key, repo_name: repoInfo.name, board: live.board, id: t.id, handle: t.handle, title: t.title, lane: t.status, place: 'board', badge };
    });
  };
  function openHit(h: Hit) {
    dialog = '';
    cursor.id = h.place === 'logbook' ? `log:${h.id}` : h.id;
    to({ repo: h.repo, board: h.board, view: 'board', ticket: h.id, q: '', me: false });
  }
</script>

<svelte:window
  onkeydowncapture={(e) => {
    // Before any dialog sees it.
    if (heldPress(e)) { e.preventDefault(); e.stopPropagation(); }
  }}
  onkeydown={(e) => {
    if (searchKey(e)) { e.preventDefault(); dialog = 'search'; return; }
    const k = globalKey(e);
    if (k === 'roadmap' || k === 'settings' || k === 'epics' || k === 'board') pick(k);
    else if (k === 'refresh') refresh();
    else if (k === 'help') dialog = 'help';
    else if (k === 'new') create();
    else return;
    e.preventDefault();
  }}
/>

<div class="shell">
  <Sidebar
    repos={live.repos}
    failed={listState === 'error'}
    repo={live.repo}
    boards={live.data?.boards ?? []}
    board={route.view === 'epics' && !route.board ? null : live.board}
    view={route.view}
    {rail}
    drawer={layout.drawer}
    mode={theme.mode}
    {needs}
    {unread}
    waiting={live.repos.length > 0}
    version={release.info?.current}
    oninstall={install.prompt ? installApp : null}
    onrepo={(key) => to({ repo: key, board: '', ticket: '' })}
    onboard={(b) => to({ board: b, ticket: '', view: 'board' })}
    onsearch={() => {
      layout.drawer = false;
      dialog = 'search';
    }}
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
      controls={route.view === 'board' && opens}
      needsMe={route.me}
      {needs}
      create={createLabel(makes)}
      {off}
      onquery={(q) => go({ q })}
      onneeds={() => go({ me: !route.me })}
      onnew={create}
      warnings={live.data?.warnings ?? []}
      toFile={live.data?.to_file ?? 0}
      onfile={askFile}
      onmenu={() => (layout.drawer = true)}
    >
      {#snippet agents()}
        <AgentsMenu
          sessions={live.data?.sessions ?? []}
          staleAfterMs={live.data?.stale_after_ms ?? 0}
          {lanes}
          tickets={live.data?.tickets ?? {}}
          onopen={(id) => go({ ticket: id })}
        />
      {/snippet}
      {#snippet filters()}
        <FiltersMenu data={live.data} q={route.q} bind:at={menu} onquery={(q) => go({ q })} />
      {/snippet}
      {#snippet update()}
        {#if release.info?.latest}
          <UpdatePill latest={release.info.latest} current={release.info.current} onclick={() => go({ view: 'notes' })} />
        {/if}
      {/snippet}
      {#snippet bell()}
        <BellButton wanted={notify.wanted} permission={notify.permission} ontoggle={toggleNotify} />
      {/snippet}
    </Header>
    <Notice
      offline={live.offline && live.reposLoaded}
      waiting={live.data?.unsent?.length ?? 0}
      error={readError}
      retrying={live.retrying}
      onreconnect={reconnect}
      onretry={refresh}
    />
    {#if usable}
      {#key live.repo}<ChooseName repo={live.repo} onanswered={refresh} />{/key}
    {/if}
    <main class="view">
      {#if route.view === 'epics'}
        {#if live.repo && !repoInfo?.error}
          <!-- Keyed on the repo: switching it in the sidebar mounts a fresh page. -->
          {#key live.repo}
            <EpicsPage repo={live.repo} rev={live.data} board={route.board} onboard={(b) => go({ board: b })} onopen={(id) => go({ ticket: id })} />
          {/key}
        {:else if repoInfo}
          {@render cannotOpen()}
        {:else}
          <div class="state"><p class="muted">Select a repository.</p></div>
        {/if}
      {:else if route.view === 'board'}
        {#if listState === 'error'}
          <Hollow title="The repositories could not be loaded" action="Try again" busy={trying} onact={retry} alert>{live.reposError}</Hollow>
        {:else if listState === 'empty'}
          <Hollow title="No repositories yet" action="Try again" busy={trying} onact={retry}>Run <code>jaira init</code> in a repository, then try again.</Hollow>
        {:else if repoInfo?.error}
          {@render cannotOpen()}
        {:else if listState === 'ready' && live.data}
          <BoardPage
            data={live.data}
            repo={live.repo}
            {show}
            filter={route.q}
            onquery={(q) => go({ q })}
            onclear={() => go({ q: '', me: false })}
            onaction={act}
            onfile={askFile}
            onnew={create}
            notice={shell.notice}
            ticket={ticket?.id ?? route.ticket}
            onopen={(id) => go({ ticket: id })}
            onboard={(b) => to({ board: b, ticket: '', view: 'board' })}
          />
        {:else if listState === 'ready' && live.boardError}
          <Hollow title="The board could not be read" action="Try again" busy={trying} onact={retry} alert>{live.boardError}</Hollow>
        {:else}
          <div class="skeleton" role="status" aria-label="Loading the board">
            {#each [4, 3, 2, 3] as n}<div class="skel">{#each { length: n }}<i></i>{/each}</div>{/each}
          </div>
        {/if}
      {:else if route.view === 'roadmap'}
        {#if live.repo}
          <RoadmapPage
            bind:this={roadmap}
            bind:ready={roadmapReady}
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
      {:else if route.view === 'logbook'}
        {#if live.repo && !repoInfo?.error}
          <!-- Keyed on the repo, as the Epics view. -->
          {#key live.repo}
            <LogbookPage repo={live.repo} refresh={live.data} onopen={(b, id) => to({ view: 'board', board: b, ticket: id, q: '', me: false })} />
          {/key}
        {:else if repoInfo}
          {@render cannotOpen()}
        {:else}
          <div class="state"><p class="muted">Select a repository.</p></div>
        {/if}
      {:else if route.view === 'messages'}
        {#if messagesOf}
          <!-- Keyed on the project, as the Epics view on the repo. -->
          {#key messagesOf}
            <MessagesPage project={messagesOf} rev={live.data} at={route.at} onat={(at, replace) => go({ at }, replace)} onopen={(id) => go({ ticket: id })} onunread={(n) => (unread = n)} />
          {/key}
        {:else if repoInfo?.error}
          {@render cannotOpen()}
        {:else}
          <div class="state"><p class="muted">Select a repository.</p></div>
        {/if}
      {:else if route.view === 'notes'}
        <NotesPage repo={live.repo} />
      {:else if route.view === 'settings'}
        {#if live.repo}
          <SettingsPage repo={settingsRepo} board={live.board} mode={theme.mode} onmode={setMode} onwrite={refresh} rev={live.data} />
        {:else}
          <div class="state"><p class="muted">Loading…</p></div>
        {/if}
      {/if}
    </main>
    <Toast />
  </div>

  {#snippet cannotOpen()}
    <Hollow title="This repository cannot be opened" action="Try again" busy={trying} onact={retry} alert>
      {repoInfo?.error} <code>{repoInfo?.root}</code>
      {#if noBoard}<br />Run <code>jaira init</code> there, then try again.{/if}
    </Hollow>
  {/snippet}

  {#if route.ticket}
    <PanelSlot
      id={route.ticket}
      ticket={panel.ticket ?? ticket}
      lane={panelLane.name}
      tint={panelLane.tint}
      onstep={step}
      width={layout.panelW}
      narrow={layout.narrow}
      wide={route.wide}
      onclose={() => go({ ticket: '', wide: false })}
      onresize={setPanelW}
      onwide={() => go({ wide: !route.wide })}
    >
      <TicketPanel
        ticket={panel.ticket}
        id={route.ticket}
        loading={!panelError && (panel.loading || panel.id === '')}
        notFound={panel.notFound}
        error={panelError}
        repo={live.repo}
        project={repoInfo?.project ?? ''}
        data={live.data}
        onclose={() => go({ ticket: '', wide: false })}
        onopen={(id) => go({ ticket: id })}
        onstep={step}
        mkey={route.view === 'board'}
        sessions={live.data?.sessions ?? []}
        staleAfterMs={live.data?.stale_after_ms ?? 0}
      />
    </PanelSlot>
  {/if}
</div>

{#if live.data && !repoInfo?.error}
  <MoveHost data={live.data} repo={live.repo} hold={(on) => (on ? pause() : resume())} {refresh} />
{/if}

{#if fileAway.ask}
  <FileAwayDialog onlogbook={(repo, board) => to({ repo, board: board === 'default' ? '' : board, view: 'logbook', ticket: '' })} ondone={refresh} />
{/if}

{#if dialog === 'search'}
  <SearchDialog
    commands={commands()}
    recent={touched()}
    onopen={openHit}
    onrun={(c) => { dialog = ''; c.run(); }}
    onclose={() => (dialog = '')}
  />
{:else if dialog === 'help'}
  <KeyMap create={createLabel(makes)} onclose={() => (dialog = '')} />
{/if}
{#if ticketAt}
  <CreateTicketDialog {...ticketAt} onmade={ticketMade} onopen={ticketOpen} onclose={() => (ticketAt = null)} />
{/if}
{#if epicRepo}
  <CreateEpicDialog repo={epicRepo} oncreated={created} onclose={() => (epicRepo = '')} />
{/if}

<style>
  .shell { display: flex; height: 100vh; height: 100dvh; overflow: hidden; }
  .main { position: relative; flex: 1; min-width: 0; display: flex; flex-direction: column; }
  .main.covered { position: absolute; inset: 0; visibility: hidden; }
  .view { flex: 1; min-height: 0; overflow: auto; }
  .state { padding: 1.25rem; }
  .skeleton { display: flex; gap: 12px; height: 100%; padding: 4px 20px 20px; overflow: hidden; }
  .skel { flex: 0 0 288px; display: flex; flex-direction: column; gap: 8px; padding: 12px 6px; }
  .skel i { display: block; height: 112px; border-radius: var(--r-box); background: var(--neutral); animation: wait 1.6s ease-in-out infinite alternate; }
  .skel i:first-child { height: 16px; width: 96px; margin: 0 4px 8px; border-radius: var(--r-in); }
  @keyframes wait { to { opacity: 0.45; } }
  @media (max-width: 759px) { .skeleton { padding: 4px 12px 16px; } .skel { flex-basis: 82vw; } }
  .muted { color: var(--text2); }
</style>
