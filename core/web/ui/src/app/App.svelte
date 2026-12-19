<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import { ReviewPage } from '@/pages/review';
  import { Sidebar } from '@/widgets/sidebar';
  import { Header } from '@/widgets/header';
  import { PanelSlot } from '@/widgets/panel-slot';
  import { TicketPanel } from '@/widgets/ticket-panel';
  import { loadPanel, panel } from '@/entities/ticket';
  import { neighbour } from '@/shared/lib/neighbour';
  import { correction, epicsNotice, repoListState } from '@/shared/lib/live';
  import type { View } from '@/shared/lib/route';
  import { layout, setPanelW, toggleRail } from './model/layout.svelte';
  import { install, installApp } from './model/install.svelte';
  import { go, route } from './model/route.svelte';
  import { shell } from './model/shell.svelte';
  import { live, select, start } from './model/store.svelte';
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
    const fix = correction($state.snapshot(live), untrack(() => ({ repo: route.repo, board: route.board })));
    if (fix) untrack(() => go(fix, true));
  });

  const repoInfo = $derived(live.repos.find((r) => r.key === live.repo));
  const listState = $derived(repoListState(live));
  const lanes = $derived(live.data?.lanes ?? []);
  const ticket = $derived.by(() => {
    if (!route.ticket || !live.data) return null;
    for (const l of lanes) {
      const t = live.data.tickets[l.id]?.find((x) => x.id === route.ticket || x.handle === route.ticket);
      if (t) return t;
    }
    return null;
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

  const pick = (v: View) => {
    go({ view: v, ticket: '' });
    layout.drawer = false;
  };
</script>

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
    onrepo={(key) => go({ repo: key, board: '', ticket: '' })}
    onboard={(b) => go({ board: b, ticket: '', view: 'board' })}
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
      {error}
      onmenu={() => (layout.drawer = true)}
    />
    <main class="view">
      {#if route.view === 'epics'}
        <div class="portal">
          {#if epicsNotice(live)}
            <p class="muted">Epics shows the repository jaira web was started in. Other repositories come later.</p>
          {/if}
          <ReviewPage />
        </div>
      {:else if route.view === 'board'}
        <div class="state">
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
            <ul class="lanes">
              {#each lanes as l (l.id)}
                <li><span>{l.name}</span><span class="n">{live.data.tickets[l.id]?.length ?? 0}</span></li>
              {/each}
            </ul>
          {:else}
            <p class="muted">Loading…</p>
          {/if}
        </div>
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
        onopen={(id) => go({ ticket: id })}
        onstep={step}
      />
    </PanelSlot>
  {/if}
</div>

<style>
  .shell { display: flex; height: 100vh; height: 100dvh; overflow: hidden; }
  .main { flex: 1; min-width: 0; display: flex; flex-direction: column; }
  .main.covered { display: none; }
  .view { flex: 1; min-height: 0; overflow: auto; }
  .portal { padding: 0.25rem 1.25rem 1.25rem; }
  .state { padding: 1.25rem; }
  .muted { color: var(--muted); }
  .lanes { list-style: none; margin: 0; padding: 0; max-width: 28rem; }
  .lanes li { display: flex; justify-content: space-between; padding: 0.5rem 0.75rem; border-bottom: 1px solid var(--line); }
  .n { color: var(--muted); font-variant-numeric: tabular-nums; }
  code { font-family: var(--mono); }

  @media (max-width: 699px) {
    .portal { padding: 0.25rem 0.75rem 1rem; }
  }
</style>
