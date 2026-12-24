<script lang="ts">
  import { untrack } from 'svelte';
  import { dateTime } from '@/shared/lib';
  import MessageCard from './MessageCard.svelte';
  import { askedMessage, type Asked } from '../model/ask';
  import { messageOf } from '../model/message';
  import { ageOf, clockOf, daysOf, heldFirst, HISTORY_DAYS, lastAt, PR_GROUPS, reportKey, TABS, theirsTitle, withBoard, words, type OverviewKind, type Row, type Stands, type Tab } from '../model/overview';

  // now is on the computer's clock. askOf: the last press for a view, or for
  // its reports older than that time; onread asks the cockpit
  // for it, onopen only where what stands here is not fresh.
  let { stands, now, askOf, onread, onopen }: {
    stands: Stands; now: number; askOf: (kind: OverviewKind, before?: string) => Asked | undefined;
    onread: (kind: OverviewKind, before?: string) => void; onopen: (kind: OverviewKind) => void;
  } = $props();

  let tab = $state<Tab>('workers');
  const kind = $derived(TABS.find(([key]) => key === tab)![2]);
  const stand = $derived(stands[kind]);
  const asked = $derived(askOf(kind));
  const isReading = $derived(asked?.state === 'asking');
  const reports = $derived(stands['overview-reports']);
  const older = $derived(askOf('overview-reports', reports && lastAt(reports.data)));

  // Once per opening: a view that failed is read again when the person says so.
  // By the tab: Queue and Log are one read, and each is opened.
  $effect(() => {
    void tab;
    untrack(() => onopen(kind));
  });
</script>

