<script lang="ts">
  import type { RepoInfo } from '@/entities/board';
  import type { View } from '@/shared/lib/route';
  import type { Mode } from '@/shared/lib/theme';
  import Icon, { type IconName } from '@/shared/ui/Icon.svelte';

  let {
    repos, failed = false, repo, boards, board, view, rail, drawer, mode, oninstall = null,
    onrepo, onboard, onview, onmode, onrail, onclose,
  }: {
    repos: RepoInfo[];
    failed?: boolean; // the repo list could not be loaded
    repo: string;
    boards: string[];
    board: string; // '' is the default board
    view: View;
    rail: boolean;
    drawer: boolean;
    mode: Mode;
    oninstall?: (() => void) | null; // set while the browser offers to install the page
    onrepo: (key: string) => void;
    onboard: (name: string) => void;
    onview: (v: View) => void;
    onmode: (m: Mode) => void;
    onrail: () => void;
    onclose: () => void;
  } = $props();

  const VIEWS: { id: View; label: string; icon: IconName }[] = [
    { id: 'board', label: 'Board', icon: 'board' },
    { id: 'epics', label: 'Epics', icon: 'epics' },
    { id: 'roadmap', label: 'Roadmap', icon: 'roadmap' },
    { id: 'logbook', label: 'Logbook', icon: 'logbook' },
  ];
  const NEXT: Record<Mode, Mode> = { system: 'dark', dark: 'light', light: 'system' };
  const MODE_ICON: Record<Mode, IconName> = { system: 'dot', dark: 'moon', light: 'sun' };

  const isBoard = (b: string) => (b === 'default' ? board === '' : b === board);
  // In the rail a name shrinks to its first letter.
  const initial = (name: string) => (name.trim()[0] ?? '?').toUpperCase();
</script>

