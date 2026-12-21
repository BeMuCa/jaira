<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import { EpicsPage } from '@/pages/epics';
  import { BoardPage } from '@/pages/board';
  import { Sidebar } from '@/widgets/sidebar';
  import { Header } from '@/widgets/header';
  import { PanelSlot } from '@/widgets/panel-slot';
  import { SessionsStrip } from '@/widgets/sessions-strip';
  import { correction, correctionNotice, repoListState } from '@/shared/lib/live';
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
    const want = untrack(() => ({ repo: route.repo, board: route.board }));
    const fix = correction($state.snapshot(live), want);
    if (fix) {
      untrack(() => {
        shell.notice = correctionNotice(fix, want) || shell.notice;
        go(fix, true);
      });
    }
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

  <div class="main">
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
    />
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
      {:else}
        <div class="state"><p class="muted">The {route.view} view is coming.</p></div>
      {/if}
    </main>
  </div>

  {#if route.ticket}
    <PanelSlot
      id={route.ticket}
      {ticket}
      width={layout.panelW}
      narrow={layout.narrow}
      onclose={() => go({ ticket: '' })}
      onresize={setPanelW}
    />
  {/if}
</div>

<style>
  .shell { display: flex; height: 100vh; height: 100dvh; overflow: hidden; }
  .main { flex: 1; min-width: 0; display: flex; flex-direction: column; }
  .view { flex: 1; min-height: 0; overflow: auto; }
  .state { padding: 1.25rem; }
  .state.full { padding: 0; height: 100%; }
  .muted { color: var(--muted); }
  code { font-family: var(--mono); }
</style>
