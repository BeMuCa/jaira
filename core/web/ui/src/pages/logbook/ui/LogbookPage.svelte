<script lang="ts">
  import { untrack } from 'svelte';
  import { act, busyOf, noticeOf, refusalOf, send, Unqueued } from '@/features/edit-ticket';
  import { createShown } from '@/shared/lib/shown';
  import { fetchLogbook } from '../api/logbook';
  import { byDay, how, type Entry } from '../model/list';

  // The tickets that left the board, by day. Read again whenever the live
  // board says something changed; App mounts one per repository.
  let { repo, refresh, onopen }: {
    repo: string;
    refresh: unknown;
    onopen: (board: string, id: string) => void; // a restored ticket on its board
  } = $props();

  let list = $state<Entry[] | null>(null);
  let loadError = $state('');
  // The last ticket brought back; board is '' for today's.
  let back = $state<{ id: string; handle: string; board: string } | null>(null);

  const shown = createShown(fetchLogbook, (x) => {
    list = x.data?.tickets ?? null;
    loadError = x.error;
  });
  $effect(() => {
    void refresh;
    const r = repo;
    untrack(() => void shown.load(r));
  });

  // The places without a Restore, and what the row says instead.
  const noRestore: Partial<Record<Entry['place'], string>> = {
    ref: '. Its file is not on this computer, so it cannot be restored here.',
    board: '. Its file is still among the tickets, so there is nothing to restore.',
  };

  const groups = $derived(byDay(list ?? []));

  async function restore(e: Entry) {
    let board = '';
    const ok = await act(repo, e.id, 'restore', async () => {
      const t = await send(repo, e.id, 'POST', '/restore');
      board = t.board;
      return t;
    }, true); // quiet: the row says the refusal itself
    if (ok) back = { id: e.id, handle: e.handle, board };
    void shown.load(repo);
  }
</script>

<div class="page">
  <div class="narrow">
    {#if back}
      <div class="back" role="status">
        <span>{back.handle} is back on the board</span>
        <button class="btn sm" onclick={() => back && onopen(back.board, back.id)}>Open</button>
      </div>
      {#if noticeOf(repo, back.id)}<p class="error" role="status">{noticeOf(repo, back.id)}</p>{/if}
      <Unqueued {repo} id={back.id} />
    {/if}
    {#if loadError}<p class="error" role="alert">The logbook could not be loaded: {loadError}</p>{/if}
    {#if list === null}
      {#if !loadError}<p class="muted">Loading…</p>{/if}
    {:else if !list.length}
      <p class="muted">The logbook is empty. Finished tickets land here when they are filed away.</p>
    {/if}
    {#each groups as g (g.day)}
      <section aria-label={g.label}>
        <h3>{g.label}</h3>
        <ul class="sheet">
          {#each g.rows as e (e.id)}
            <li class="set">
              <div class="row"><span class="id">{e.handle}</span><span class="title" title={e.title}>{e.title}</span></div>
              {#if !noRestore[e.place]}
                <button class="btn sm" disabled={busyOf(repo, e.id, 'restore')} aria-label="Restore {e.handle}" onclick={() => restore(e)}>Restore</button>
              {/if}
              <span class="sub">{how(e)}{noRestore[e.place] ?? ''}</span>
              {#if refusalOf(repo, e.id, 'restore')}<span class="sub error" role="alert">{refusalOf(repo, e.id, 'restore')}</span>{/if}
            </li>
          {/each}
        </ul>
      </section>
    {/each}
  </div>
</div>

<style>
  .narrow > p { margin: 0; }
  h3 { margin: 0; }
  .narrow ul.sheet { list-style: none; margin: 0; padding: 4px 16px; }
  .narrow .sheet li.set { padding: 10px 0; }
  .row { display: flex; align-items: center; gap: 8px; min-width: 0; }
  .id { font-family: var(--mono); font-size: 12px; color: var(--text2); flex: none; }
  .title { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .muted { color: var(--text2); }
  .error, .sub.error { color: var(--err-t); }
  .back { display: flex; align-items: center; gap: 12px; flex-wrap: wrap; }
</style>
