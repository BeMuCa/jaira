<script lang="ts">
  import { initial } from '@/shared/lib/initial';
  import type { RepoInfo } from '@/entities/board';
  import type { View } from '@/shared/lib/route';
  import type { Mode } from '@/shared/lib/theme';
  import Icon, { type IconName } from '@/shared/ui/Icon.svelte';

  let {
    repos, failed = false, repo, boards, board, view, rail, drawer, mode, needs, unread, waiting, version, oninstall = null,
    onrepo, onboard, onsearch, onview, onmode, onrail, onclose,
  }: {
    repos: RepoInfo[];
    failed?: boolean; // the repo list could not be loaded
    repo: string;
    boards: string[];
    board: string | null; // '' is the default board, null all of them
    view: View;
    rail: boolean;
    drawer: boolean;
    mode: Mode;
    needs: number; // tickets of the shown board that wait for a person
    unread?: number; // messages, undefined while that is not known
    waiting: boolean; // the repo list is there, so /waiting has a project to show
    version?: string; // of jaira, once the server said
    oninstall?: (() => void) | null; // set while the browser offers to install the page
    onrepo: (key: string) => void;
    onboard: (name: string) => void;
    onsearch: () => void;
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
    { id: 'messages', label: 'Messages', icon: 'chat' },
  ];
  const NEXT: Record<Mode, Mode> = { system: 'dark', dark: 'light', light: 'system' };
  const MODE_ICON: Record<Mode, IconName> = { system: 'system', dark: 'moon', light: 'sun' };

  const isBoard = (b: string) => board !== null && b === (board || 'default');
  const MOD_K = /Mac|iPhone|iPad/.test(navigator.platform) ? '⌘K' : 'Ctrl K';
  const railName = $derived(rail ? 'Expand sidebar' : 'Collapse sidebar');
  const nested = $derived(boards.length > 1);
</script>

