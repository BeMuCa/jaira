<script lang="ts">
  import type { Snippet } from 'svelte';
  import Icon from '@/shared/ui/Icon.svelte';
  import Popover from '@/shared/ui/Popover.svelte';

  let {
    title, open, q, scope, controls, needsMe, needs, create, off, onmenu, agents, filters, update, bell, warnings = [], toFile = 0,
    onquery, onneeds, onnew, onfile,
  }: {
    title: string;
    open: number | null;
    q: string; // the filter in the address
    scope: string; // the repository it belongs to
    // The filter box, the menus and Needs me: the Board view's only.
    controls: boolean;
    needsMe: boolean;
    needs: number; // tickets waiting for a person
    create: string; // what the button says; '' is no button
    off: boolean; // nothing can be written yet
    onquery: (q: string) => void;
    onneeds: () => void;
    onnew: () => void;
    onfile: () => void; // the File away question
    onmenu: () => void;
    agents: Snippet;
    filters: Snippet;
    update: Snippet;
    bell: Snippet;
    // What is wrong with the board's files, and how many finished tickets
    // wait to be filed; each badge is left out at nothing.
    warnings?: string[];
    toFile?: number;
  } = $props();

  // The box holds its own text and tells the address 200 ms after the last key,
  // or when it loses the focus: a tick pressed right after typing keeps the
  // text. What the address says otherwise (a menu, back, another repo)
  // replaces it.
  let text = $state('');
  let sent = '';
  let at = '';
  let timer: ReturnType<typeof setTimeout> | undefined;
  $effect(() => {
    if (q === sent && scope === at) return;
    drop();
    at = scope;
    sent = text = q;
  });
  function drop() {
    clearTimeout(timer);
    timer = undefined;
  }
  function send() {
    if (timer === undefined) return;
    drop();
    onquery((sent = text));
  }
  function typed() {
    drop();
    timer = setTimeout(send, 200);
  }
  // Esc empties a filled box (not every browser does that itself); in an empty
  // one it gives the keys back to the board.
  function key(e: KeyboardEvent) {
    const input = e.currentTarget as HTMLInputElement;
    if (e.key !== 'Escape' || e.isComposing) return;
    if (!input.value) return input.blur();
    e.preventDefault();
    drop();
    onquery((sent = text = ''));
  }

  let warnButton = $state<HTMLButtonElement>();
  let shown = $state(false);
</script>

<div class="wrap">
  <header class="head">
    <button class="btn ghost ico menu" onclick={onmenu} aria-label="Open menu"><Icon name="menu" /></button>
    <h1>{title}</h1>
    {#if open !== null && controls}<span class="open">{open} open</span>{/if}
    <span class="badges">
      {#if warnings.length > 0}
        <button bind:this={warnButton} class="badge orange" title="Problems reading the board's files" onclick={() => (shown = true)}>
          <Icon name="warn" size={12} />{warnings.length}<span class="sr"> warnings</span>
        </button>
      {/if}
      {#if toFile > 0}
        <button class="badge" title="File away the finished tickets" onclick={onfile}>
          <Icon name="file" size={12} />{toFile} to file
        </button>
      {/if}
      {@render update()}
    </span>
    <span class="grow"></span>
    <span class="break"></span>
    {#if controls}
      <span class="agents-slot">{@render agents()}</span>
      <label class="filter">
        <Icon name="filter" />
        <input id="board-filter" type="search" placeholder="Filter, or tag:web" aria-label="Filter tickets" bind:value={text} oninput={typed} onkeydown={key} onblur={send} />
        <span class="kbd" aria-hidden="true">/</span>
      </label>
      <span class="filters-slot">{@render filters()}</span>
      <button class="btn needs" class:on={needsMe} aria-pressed={needsMe} aria-label="Needs me" onclick={onneeds} title="Only what needs a person (h)">
        <Icon name="user" /><span class="txt">Needs me</span>{#if needs}<span class="cnt">{needs}</span>{/if}
      </button>
    {/if}
    <span class="bell-slot">{@render bell()}</span>
    {#if create}
      <button class="btn primary new" disabled={off} onclick={onnew} title="{create} (n)" aria-label={create}>
        <Icon name="plus" /><span class="txt">{create}</span>
      </button>
    {/if}
  </header>
</div>

{#if shown && warnButton}
  <Popover label="Warnings" anchor={warnButton} width={480} onclose={() => (shown = false)}>
    <ul class="list">{#each warnings as w}<li>{w}</li>{/each}</ul>
  </Popover>
{/if}

<style>
  .wrap { container: head / inline-size; }
  .head { display: flex; align-items: center; flex-wrap: wrap; gap: 8px; min-height: 56px; padding: 12px 20px 8px; }
  h1 { margin: 0; min-width: 0; font-size: 20px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .open { color: var(--text2); font-size: 12px; font-variant-numeric: tabular-nums; }
  .badges { display: flex; flex-wrap: wrap; gap: 6px; }
  .badges:empty { display: none; }
  .badges :global(button.badge) { border: 0; }
  .grow { flex: 1; }
  .break, .menu { display: none; }
  .agents-slot, .filters-slot, .bell-slot { display: contents; }
  .filter {
    display: flex; align-items: center; gap: 8px; width: 220px; height: 32px; padding: 0 8px 0 10px; border-radius: var(--r-el);
    background: var(--surface); box-shadow: inset 0 0 0 1px var(--line2); color: var(--icon2);
  }
  .filter:focus-within { box-shadow: inset 0 0 0 1px var(--info), 0 0 0 2px color-mix(in srgb, var(--info) 30%, transparent); }
  .filter input { flex: 1; min-width: 0; width: 100%; border: 0; background: none; outline: 0; color: var(--text); }
  .filter input::placeholder { color: var(--text2); opacity: 1; }
  .cnt {
    display: inline-grid; place-items: center; min-width: 18px; height: 18px; padding: 0 5px; border-radius: 99px;
    background: var(--b-orange); color: var(--t-orange); font-size: 12px; font-weight: 600; font-variant-numeric: tabular-nums;
  }
  .list { margin: 0; padding: 4px 8px; list-style: none; overflow-wrap: anywhere; white-space: pre-line; }
  .list li + li { margin-top: 6px; }
  .sr { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); }

  @container head (max-width: 980px) {
    .head :global(.txt), .open, .kbd { display: none; }
    .head { column-gap: 6px; }
    .filter { flex: 1 1 100px; width: auto; max-width: 168px; min-width: 0; }
  }

  @media (max-width: 759px) {
    .head { padding: 8px 12px; }
    .menu { display: inline-flex; }
    h1 { flex: 1; }
    .grow { display: none; }
    .filter { order: 9; flex: 1 1 100px; width: auto; min-width: 0; height: 44px; }
    .bell-slot > :global(*) { order: 1; }
    .new { order: 2; }
    .badges { order: 3; flex-basis: 100%; }
    .break { display: block; order: 8; flex-basis: 100%; height: 0; margin-top: -8px; }
    .filters-slot > :global(*) { order: 10; }
    .needs { order: 11; }
    .agents-slot > :global(*) { order: 12; }
  }
</style>