{#if drawer}
  <button class="scrim" aria-label="Close menu" onclick={onclose}></button>
{/if}
<aside class="side" class:rail class:drawer aria-label="Navigation">
  <div class="top">
    <span class="brand">{rail ? 'j' : 'jaira'}</span>
    <button class="icon desk" onclick={onrail} aria-label={rail ? 'Expand sidebar' : 'Collapse sidebar'} title={rail ? 'Expand sidebar' : 'Collapse sidebar'}>
      <Icon name="sidebar" />
    </button>
    <button class="icon mob" onclick={onclose} aria-label="Close menu"><Icon name="close" /></button>
  </div>

  <nav class="scroll">
    <div class="group">
      {#if !rail}<h3>Repositories</h3>{/if}
      {#each repos as r (r.key)}
        <button class="row" class:on={r.key === repo} onclick={() => onrepo(r.key)} title={r.error ? `${r.name}: ${r.error}` : r.name}>
          {#if rail}<span class="chip">{initial(r.name)}</span>{:else}<span class="name">{r.name}</span>{/if}
          {#if r.error}<span class="err" role="img" aria-label="cannot be opened"></span>{:else if !rail}<span class="count">{r.open}</span>{/if}
        </button>
      {:else}
        {#if !rail}<p class="empty">{failed ? 'Repositories could not be loaded.' : 'No repositories yet.'}</p>{/if}
      {/each}
    </div>

    {#if boards.length > 1}
      <div class="group">
        {#if !rail}<h3>Boards</h3>{/if}
        {#each boards as b (b)}
          <button class="row" class:on={isBoard(b)} onclick={() => onboard(b === 'default' ? '' : b)} title={b}>
            {#if rail}<span class="chip">{initial(b)}</span>{:else}<span class="name">{b}</span>{/if}
          </button>
        {/each}
      </div>
    {/if}

    <div class="group">
      {#if !rail}<h3>Views</h3>{/if}
      {#each VIEWS as v (v.id)}
        <button class="row" class:on={view === v.id} onclick={() => onview(v.id)} title={v.label}>
          <Icon name={v.icon} /><span class="label">{v.label}</span>
        </button>
      {/each}
    </div>
  </nav>

  <div class="bottom">
    {#if oninstall}
      <button class="row" onclick={oninstall} title="Install app">
        <Icon name="install" /><span class="label">Install app</span>
      </button>
    {/if}
    <button class="row" class:on={view === 'notes'} onclick={() => onview('notes')} title="Release notes">
      <Icon name="notes" /><span class="label">Release notes</span>
    </button>
    <button class="row" class:on={view === 'settings'} onclick={() => onview('settings')} title="Settings">
      <Icon name="settings" /><span class="label">Settings</span>
    </button>
    <button class="row" onclick={() => onmode(NEXT[mode])} title="Theme: {mode}. Click for {NEXT[mode]}" aria-label="Theme: {mode}. Switch to {NEXT[mode]}">
      <Icon name={MODE_ICON[mode]} /><span class="label">Theme: {mode}</span>
    </button>
  </div>
</aside>

<style>
  .side {
    display: flex; flex-direction: column; width: var(--sidebar-w); min-width: 0; height: 100%;
    background: var(--sidebar); border-right: 1px solid var(--line);
    transition: width var(--ease);
  }
  .side.rail { width: var(--rail-w); }
  .top { display: flex; align-items: center; gap: 0.25rem; padding: 0.9rem 0.75rem 0.5rem 1rem; }
  .rail .top { flex-direction: column; padding: 0.9rem 0.5rem 0.5rem; gap: 0.6rem; }
  .brand { flex: 1; font-weight: 650; font-size: 1.1rem; letter-spacing: -0.01em; }
  .scroll { flex: 1; overflow-y: auto; padding: 0.25rem 0.5rem; }
  .group { margin-bottom: 0.9rem; }
  h3 { margin: 0.3rem 0.6rem 0.3rem; font-size: 0.78rem; font-weight: 500; color: var(--muted); }
  .bottom { padding: 0.5rem; border-top: 1px solid var(--line); }
  .row {
    display: flex; align-items: center; gap: 0.6rem; width: 100%; padding: 0.45rem 0.6rem;
    border: 0; border-radius: var(--radius-sm); background: none; text-align: left;
    transition: background var(--ease);
  }
  .row:hover { background: var(--hover); }
  .row.on { background: var(--track); }
  .name { flex: 1; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .count { color: var(--muted); font-size: 0.85rem; font-variant-numeric: tabular-nums; }
  .err { width: 8px; height: 8px; border-radius: 50%; background: var(--red); flex: none; }
  .chip {
    display: grid; place-items: center; width: 28px; height: 28px; border-radius: 8px;
    background: var(--well); border: 1px solid var(--line); font-size: 0.8rem; font-weight: 600;
  }
  .rail .row { justify-content: center; padding: 0.4rem; position: relative; }
  .rail .label { display: none; }
  .rail .err { position: absolute; top: 4px; right: 8px; }
  .empty { margin: 0.3rem 0.6rem; color: var(--muted); font-size: 0.85rem; }
  .icon {
    display: grid; place-items: center; width: 30px; height: 30px; border: 0; border-radius: var(--radius-sm);
    background: none; color: var(--muted);
  }
  .icon:hover { background: var(--hover); color: var(--text); }
  .mob { display: none; }
  .scrim { display: none; }

  @media (max-width: 699px) {
    .side, .side.rail {
      position: fixed; z-index: 30; inset: 0 auto 0 0; width: min(280px, 85vw);
      transform: translateX(-100%); transition: transform var(--ease); box-shadow: var(--shadow);
    }
    .side.drawer { transform: none; }
    .scrim { display: block; position: fixed; z-index: 29; inset: 0; border: 0; background: #0006; }
    .desk { display: none; }
    .mob { display: grid; }
    .rail .label { display: inline; }
    .rail .row { justify-content: flex-start; padding: 0.45rem 0.6rem; }
  }
</style>
