<script lang="ts">
  import { onMount } from 'svelte';
  import { markSeen, release } from '../model/release.svelte';

  let { repo }: { repo: string } = $props();

  // The newest is first; the first release.unread of them are new.
  const info = $derived(release.info);
  let root: HTMLElement;
  // The version the arrows are on, and where its jump left the scroller.
  let at = 0;
  let left = -1;

  // All views share one scroller: the page before must not decide where this one starts.
  onMount(() => root.closest('.view')!.scrollTo(0, 0));

  // Opening the view is reading it: the same record the terminal board writes.
  // An effect, not onMount: on a reload the page mounts before the fetch answers.
  let marked = '';
  $effect(() => {
    if (repo && marked !== repo && (release.info?.unread ?? 0) > 0) {
      marked = repo;
      void markSeen(repo);
    }
  });

  // Left goes to the older version, right to the newer, its heading at the top.
  function onkey(e: KeyboardEvent) {
    if (e.defaultPrevented || e.metaKey || e.ctrlKey || e.altKey) return;
    if ((e.target as Element | null)?.closest?.('input, textarea, select, [contenteditable]')) return;
    const step = e.key === 'ArrowLeft' ? 1 : e.key === 'ArrowRight' ? -1 : 0;
    const heads = [...root.querySelectorAll('h2')];
    const view = root.closest('.view');
    if (!step || !heads.length || !view) return;
    // Scrolled by hand: the release being read is the last one whose heading has
    // reached the top. After a jump the count holds: a short last one never gets there.
    if (view.scrollTop !== left) {
      const line = view.getBoundingClientRect().top + 16;
      at = Math.max(heads.findLastIndex((h) => h.getBoundingClientRect().top <= line), 0);
    }
    at = Math.min(Math.max(at + step, 0), heads.length - 1);
    heads[at].scrollIntoView({ block: 'start' });
    left = view.scrollTop;
  }

  // Backticks mark code, as the notes are written; nothing else is markup.
  const parts = (text: string) => text.split('`').map((t, i) => ({ t, code: i % 2 === 1 }));
</script>

<svelte:window onkeydown={onkey} />

<div class="page notes" bind:this={root}>
  <div class="narrow">
    {#if release.error && !info}
      <p>The release notes could not be loaded.</p>
      <p class="muted">{release.error}</p>
    {:else if !info}
      <p class="muted">Loading…</p>
    {:else if !info.notes.length}
      <p class="muted">This build carries no release notes.</p>
    {:else}
      {#if release.unread > 0}<p class="muted">What is new since {info.since} · {release.unread} unread</p>{/if}
      {#each info.notes as entry, i (entry.version)}
        <section>
          <div class="head">
            <h2>{entry.version === 'Unreleased' ? 'Next release' : entry.version}</h2>
            {#if entry.version === 'Unreleased'}<span class="badge blue">On this branch</span>{/if}
            {#if i < release.unread}<span class="badge blue">New</span>{/if}
          </div>
          <div class="sheet">
            <ul>
              {#each entry.changes as c}
                <li class:important={c.important}>
                  {#if c.important}<span class="bang" title="Needs you to act">!</span>{/if}
                  <span>{#each parts(c.text) as p}{#if p.code}<code>{p.t}</code>{:else}{p.t}{/if}{/each}</span>
                </li>
              {/each}
            </ul>
          </div>
        </section>
      {/each}
    {/if}
  </div>
</div>

<style>
  p { margin: 0; }
  .head { display: flex; align-items: center; flex-wrap: wrap; gap: 8px; }
  h2 { margin: 0; scroll-margin-top: 8px; }
  ul { list-style: none; margin: 0; padding: 0; }
  li { display: flex; gap: 10px; padding: 8px 0; border-bottom: 1px solid var(--line); overflow-wrap: anywhere; }
  li:first-child { padding-top: 0; }
  li:last-child { border: 0; padding-bottom: 0; }
  li > span:last-child { min-width: 0; }
  li.important { color: var(--t-orange); font-weight: 600; }
  .bang { flex: none; width: 1ch; text-align: center; }
  code { font-family: var(--mono); font-size: 12px; background: var(--neutral); padding: 0 4px; border-radius: 4px; }
  .muted { color: var(--text2); }
</style>
