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
  import { loadPanel, panel } from '@/entities/ticket';
  import { neighbour } from '@/shared/lib/neighbour';
  import { correction, correctionNotice, repoListState } from '@/shared/lib/live';
  import { globalKey } from '@/shared/lib/keys';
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
    select(route.repo, route.board);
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
  const ticket = $derived.by(() => {
    if (!route.ticket || !live.data) return null;
    const same = (x: { id: string; handle: string }) => x.id === route.ticket || x.handle === route.ticket;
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
  const step = (dir: 1 | -1) => {
    const next = live.data ? neighbour(live.data.tickets, route.ticket, dir) : null;
    if (next && next !== route.ticket) go({ ticket: next });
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
</script>

<svelte:window onkeydown={(e) => {
  const v = globalKey(e);
  if (v) { e.preventDefault(); pick(v); }
}} />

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
      bind:filter={shell.filter}
      bind:needsMe={shell.needsMe}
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
              shell.filter = withMilestone(shell.filter, label);
              to({ view: 'board', ticket: '' });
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
    </PanelSlot>
  {/if}
</div>

<style>
  .shell { display: flex; height: 100vh; height: 100dvh; overflow: hidden; }
  .main { flex: 1; min-width: 0; display: flex; flex-direction: column; }
  .main.covered { position: absolute; inset: 0; visibility: hidden; }
  .view { flex: 1; min-height: 0; overflow: auto; }
  .state { padding: 1.25rem; }
  .state.full { padding: 0; height: 100%; }
  .muted { color: var(--muted); }
  code { font-family: var(--mono); }
</style>
