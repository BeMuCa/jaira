<script lang="ts">
  import { onMount } from 'svelte';
  import { fetchSync } from '@/entities/sync';
  import { clock } from '@/shared/lib';
  import { fetchWaiting } from '../api/waiting';
  import { cardsOf, passes, type Card, type Show } from '../model/waiting';
  import WaitingCard from './WaitingCard.svelte';

  const REFRESH_MS = 60_000;
  const TABS: [Show, string][] = [['all', 'All'], ['acceptance', 'Acceptance'], ['questions', 'Questions']];

  let cards = $state<Card[]>([]);
  let me = $state('');
  let problems = $state<string[]>([]);
  let error = $state('');
  // Why the command last failed to fetch: the list is then only as new as
  // this clone, however often it is read.
  let fetchError = $state('');
  // When the list on screen was read; undefined until the first answer.
  let readAt = $state<string>();
  let now = $state(Date.now());
  let show = $state<Show>('all');
  // The one card that is unfolded; the first until the person chose.
  let chosen = $state<string | null>();

  const shown = $derived(cards.filter((c) => passes(c, show)));
  const open = $derived(chosen === undefined ? shown[0]?.key : chosen);

  // Only the load started last may write the page: a slow older answer would
  // put back what the newer one replaced.
  let loads = 0;
  async function load() {
    const n = ++loads;
    try {
      const [answer, sync] = await Promise.all([fetchWaiting(), fetchSync()]);
      if (n !== loads) return;
      cards = cardsOf(answer);
      me = answer.me;
      problems = answer.problems;
      fetchError = sync.fetch_error ?? '';
      readAt = new Date().toISOString();
      error = '';
    } catch (e) {
      if (n === loads) error = (e as Error).message;
    }
    now = Date.now();
  }

  onMount(() => {
    void load();
    const t = setInterval(load, REFRESH_MS);
    // A phone stops the timer while the page is in the background.
    const back = () => { if (document.visibilityState === 'visible') void load(); };
    document.addEventListener('visibilitychange', back);
    return () => {
      clearInterval(t);
      document.removeEventListener('visibilitychange', back);
    };
  });
</script>

<svelte:head><title>Waiting for me – jaira</title></svelte:head>

<div class="page">
  <header>
    <h1>Waiting for me</h1>
    <a href="/">Epics</a>
  </header>
  {#if readAt}<p class="muted">{me} · read {clock(readAt)}</p>{/if}
  {#if error}
    <p class="error" role="alert">jaira web did not answer: {error}.{readAt ? ' The list below may be out of date.' : ''}</p>
  {/if}
  {#if fetchError}
    <p class="error" role="alert">The remote was not reached, so what others wrote since is missing here: {fetchError}</p>
  {/if}
  {#each problems as problem, i (i)}<p class="error" role="alert">This list may be incomplete: {problem}</p>{/each}

  <nav aria-label="Filter">
    {#each TABS as [key, label] (key)}
      <button aria-pressed={show === key} onclick={() => { show = key; chosen = undefined; }}>
        {label} {cards.filter((c) => passes(c, key)).length}
      </button>
    {/each}
  </nav>

  <main>
    {#each shown as card (card.key)}
      <WaitingCard {card} {now} open={open === card.key} ontoggle={() => (chosen = open === card.key ? null : card.key)} />
    {:else}
      {#if readAt}<p class="empty">{cards.length === 0 ? 'Nothing waits for you.' : 'Nothing of this kind.'}</p>{:else if !error}<p class="empty">Loading…</p>{/if}
    {/each}
  </main>
</div>

<style>
  .page { max-width: 640px; margin: 0 auto; font-size: 1rem; overflow-wrap: anywhere; }
  header { display: flex; justify-content: space-between; align-items: center; gap: 0.75rem; }
  h1 { margin: 0; font-size: 1.6rem; line-height: 1.15; }
  a { display: inline-flex; align-items: center; justify-content: center; min-width: 44px; min-height: 44px; color: inherit; }
  p { margin: 0.25rem 0; }
  .muted { color: var(--muted); }
  .error { color: var(--error); }
  .empty { padding: 3rem 1rem; text-align: center; color: var(--muted); }
  nav { display: flex; gap: 0.5rem; margin: 0.75rem 0 1rem; }
  nav button {
    flex: 1 1 auto; min-height: 44px; padding: 0.4rem 0.3rem; font: inherit; color: inherit;
    background: var(--panel); border: 1px solid var(--line); border-radius: 10px; cursor: pointer;
  }
  nav button[aria-pressed='true'] { background: var(--text); border-color: var(--text); color: var(--bg); }
  nav button:focus-visible, a:focus-visible { outline: 3px solid var(--accent); outline-offset: 2px; }
</style>
