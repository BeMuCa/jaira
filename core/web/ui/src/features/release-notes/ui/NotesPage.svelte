<script lang="ts">
  import { markSeen, release } from '../model/release.svelte';

  let { repo }: { repo: string } = $props();

  let at = $state(0); // index into notes, 0 is the newest
  const info = $derived(release.info);
  const entry = $derived(info?.notes[at]);

  // Opening the view is reading it: the same record the terminal board writes.
  // An effect, not onMount: on a reload the page mounts before the fetch answers.
  let marked = '';
  $effect(() => {
    if (repo && marked !== repo && (release.info?.unread ?? 0) > 0) {
      marked = repo;
      void markSeen(repo);
    }
  });

  const older = () => {
    if (info && at < info.notes.length - 1) at++;
  };
  const newer = () => {
    if (at > 0) at--;
  };
  function onkey(e: KeyboardEvent) {
    if (e.defaultPrevented || e.metaKey || e.ctrlKey || e.altKey) return;
    if ((e.target as Element | null)?.closest?.('input, textarea, select, [contenteditable]')) return;
    if (e.key === 'ArrowLeft') older();
    else if (e.key === 'ArrowRight') newer();
  }

  // Backticks mark code, as the notes are written; nothing else is markup.
  const parts = (text: string) => text.split('`').map((t, i) => ({ t, code: i % 2 === 1 }));
</script>

<svelte:window onkeydown={onkey} />

<div class="notes">
  {#if release.error && !info}
    <p>The release notes could not be loaded.</p>
    <p class="muted">{release.error}</p>
  {:else if !info}
    <p class="muted">Loading…</p>
  {:else if !entry}
    <p class="muted">This build carries no release notes.</p>
  {:else}
    <h2>
      What is new
      {#if release.unread > 0}<span class="muted">since {info.since} · {release.unread} unread</span>{/if}
    </h2>
    <div class="pager">
      <button onclick={older} disabled={at >= info.notes.length - 1} aria-label="Older version">←</button>
      <h3>
        {entry.version}
        {#if at < release.unread}<span class="new">new</span>{/if}
      </h3>
      <span class="muted pos">{at + 1}/{info.notes.length}</span>
      <button onclick={newer} disabled={at === 0} aria-label="Newer version">→</button>
    </div>
    <ul>
      {#each entry.changes as c}
        <li class:important={c.important}>
          {#if c.important}<span class="bang" title="Needs you to act">!</span>{/if}
          <span>{#each parts(c.text) as p}{#if p.code}<code>{p.t}</code>{:else}{p.t}{/if}{/each}</span>
        </li>
      {/each}
    </ul>
  {/if}
</div>

<style>
  .notes { padding: 0.25rem 1.25rem 1.25rem; max-width: 52rem; }
  h2 { margin: 0.5rem 0 0.75rem; font-size: 1.05rem; font-weight: 650; }
  h2 .muted { font-weight: 400; font-size: 0.85rem; margin-left: 0.4rem; }
  .pager { display: flex; align-items: center; gap: 0.75rem; margin-bottom: 0.5rem; }
  .pager button {
    border: 1px solid var(--line); border-radius: var(--radius-sm); background: var(--panel);
    padding: 0.2rem 0.6rem; transition: background var(--ease);
  }
  .pager button:hover:not(:disabled) { background: var(--hover); }
  .pager button:disabled { opacity: 0.35; cursor: default; }
  h3 { margin: 0; font-size: 1rem; font-weight: 650; }
  .pos { font-variant-numeric: tabular-nums; font-size: 0.85rem; }
  .new { margin-left: 0.4rem; padding: 0.05rem 0.4rem; border-radius: 99px; font-size: 0.72rem; font-weight: 600; background: var(--accent); color: var(--bg); }
  ul { list-style: none; margin: 0; padding: 0; }
  li { display: flex; gap: 0.6rem; padding: 0.45rem 0; border-bottom: 1px solid var(--line); line-height: 1.45; overflow-wrap: anywhere; }
  li::before { content: '-'; color: var(--muted); }
  li.important { color: var(--waiting); font-weight: 600; }
  li.important::before { content: none; }
  .bang { flex: none; width: 1ch; text-align: center; }
  code { font-family: var(--mono); font-size: 0.92em; background: var(--well); padding: 0 0.25rem; border-radius: 4px; }
  .muted { color: var(--muted); }
</style>
