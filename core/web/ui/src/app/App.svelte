<script lang="ts">
  import { onMount } from 'svelte';
  import { fetchProjects, projectIn, ProjectSwitch, withProject, type Project, type Projects } from '@/entities/project';
  import { ReviewPage } from '@/pages/review';
  import { WaitingPage } from '@/pages/waiting';
  import { useProject } from '@/shared/api';

  const REFRESH_MS = 60_000;

  let known = $state.raw<Projects>();
  let error = $state('');
  let key = $state(projectIn(location.search));
  // The project the page below shows. Once there it stays: what a person typed
  // must not go because the list failed to name the project once.
  let shown = $state.raw<Project>();

  const current = $derived(known?.projects.find((p) => p.key === key));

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
    document.addEventListener('visibilitychange', back);
    return () => {
      clearInterval(t);
      document.removeEventListener('visibilitychange', back);
    };
  });
</script>

{#if known && known.projects.length > 0}<ProjectSwitch projects={known.projects} current={key} />{/if}
<div class="note">
  {#if error && !shown}<p class="error" role="alert">jaira web did not answer: {error}</p>{/if}
  {#if known && known.projects.length === 0 && !shown}
    <h1>No project yet</h1>
    <p>jaira knows no board on this computer. Run <code>jaira init</code> in a repository, or <code>jaira projects add &lt;folder&gt;</code> for one that has a board: it then appears here without a restart.</p>
  {:else if current?.error}
    <p class="error" role="alert">{current.name} cannot be opened: {current.error}</p>
  {:else if known && key !== '' && !current}
    <p class="error" role="alert">jaira does not know the project {key} on this computer (any more). Choose another one above, or run <code>jaira board</code> in its folder.</p>
  {/if}
</div>

<!-- 'jaira web' answers both addresses with this one build. -->
{#if shown}
  {#if location.pathname === '/waiting'}<WaitingPage project={shown} />{:else}<ReviewPage project={shown} />{/if}
{/if}

<style>
  .note { max-width: 640px; margin: 0 auto; overflow-wrap: anywhere; }
  h1 { font-size: 1.4rem; }
  .error { color: var(--error); }
</style>