{#snippet rows(title: string, list: readonly Row[])}
  <h2>{title} ({list.length})</h2>
  {#each list as r (r.id)}
    <article>
      <p class="meta"><b>{r.id}</b> <span>{withBoard(r.lane, r.board)}</span>{#if r.who} <span>{r.who}</span>{/if}</p>
      <p>{r.title}</p>
      {#if r.reason}<p class="muted">{r.reason}</p>{/if}
    </article>
  {:else}<p class="muted">{words.none}</p>{/each}
{/snippet}

<nav aria-label="Overview">
  {#each TABS as [key, label] (key)}
    <button aria-pressed={tab === key} onclick={() => (tab = key)}>{label}</button>
  {/each}
</nav>

<div class="stand">
  <p class="muted" role="status">
    {#if stand}As of {dateTime(new Date(stand.at).toISOString())}, {ageOf(stand.at, now)}, read by session {stand.session}{:else if isReading}Asking the cockpit…{:else}Never read yet{/if}
  </p>
  <button disabled={isReading} onclick={() => onread(kind)}>{isReading ? 'reading…' : 'Reload'}</button>
</div>
{#if asked?.state === 'failed'}<MessageCard message={askedMessage(asked, undefined, stand ? 'This is the last state known.' : '')} isAlert />{/if}

{#if tab === 'workers' && stands['overview-workers']}
  {@const view = stands['overview-workers'].data}
  {@render unread(view.missing)}
  {#each heldFirst(view.workers) as w, i (i)}
    <article class:held={w.state === 'blocked' || w.state === 'question'}>
      <p class="meta"><b>{w.id}</b> <span>{withBoard(w.lane, w.board)}</span> <span>{w.role}</span></p>
      <p><span class="state {w.state}">{words.states[w.state]}</span> <span class="muted">seen for {w.seen}</span></p>
      <p>{w.title}</p>
      {#if w.stands}<p class="muted">{w.stands}</p>{/if}
      {#if w.report}<p>Last report: {w.report}</p>{/if}
    </article>
  {:else}<p class="empty">{words.noWorkers}</p>{/each}
{:else if tab === 'queue' && stands['overview-board']}
  {@const view = stands['overview-board'].data}
  {@render unread(view.missing)}
  {#if view.theirs.length > 0}
    <h2>{theirsTitle(view.theirs.length, [...new Set(view.theirs.map((x) => x.assignee))])}</h2>
    {#each view.theirs as x (x.id)}
      <article>
        <p class="meta"><b>{x.id}</b> <span>{withBoard(x.lane, x.board)}</span> <span>{x.assignee}</span>{#if x.verdict} <span>{x.verdict}</span>{/if}</p>
        {#if x.question}<p class="lines">{x.question}</p>{/if}
      </article>
    {/each}
  {/if}
  {#if view.owed.length > 0}{@render rows(words.owed, view.owed)}{/if}
  {@render rows(words.working, view.working)}
  {@render rows(words.queue, view.queue)}
  {@render rows(words.parked, view.parked)}
{:else if tab === 'log' && stands['overview-board']}
  {@const view = stands['overview-board'].data}
  {@render unread(view.missing)}
  <h2>{words.history(HISTORY_DAYS)}</h2>
  {#each daysOf(view.history.flatMap((d) => d.events)) as d (d.day)}
    <h3>{d.day}</h3>
    {#each d.events as e (e.kind + e.id)}
      <article>
        <p class="meta"><b>{e.id}</b> <span>{clockOf(e.at)}</span> <span>{withBoard(e.lane, e.board)}</span></p>
        <p>{e.title}</p>
        <p class="muted">{e.kind === 'created' ? words.created : words.putBack}{e.who ? words.by + e.who : ''}</p>
      </article>
    {/each}
  {:else}<p class="muted">{words.none}</p>{/each}
{:else if tab === 'prs' && stands['overview-prs']}
  {@const all = stands['overview-prs'].data.rows}
  {#each PR_GROUPS as group (group)}
    {@const list = all.filter((p) => p.group === group)}
    {#if list.length > 0}
      <h2>{words.prGroups[group]} ({list.length})</h2>
      {#each list as p (p.number)}
        <article>
          <p class="meta">{#if p.url}<a href={p.url} target="_blank" rel="noreferrer">#{p.number}</a>{:else}<b>#{p.number}</b>{/if} <span>{p.tickets.length > 0 ? p.tickets.join(', ') : words.prNoTicket}</span>{#if p.draft} <span>{words.prDraft}</span>{/if}</p>
          <p>{p.title}</p>
          {#if p.reason}<p class="muted">{p.reason}</p>{/if}
        </article>
      {/each}
    {/if}
  {/each}
  {#if all.length === 0}<p class="empty">No pull request is open.</p>{/if}
{:else if tab === 'reports' && reports}
  {#each reports.data.reports as r (reportKey(r))}
    <article>
      <p class="meta"><b>{r.ticket}</b> <span>{dateTime(r.at)}</span> <span>{r.origin}</span>{#if r.held} <span class="warn">{r.held}</span>{/if}{#if r.isNew} <span class="warn">new</span>{/if}</p>
      <p class="muted">{r.session ? `reached session ${r.session}${r.session === reports.session ? ', the cockpit that answered here' : ''}` : 'session not recorded'}</p>
      <p class="lines">{r.text}</p>
    </article>
  {:else}<p class="empty">No agent reports are kept for this project.</p>{/each}
  {#if reports.data.older > 0}
    <button class="older" disabled={older?.state === 'asking'} onclick={() => onread('overview-reports', lastAt(reports.data))}>{older?.state === 'asking' ? 'reading…' : `${reports.data.older} older`}</button>
    {#if older?.state === 'failed'}<MessageCard message={askedMessage(older)} isAlert />{/if}
  {/if}
{/if}

{#snippet unread(missing: readonly { name: string; why: string }[])}
  {#each missing as m (m.name)}<MessageCard message={messageOf({ kind: 'noBoard' }, words.boardUnread(m.name, m.why))} isAlert />{/each}
{/snippet}

<style>
  nav { display: flex; flex-wrap: wrap; gap: 0.5rem; margin: 0.75rem 0; }
  button { min-height: 44px; padding: 0.4rem 0.7rem; font: inherit; color: inherit; background: var(--panel); border: 1px solid var(--line); border-radius: 10px; cursor: pointer; }
  nav button { flex: 1 1 auto; }
  nav button[aria-pressed='true'] { background: var(--text); border-color: var(--text); color: var(--bg); }
  button:disabled { opacity: 0.5; }
  .stand { display: flex; align-items: center; justify-content: space-between; gap: 0.75rem; }
  .stand p { min-width: 0; }
  .stand button { flex: none; }
  h2 { margin: 1rem 0 0.5rem; }
  h3 { margin: 0.75rem 0 0.4rem; font-size: 1rem; color: var(--muted); }
  p { margin: 0.25rem 0; }
  article { margin-bottom: 0.6rem; padding: 0.6rem 0.75rem; background: var(--panel); border: 1px solid var(--line); border-radius: 12px; }
  .held { border-left: 5px solid var(--waiting); }
  .meta { display: flex; flex-wrap: wrap; align-items: baseline; gap: 0.1rem 0.75rem; color: var(--muted); font-size: 0.95rem; }
  .meta > * { min-width: 0; }
  .meta b { color: var(--text); font-family: ui-monospace, monospace; }
  .meta a { display: inline-flex; align-items: center; min-width: 44px; min-height: 44px; color: var(--accent); }
  .state { font-weight: 600; }
  .state.idle { color: var(--muted); font-weight: 400; }
  .state.blocked, .state.question { padding: 0.1rem 0.5rem; background: var(--waiting); color: var(--bg); border-radius: 6px; }
  .lines { white-space: pre-wrap; }
  .muted { color: var(--muted); }
  .warn { color: var(--waiting); }
  .empty { padding: 2rem 1rem; text-align: center; color: var(--muted); }
  .older { width: 100%; }
  button:focus-visible, a:focus-visible { outline: 3px solid var(--accent); outline-offset: 2px; }
</style>
