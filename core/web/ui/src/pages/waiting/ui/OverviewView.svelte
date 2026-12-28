<script lang="ts">
  import { untrack, type Snippet } from 'svelte';
  import { dateTime } from '@/shared/lib';
  import MessageCard from './MessageCard.svelte';
  import { askedMessage, type Asked } from '../model/ask';
  import { messageOf } from '../model/message';
  import { ageOf, clockOf, daysOf, heldFirst, HISTORY_DAYS, lastAt, PR_GROUPS, reportKey, TABS, theirsTitle, withBoard, words, type OverviewKind, type Row, type Stands, type Tab } from '../model/overview';

  // now is on the computer's clock. askOf: the last press for a view, or for
  // its reports older than that time; onread asks the cockpit
  // for it, onopen only where what stands here is not fresh. summaryTab is the first
  // tab, which no cockpit is asked for, as workersTab is not, which stands above what the
  // cockpit says of its workers; ontab says which tab is on screen.
  let { stands, now, askOf, onread, onopen, summaryTab, workersTab, ontab }: {
    stands: Stands; now: number; askOf: (kind: OverviewKind, before?: string) => Asked | undefined;
    onread: (kind: OverviewKind, before?: string) => void; onopen: (kind: OverviewKind) => void;
    summaryTab: Snippet; workersTab: Snippet; ontab: (tab: Tab) => void;
  } = $props();

  let tab = $state<Tab>('summary');
  const kind = $derived(TABS.find(([key]) => key === tab)![2]);
  const stand = $derived(kind && stands[kind]);
  const asked = $derived(kind && askOf(kind));
  const isReading = $derived(asked?.state === 'asking');
  const reports = $derived(stands['overview-reports']);
  const older = $derived(askOf('overview-reports', reports && lastAt(reports.data)));

  const isHeld = (state: string) => state === 'blocked' || state === 'question';

  // Once per opening: a view that failed is read again when the person says so.
  // By the tab: Queue and Log are one read, and each is opened.
  $effect(() => {
    const shown = tab;
    untrack(() => {
      ontab(shown);
      if (kind) onopen(kind);
    });
  });
</script>

