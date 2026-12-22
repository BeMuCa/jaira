<script lang="ts">
  import type { Snippet } from 'svelte';
  import Icon from '@/shared/ui/Icon.svelte';

  let {
    title, open, q, scope, needsMe, error, onmenu, extra, warnings = [], toFile = 0, search = true,
    onquery, onneeds, onnew, onpick, onsearch,
  }: {
    title: string;
    open: number | null;
    q: string; // the filter in the address
    scope: string; // the repository it belongs to
    needsMe: boolean;
    onquery: (q: string) => void;
    onneeds: () => void;
    onnew: () => void;
    onpick: (which: 'people' | 'milestone' | 'tags') => void;
    onsearch: () => void;
    error?: string;
    onmenu: () => void;
    extra?: Snippet; // the update pill and the bell
    // What is wrong with the board's files, and how many finished tickets
    // wait to be filed; each chip is left out at nothing.
    warnings?: string[];
    toFile?: number;
    // false on a view with a filter of its own (Epics): the box would do nothing there.
    search?: boolean;
  } = $props();

  // The box holds its own text and tells the address 200 ms after the last key;
  // what the address says otherwise (a picker, back, another repo) replaces it.
  let text = $state('');
  let sent = '';
  let at = '';
  let timer: ReturnType<typeof setTimeout>;
  $effect(() => {
    if (q === sent && scope === at) return;
    clearTimeout(timer);
    at = scope;
    sent = text = q;
  });
  function typed() {
    clearTimeout(timer);
    timer = setTimeout(() => onquery((sent = text)), 200);
  }
  // Esc empties a filled box (not every browser does that itself); in an empty
  // one it gives the keys back to the board.
  function key(e: KeyboardEvent) {
    const input = e.currentTarget as HTMLInputElement;
    if (e.key !== 'Escape' || e.isComposing) return;
    if (!input.value) return input.blur();
    e.preventDefault();
    clearTimeout(timer);
    onquery((sent = text = ''));
  }
</script>

<header class="head">
  <button class="menu" onclick={onmenu} aria-label="Open menu"><Icon name="menu" /></button>
  <h1>{title}</h1>
  {#if open !== null}<span class="open">{open} open {open === 1 ? 'ticket' : 'tickets'}</span>{/if}
  {#if warnings.length > 0}
    <details class="chip warn">
      <summary title="Problems reading the board's files"><Icon name="warn" size={14} />{warnings.length}<span class="sr"> warnings</span></summary>
      <ul class="pop">{#each warnings as w}<li>{w}</li>{/each}</ul>
    </details>
  {/if}
  {#if toFile > 0}
    <details class="chip">
      <summary title="Finished tickets waiting in the terminal lane"><Icon name="file" size={14} />{toFile} to file</summary>
      <p class="pop">Run <code>jaira logbook --all</code> to file them.</p>
    </details>
  {/if}
  {#if error}<span class="error" title={error}>{error}</span>{/if}
  <span class="grow"></span>
  {@render extra?.()}
  {#if search}
    <label class="search">
      <Icon name="search" size={16} />
      <input id="board-filter" type="search" placeholder="Filter" aria-label="Filter tickets" bind:value={text} oninput={typed} onkeydown={key} />
    </label>
    <span class="picks">
      <button class="toggle" onclick={() => onpick('people')} title="Pick people (u)">People</button>
      <button class="toggle" onclick={() => onpick('milestone')} title="Pick milestones (M)">Milestones</button>
      <button class="toggle" onclick={() => onpick('tags')} title="Pick tags (t)">Tags</button>
    </span>
    <button class="toggle" class:on={needsMe} aria-pressed={needsMe} onclick={onneeds} title="Only what needs a person (h)">
      <Icon name="user" size={16} /><span>Needs me</span>
    </button>
  {/if}
  <button class="toggle" onclick={onsearch} title="Search all repositories (Ctrl/Cmd-K)" aria-label="Search all repositories">
    <Icon name="search" size={16} />
  </button>
  <button class="new" onclick={onnew} title="New ticket (n)" aria-label="New ticket">
    <Icon name="plus" size={16} /><span>New ticket</span>
  </button>
</header>

<style>
  .head { display: flex; align-items: center; flex-wrap: wrap; gap: 0.6rem; padding: 0.9rem 1.25rem; min-width: 0; }
  h1 { margin: 0; font-size: 1.15rem; font-weight: 650; letter-spacing: -0.01em; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .open { color: var(--muted); font-size: 0.9rem; }
  .error { color: var(--error); font-size: 0.85rem; max-width: 30ch; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .grow { flex: 1; }
  .chip { position: relative; }
  .chip summary {
    display: flex; align-items: center; gap: 0.3rem; padding: 0.1rem 0.55rem; cursor: pointer; list-style: none;
    border: 1px solid var(--line); border-radius: 999px; font-size: 0.8rem; color: var(--muted); background: var(--panel);
  }
  .chip summary::-webkit-details-marker { display: none; }
  .chip.warn summary { color: var(--waiting); border-color: var(--waiting); }
  .pop {
    position: absolute; z-index: 10; top: calc(100% + 0.3rem); left: 0; width: max-content; max-width: min(36rem, 80vw);
    margin: 0; padding: 0.5rem 0.75rem; list-style: none; font-size: 0.85rem; overflow-wrap: anywhere;
    background: var(--panel); border: 1px solid var(--line); border-radius: var(--radius-sm); box-shadow: var(--shadow);
  }
  .pop li + li { margin-top: 0.35rem; }
  .sr { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); }
  code { font-family: var(--mono); }
  .menu { display: none; border: 0; background: none; padding: 0.3rem; border-radius: var(--radius-sm); }
  .search {
    display: flex; align-items: center; gap: 0.4rem; padding: 0.3rem 0.65rem; color: var(--muted);
    border: 1px solid var(--line); border-radius: var(--radius-sm); background: var(--panel);
  }
  .search input { border: 0; background: none; outline: none; width: 11rem; min-width: 0; color: var(--text); }
  .search:focus-within { border-color: var(--accent); }
  .toggle, .new {
    display: flex; align-items: center; gap: 0.35rem; padding: 0.35rem 0.7rem;
    border: 1px solid var(--line); border-radius: var(--radius-sm); background: var(--panel);
    transition: background var(--ease), border-color var(--ease);
  }
  .toggle:hover { background: var(--hover); }
  .toggle.on { border-color: var(--waiting); color: var(--waiting); }
  .new { background: var(--text); color: var(--bg); border-color: var(--text); }
  .picks { display: flex; flex-wrap: wrap; gap: 0.35rem; }

  @media (max-width: 699px) {
    .head { padding: 0.7rem 0.75rem; }
    .menu { display: grid; }
    .grow { display: none; }
    .search { flex: 1 1 100%; order: 9; }
    .search input { width: 100%; }
    .toggle span, .new span { display: none; }
  }
</style>