{#if drawer}
  <button class="scrim" aria-label="Close menu" onclick={onclose}></button>
{/if}
<aside class="side" class:rail class:drawer aria-label="Navigation">
  <div class="top">
    <span class="brand">
      <svg viewBox="0 0 32 32" fill="none" stroke="currentColor" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
        <path d="M12.5 4.5A12 12 0 1 0 27.5 20 11.5 11.5 0 0 1 12.5 4.5z" /><path d="m16 8 4 4-4 4M22 16.5h4" />
      </svg>
      <span class="label">jaira</span>
    </span>
    <button class="btn ghost ico sm desk" onclick={onrail} aria-label={railName} title={railName}><Icon name="sidebar" /></button>
    <button class="btn ghost ico mob" onclick={onclose} aria-label="Close menu"><Icon name="close" /></button>
  </div>

  <button class="find" onclick={onsearch} title="Search ({MOD_K})" aria-keyshortcuts="Control+K Meta+K">
    <Icon name="search" /><span class="label">Search</span><span class="kbd" aria-hidden="true">{MOD_K}</span>
  </button>

  <nav class="scroll">
    <div class="group">
      {#each VIEWS as v (v.id)}
        {@const count = v.id === 'board' ? needs : v.id === 'messages' ? unread : 0}
        {@const name = !count ? undefined : v.id === 'board' ? `Board, ${count} ${count === 1 ? 'needs' : 'need'} a person` : `Messages, ${count} unread`}
        <button class="nav" class:on={view === v.id} onclick={() => onview(v.id)} title={name ?? v.label} aria-label={name} aria-current={view === v.id ? 'page' : undefined}>
          <Icon name={v.icon} /><span class="label">{v.label}</span>
          {#if name}<span class="cnt">{count! > 99 ? '99+' : count}</span>{/if}
        </button>
      {/each}
      {#if waiting}
        {@const project = repos.find((r) => r.key === repo)?.project}
        {@const page = project ? `/waiting?project=${encodeURIComponent(project)}` : '/waiting'}
        <a class="nav" href={page} title="Waiting for me"><Icon name="inbox" /><span class="label">Waiting for me</span></a>
        <a class="nav" href="{page}#overview" title="Overview"><Icon name="bot" /><span class="label">Overview</span></a>
      {/if}
    </div>

    <div class="group">
      <h3 class="label">Repositories</h3>
      {#each repos as r (r.key)}
        {@const open = r.key === repo}
        <button class="nav" class:on={open && !nested} class:at={open} onclick={() => onrepo(r.key)} title={r.error ? `${r.name}: ${r.error}` : r.name} aria-current={open ? 'true' : undefined}>
          <span class="init" aria-hidden="true">{initial(r.name) || '?'}</span><span class="label">{r.name}</span>
          {#if r.error}<span class="err" role="img" aria-label="cannot be opened"></span>{:else}<span class="count">{r.open}</span>{/if}
        </button>
        {#if open && nested}
          {#each boards as b (b)}
            <button class="nav in" class:on={isBoard(b)} onclick={() => onboard(b === 'default' ? '' : b)} title={b} aria-current={isBoard(b) ? 'true' : undefined}>
              <span class="init tile" aria-hidden="true">{initial(b) || '?'}</span><span class="label">{b}</span>
            </button>
          {/each}
        {/if}
      {:else}
        <p class="empty label">{failed ? 'Repositories could not be loaded.' : 'No repositories yet.'}</p>
      {/each}
    </div>
  </nav>

  <div class="foot">
    {#if oninstall}
      <button class="nav" onclick={oninstall} title="Install app">
        <Icon name="install" /><span class="label">Install app</span>
      </button>
    {/if}
    <button class="nav" class:on={view === 'notes'} onclick={() => onview('notes')} title="Release notes" aria-current={view === 'notes' ? 'page' : undefined}>
      <Icon name="notes" /><span class="label">Release notes</span>
      {#if version}<span class="count version">{version}</span>{/if}
    </button>
    <button class="nav" class:on={view === 'settings'} onclick={() => onview('settings')} title="Settings" aria-current={view === 'settings' ? 'page' : undefined}>
      <Icon name="settings" /><span class="label">Settings</span>
    </button>
    <button class="nav" onclick={() => onmode(NEXT[mode])} title="Theme: {mode}. Click for {NEXT[mode]}" aria-label="Theme: {mode}. Switch to {NEXT[mode]}">
      <Icon name={MODE_ICON[mode]} /><span class="label">Theme: {mode}</span>
    </button>
  </div>
</aside>

<style>
  .side {
    display: flex; flex-direction: column; width: var(--sidebar-w); min-width: 0; flex: none; height: 100%;
    background: var(--surface); border-inline-end: 1px solid var(--line);
    transition: width var(--fast) var(--curve);
  }
  .side.rail { width: var(--rail-w); }
  .top { display: flex; align-items: center; gap: 8px; height: 56px; padding: 0 12px; flex: none; }
  .brand { flex: 1; display: flex; align-items: center; gap: 8px; min-width: 0; font-size: 17px; font-weight: 700; letter-spacing: -0.02em; }
  .brand svg { width: 26px; height: 26px; flex: none; color: var(--accent); }
  .find {
    display: flex; align-items: center; gap: 8px; height: 32px; flex: none; margin: 0 12px 8px; padding: 0 6px 0 10px;
    border: 0; border-radius: var(--r-el); background: var(--neutral); color: var(--text2); text-align: start;
  }
  .find:hover { color: var(--text); }
  .find .label { flex: 1; }
  .scroll { flex: 1; min-height: 0; overflow: hidden auto; display: flex; flex-direction: column; gap: 20px; padding: 4px 8px; }
  h3 { margin: 0; padding: 4px 8px; font-size: 12px; font-weight: 600; color: var(--text2); }
  .foot { flex: none; display: flex; flex-direction: column; gap: 2px; padding: 8px; border-top: 1px solid var(--line); }
  .nav {
    position: relative; display: flex; align-items: center; gap: 10px; width: 100%; min-height: 32px; flex: none; padding: 0 8px;
    border: 0; border-radius: var(--r-el); background: none; color: inherit; text-align: start; text-decoration: none;
    transition: background-color var(--fast);
  }
  .nav :global(svg) { flex: none; color: var(--icon2); }
  .nav:hover { background: var(--hover); }
  .nav.at { font-weight: 600; }
  .nav.on { background: var(--neutral); font-weight: 600; }
  .nav.on :global(svg) { color: var(--text); }
  .nav.in { padding-inline-start: 26px; }
  .nav .label { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .init { display: grid; place-items: center; width: 20px; height: 20px; flex: none; border-radius: var(--r-in); background: var(--b-gray); font-size: 12px; font-weight: 600; }
  .tile { display: none; }
  .count { color: var(--text2); font-size: 12px; font-variant-numeric: tabular-nums; }
  .version { max-width: 9ch; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .cnt {
    display: grid; place-items: center; min-width: 18px; height: 18px; padding: 0 5px; border-radius: 99px;
    background: var(--b-orange); color: var(--t-orange); font-size: 12px; font-weight: 600;
  }
  .err { width: 8px; height: 8px; border-radius: 50%; background: var(--err); flex: none; }
  .empty { margin: 0; padding: 4px 8px; color: var(--text2); font-size: 12px; }
  .mob, .scrim { display: none; }

  /* The rail: icons and tiles. Names stay for a screen reader, cut from sight only. */
  .rail .top { flex-direction: column; height: auto; padding: 12px 8px; }
  .rail .brand { flex: none; }
  .rail .label { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); white-space: nowrap; }
  .rail .kbd, .rail .count, .rail .cnt { display: none; }
  .rail .find { margin: 0 8px 8px; padding: 0; justify-content: center; }
  .rail .nav { justify-content: center; padding: 0; }
  .rail .tile { display: grid; }
  .rail .err { position: absolute; top: 2px; right: 6px; }

  @media (max-width: 759px) {
    .side, .side.rail {
      position: fixed; z-index: 41; inset: 0 auto 0 0; width: min(280px, 85vw); height: auto;
      transform: translateX(-101%); visibility: hidden; box-shadow: var(--sh-high);
      transition: transform var(--med) var(--curve), visibility 0s var(--med);
    }
    .side.drawer { transform: none; visibility: visible; transition-delay: 0s; }
    .scrim { display: block; position: fixed; z-index: 40; inset: 0; border: 0; background: var(--overlay); }
    .desk { display: none; }
    .mob { display: inline-flex; }
    .nav, .find { min-height: 44px; }
    .kbd { display: none; }
  }
</style>