{#snippet rows(title: string, list: readonly Row[])}
  <h2 class="group">{title} ({list.length})</h2>
  {#each list as r (r.id)}
    <article class="wait-card">
      <p class="meta muted"><b class="mono">{r.id}</b> <span>{withBoard(r.lane, r.board)}</span>{#if r.who} <span>{r.who}</span>{/if}</p>
      <p>{r.title}</p>
      {#if r.reason}<p class="muted">{r.reason}</p>{/if}
    </article>
  {:else}<p class="muted">{words.none}</p>{/each}
{/snippet}

<div class="tabs" role="group" aria-label="Overview">
  {#each TABS as [key, label] (key)}
    <button class="btn" aria-pressed={tab === key} onclick={() => (tab = key)}>{label}</button>
  {/each}
</div>

{#if tab === 'workers'}
  {@render workersTab()}
  <h2 class="group">This project, as its cockpit sees it</h2>
{/if}
{#if kind}
<div class="stand">
  <p class="muted" role="status">
    {#if stand}As of {dateTime(new Date(stand.at).toISOString())}, {ageOf(stand.at, now)}, read by session {stand.session}{:else if isReading}Asking the cockpit…{:else}Never read yet{/if}
  </p>
  <button class="btn" disabled={isReading} onclick={() => onread(kind)}>{isReading ? 'reading…' : 'Reload'}</button>
</div>
{/if}
{#if asked?.state === 'failed'}<MessageCard message={askedMessage(asked, undefined, stand ? 'This is the last state known.' : '')} isAlert />{/if}

{#if tab === 'summary'}{@render summaryTab()}
{:else if tab === 'workers' && stands['overview-workers']}
  {@const view = stands['overview-workers'].data}
  {@render unread(view.missing)}
  {#each heldFirst(view.workers) as w, i (i)}
    <article class={['wait-card', isHeld(w.state) && 'tone-look']}>
      <p class="meta muted"><b class="mono">{w.id}</b> <span>{withBoard(w.lane, w.board)}</span> <span>{w.role}</span></p>
      <p><span class={isHeld(w.state) ? 'held' : w.state === 'idle' ? 'muted' : 'strong'}>{words.states[w.state]}</span> <span class="muted">seen for {w.seen}</span></p>
      <p>{w.title}</p>
      {#if w.stands}<p class="muted">{w.stands}</p>{/if}
      {#if w.report}<p>Last report: {w.report}</p>{/if}
    </article>
  {:else}<p class="empty">{words.noWorkers}</p>{/each}
{:else if tab === 'queue' && stands['overview-board']}
  {@const view = stands['overview-board'].data}
  {@render unread(view.missing)}
  {#if view.theirs.length > 0}
    <h2 class="group">{theirsTitle(view.theirs.length, [...new Set(view.theirs.map((x) => x.assignee))])}</h2>
    {#each view.theirs as x (x.id)}
      <article class="wait-card">
        <p class="meta muted"><b class="mono">{x.id}</b> <span>{withBoard(x.lane, x.board)}</span> <span>{x.assignee}</span>{#if x.verdict} <span>{x.verdict}</span>{/if}</p>
        {#if x.question}<p class="pre">{x.question}</p>{/if}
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
  <h2 class="group">{words.history(HISTORY_DAYS)}</h2>
  {#each daysOf(view.history.flatMap((d) => d.events)) as d (d.day)}
    <h3 class="muted">{d.day}</h3>
    {#each d.events as e (e.kind + e.id)}
      <article class="wait-card">
        <p class="meta muted"><b class="mono">{e.id}</b> <span>{clockOf(e.at)}</span> <span>{withBoard(e.lane, e.board)}</span></p>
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
      <h2 class="group">{words.prGroups[group]} ({list.length})</h2>
      {#each list as p (p.number)}
        <article class="wait-card">
          <p class="meta muted">{#if p.url}<a class="pr" href={p.url} target="_blank" rel="noreferrer">#{p.number}</a>{:else}<b class="mono">#{p.number}</b>{/if} <span>{p.tickets.length > 0 ? p.tickets.join(', ') : words.prNoTicket}</span>{#if p.draft} <span>{words.prDraft}</span>{/if}</p>
          <p>{p.title}</p>
          {#if p.reason}<p class="muted">{p.reason}</p>{/if}
        </article>
      {/each}
    {/if}
  {/each}
  {#if all.length === 0}<p class="empty">No pull request is open.</p>{/if}
{:else if tab === 'reports' && reports}
  {#each reports.data.reports as r (reportKey(r))}
    <article class="wait-card">
      <p class="meta muted"><b class="mono">{r.ticket}</b> <span>{dateTime(r.at)}</span> <span>{r.origin}</span>{#if r.held} <span class="tone-look mark">{r.held}</span>{/if}{#if r.isNew} <span class="tone-look mark">new</span>{/if}</p>
      <p class="muted">{r.session ? `reached session ${r.session}${r.session === reports.session ? ', the cockpit that answered here' : ''}` : 'session not recorded'}</p>
      <p class="pre">{r.text}</p>
    </article>
  {:else}<p class="empty">No agent reports are kept for this project.</p>{/each}
  {#if reports.data.older > 0}
    <button class="btn wide" disabled={older?.state === 'asking'} onclick={() => onread('overview-reports', lastAt(reports.data))}>{older?.state === 'asking' ? 'reading…' : `${reports.data.older} older`}</button>
    {#if older?.state === 'failed'}<MessageCard message={askedMessage(older)} isAlert />{/if}
  {/if}
{/if}

{#snippet unread(missing: readonly { name: string; why: string }[])}
  {#each missing as m (m.name)}<MessageCard message={messageOf({ kind: 'noBoard' }, words.boardUnread(m.name, m.why))} isAlert />{/each}
{/snippet}

<style>
  .stand { display: flex; align-items: center; justify-content: space-between; gap: 0.75rem; margin-bottom: 0.75rem; }
  .meta { display: flex; flex-wrap: wrap; align-items: baseline; gap: 0.1rem 0.75rem; font-size: 0.9rem; }
  .meta .mono { color: var(--text); }
  .group { margin: 1rem 0 0.5rem; }
  .held { padding: 0 0.45rem; border-radius: var(--r-in); font-weight: 600; color: var(--surface); background: var(--t-orange); }
  .strong { font-weight: 600; }
  .mark { color: var(--tone); }
  .pre { white-space: pre-wrap; }
  .pr { display: inline-flex; align-items: center; min-width: 44px; min-height: 44px; color: var(--info-t); }
  .wide { width: 100%; }
</style>
