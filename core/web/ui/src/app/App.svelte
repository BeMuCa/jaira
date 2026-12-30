<script lang="ts">
  import { onMount } from 'svelte';
  import { boardIn } from '@/entities/board';
  import { fetchProjects, projectIn, withProject, type Project, type Projects } from '@/entities/project';
  import { fetchUnread } from '@/entities/message';
  import { goLive, live, onChange } from '@/entities/sync';
  import { ChooseName } from '@/features/choose-name';
  import { MessagesPage } from '@/pages/messages';
  import { ReviewPage } from '@/pages/review';
  import { WaitingPage } from '@/pages/waiting';
  import { useProject } from '@/shared/api';
  import { useSetting } from '@/shared/lang';
  import { clock } from '@/shared/lib';
  import { Frame, pageOf, type Counted } from '@/widgets/frame';

  const REFRESH_MS = 60_000;
  // Older than this, the page has missed a read of its own.
  const COUNTED_MS = 1.5 * REFRESH_MS;
  const TITLES = { waiting: 'Waiting for me', messages: 'Messages', overview: 'Overview', board: 'Board' };

  let known = $state.raw<Projects>();
  let error = $state('');
  let key = $state(projectIn(location.search));
  // The project the page below shows. Once there it stays: what a person typed
  // must not go because the list failed to name the project once.
  let shown = $state.raw<Project>();
  let page = $state(pageOf(location.pathname, location.hash));
  // The board the page Board shows, '' for all, and the names to choose from,
  // which that page reads. The other pages only carry the choice along.
  let board = $state(boardIn(location.search));
  let boards = $state.raw<string[]>([]);
  // How many tickets the page below has read as waiting, and when: once its
  // reads fail or hang, the list of projects is what is known.
  let counted = $state.raw<Counted & { at: number }>();

  // What is not read in Messages; undefined while nobody knows.
  let unread = $state<number>();

  const current = $derived(known?.projects.find((p) => p.key === key));

  let loads = 0;
  async function load() {
    const n = ++loads;
    try {
      const got = await fetchProjects();
      if (n !== loads) return;
      known = got;
      useSetting(got.language ?? '');
      if (counted && Date.now() - counted.at > COUNTED_MS) counted = undefined;
      error = '';
    } catch (e) {
      if (n === loads) error = (e as Error).message;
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
    // Messages counts what it shows itself.
    if (shown && page !== 'messages') unread = await fetchUnread().then((u) => u.unread, () => undefined);
  }

  onChange(load);
  $effect(() => { if (shown) return goLive(); });

  onMount(() => {
    void load();
    // Once a project is shown, its connection says when to read.
    const back = () => { if (!shown && document.visibilityState === 'visible') void load(); };
    const t = setInterval(back, REFRESH_MS);
    const go = () => { page = pageOf(location.pathname, location.hash); };
    document.addEventListener('visibilitychange', back);
    addEventListener('hashchange', go);
    return () => {
      clearInterval(t);
      document.removeEventListener('visibilitychange', back);
      removeEventListener('hashchange', go);
    };
  });
</script>

<svelte:head><title>{TITLES[page]} – jaira</title></svelte:head>

<Frame projects={known?.projects ?? []} project={key} {page} {counted} {unread} {boards} bind:board>
  {#if error && !shown}<p class="text-destructive" role="alert">jaira web did not answer: {error}</p>{/if}
  {#if known && known.projects.length === 0 && !shown}
    <h1>No project yet</h1>
    <p class="mt-2 max-w-prose">jaira knows no board on this computer. Run <code>jaira init</code> in a repository, or <code>jaira projects add &lt;folder&gt;</code> for one that has a board: it then appears here without a restart.</p>
  {:else if current?.error}
    <p class="text-destructive mb-3" role="alert">{current.name} cannot be opened: {current.error}</p>
  {:else if known && key !== '' && !current}
    <p class="text-destructive mb-3" role="alert">jaira does not know the project {key} on this computer (any more). Choose another one, or run <code>jaira board</code> in its folder.</p>
  {/if}
  <!-- Not where the list above says why there is no answer. -->
  {#if live.lostSince && current && !current.error}
    <p class="border-destructive text-destructive bg-background sticky top-16 z-10 mb-3 rounded-lg border px-3 py-2 md:top-2" role="alert">
      Offline: jaira web has not answered since {clock(live.lostSince)}. Is the command still running? What you see may be out of date; it is read again as soon as jaira web answers.
    </p>
  {/if}

  <!-- 'jaira web' answers both addresses with this one build. -->
  {#if shown}
    <ChooseName />
    {#if page === 'board'}<ReviewPage project={shown} bind:board bind:boards />{:else if page === 'messages'}<MessagesPage project={shown} onunread={(n) => (unread = n)} />{:else}<WaitingPage project={shown} isOverview={page === 'overview'} oncounted={(c) => (counted = { ...c, at: Date.now() })} />{/if}
  {/if}
</Frame>
