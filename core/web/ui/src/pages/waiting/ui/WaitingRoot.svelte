<script lang="ts">
  import { onMount } from 'svelte';
  import { elsewhereText, fetchProjects, projectHref, projectIn, withProject, type Project, type Projects } from '@/entities/project';
  import { watchUnread } from '@/entities/message';
  import { goLive, live } from '@/entities/sync';
  import { useProject } from '@/shared/api';
  import { clock } from '@/shared/lib';
  import { emptyRoute, format } from '@/shared/lib/route';
  import WaitingPage from './WaitingPage.svelte';

  const REFRESH_MS = 60_000;

  let known = $state.raw<Projects>();
  let error = $state('');
  let key = $state(projectIn(location.search));
  // The project the page below shows. Once there it stays: what a person typed
  // must not go because the list failed to name the project once.
  let shown = $state.raw<Project>();
  // Waiting and Overview are one page under two hashes, so what was typed and
  // unlocked there stays when the person goes from one to the other.
  let isOverview = $state(location.hash === '#overview');

  const projects = $derived(known?.projects ?? []);
  const current = $derived(projects.find((p) => p.key === key));
  const elsewhere = $derived(elsewhereText(projects, key));
  const counted = (p: Project) => (p.waiting === null ? 'not counted' : `${p.waiting} waiting`);
  // What is not read in Messages; undefined while nobody knows.
  let unread = $state<number>();
  $effect(() => { if (shown) return watchUnread(shown.key, (n) => (unread = n)); });
  $effect(() => { if (shown) return goLive(shown.key); });
  const title = $derived(isOverview ? 'Overview' : 'Waiting for me');

  async function load() {
    try {
      known = await fetchProjects();
      error = '';
    } catch (e) {
      error = (e as Error).message;
      return;
    }
    if (key === '' && known.start !== '') {
      key = known.start;
      history.replaceState(null, '', location.pathname + withProject(location.search, key) + location.hash);
    }
    const p = known.projects.find((p) => p.key === key);
    if (shown === undefined && p && !p.error) {
      useProject(p.key);
      shown = p;
    }
  }

  onMount(() => {
    void load();
    const t = setInterval(load, REFRESH_MS);
    const back = () => { if (document.visibilityState === 'visible') void load(); };
    const go = () => { isOverview = location.hash === '#overview'; };
    document.addEventListener('visibilitychange', back);
    addEventListener('hashchange', go);
    return () => {
      clearInterval(t);
      document.removeEventListener('visibilitychange', back);
      removeEventListener('hashchange', go);
    };
  });
</script>

<svelte:head><title>{title} – jaira</title></svelte:head>

<div class="wait-page">
  <header>
    <h1>{title}</h1>
    <a href={key ? `/?repo=${encodeURIComponent(key)}` : '/'}>Board</a>
  </header>
  <!-- Links, not buttons: another project is another page, which can be shared. -->
  {#if projects.length > 1}
    <details class="wait-card">
      <summary><b>{current?.name ?? 'Choose a project'}</b>{#if elsewhere} <span class="muted">{elsewhere}</span>{/if}</summary>
      <ul>
        {#each projects as p (p.key)}
          <li>
            <a href={projectHref('/waiting', p.key) + location.hash} aria-current={p.key === key ? 'page' : undefined}>
              <span>{p.name}</span>{#if !p.error}<span class="muted">{counted(p)}</span>{/if}
            </a>
            {#if p.error}<p class="tone-bad why">Cannot be opened: {p.error}</p>{/if}
            {#if p.problem}<p class="tone-bad why">{p.waiting === null ? 'Not counted' : 'More may wait here'}: {p.problem}</p>{/if}
          </li>
        {/each}
      </ul>
    </details>
  {/if}
  {#if shown}
    <nav class="tabs" aria-label="Pages">
      <a class="btn" href="#waiting" aria-current={isOverview ? undefined : 'page'}>Waiting</a>
      <a class="btn" href="#overview" aria-current={isOverview ? 'page' : undefined}>Overview</a>
      <a class="btn" href={'/' + format({ ...emptyRoute, repo: shown.key, view: 'messages' })} aria-label={unread ? `Messages, ${unread} unread` : undefined}>
        Messages{#if unread}<span class="badge orange">{unread > 99 ? '99+' : unread}</span>{/if}
      </a>
    </nav>
  {/if}

  {#if error && !shown}<p class="tone-bad why" role="alert">jaira web did not answer: {error}</p>{/if}
  {#if known && projects.length === 0 && !shown}
    <p>jaira knows no board on this computer. Run <code>jaira init</code> in a repository, or <code>jaira projects add &lt;folder&gt;</code> for one that has a board: it then appears here without a restart.</p>
  {:else if current?.error}
    <p class="tone-bad why" role="alert">{current.name} cannot be opened: {current.error}</p>
  {:else if known && key !== '' && !current}
    <p class="tone-bad why" role="alert">jaira does not know the project {key} on this computer (any more). Choose another one, or run <code>jaira board</code> in its folder.</p>
  {/if}

  <!-- Not where the list above says why there is no answer. -->
  {#if live.lostSince && current && !current.error}
    <p class="tone-bad why" role="alert">Offline: jaira web has not answered since {clock(live.lostSince)}. Is the command still running? What you see may be out of date; it is read again as soon as jaira web answers.</p>
  {/if}

  {#if shown}<WaitingPage project={shown} {isOverview} />{/if}
</div>

<style>
  header { display: flex; justify-content: space-between; align-items: center; gap: 0.75rem; }
  h1 { margin: 0; font-size: 1.6rem; line-height: 1.15; }
  header a, summary, li a { min-height: 44px; }
  header a { display: inline-flex; align-items: center; justify-content: center; min-width: 44px; color: inherit; }
  summary { display: flex; flex-wrap: wrap; align-items: center; gap: 0.5rem; cursor: pointer; }
  summary::after { content: '▾'; margin-left: auto; color: var(--text2); }
  details[open] summary::after { content: '▴'; }
  ul { list-style: none; margin: 0; padding: 0; }
  li a { display: flex; justify-content: space-between; align-items: center; gap: 0.75rem; color: inherit; text-decoration: none; }
  li a[aria-current] { font-weight: 600; }
  nav a { display: flex; align-items: center; justify-content: center; text-decoration: none; }
  nav a[aria-current] { font-weight: 600; box-shadow: inset 0 0 0 2px var(--accent); }
  .why { color: var(--tone); white-space: pre-line; }
</style>
