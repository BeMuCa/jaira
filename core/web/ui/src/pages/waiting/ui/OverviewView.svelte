<script lang="ts">
  import { untrack, type Snippet } from 'svelte';
  import { dateTime } from '@/shared/lib';
  import { Button } from '@/shared/ui/button';
  import * as Card from '@/shared/ui/card';
  import * as Tabs from '@/shared/ui/tabs';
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

  const ITEM = 'mb-2.5 gap-1 px-(--card-spacing)';
  const META = 'text-muted-foreground flex flex-wrap items-baseline gap-x-3 text-sm';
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
  <h2 class="mt-4 mb-2">{title} ({list.length})</h2>
  {#each list as r (r.id)}
    <Card.Root size="sm" class={ITEM}>
      <p class={META}><b class="text-foreground font-mono">{r.id}</b> <span>{withBoard(r.lane, r.board)}</span>{#if r.who} <span>{r.who}</span>{/if}</p>
      <p>{r.title}</p>
      {#if r.reason}<p class="text-muted-foreground">{r.reason}</p>{/if}
    </Card.Root>
  {:else}<p class="text-muted-foreground">{words.none}</p>{/each}
{/snippet}

<Tabs.Root bind:value={tab}>
<Tabs.List aria-label="Overview" class="mt-3 w-full">
  {#each TABS as [key, label] (key)}
    <Tabs.Trigger value={key} class="px-1">{label}</Tabs.Trigger>
  {/each}
</Tabs.List>
<Tabs.Content tabindex={-1} value={tab} class="text-[length:inherit]">

{#if tab === 'workers'}
  {@render workersTab()}
  <h2 class="mt-6 mb-2">This project, as its cockpit sees it</h2>
{/if}
{#if kind}
<div class="mb-3 flex items-center justify-between gap-3">
  <p class="text-muted-foreground" role="status">
    {#if stand}As of {dateTime(new Date(stand.at).toISOString())}, {ageOf(stand.at, now)}, read by session {stand.session}{:else if isReading}Asking the cockpit…{:else}Never read yet{/if}
  </p>
  <Button variant="outline" disabled={isReading} onclick={() => onread(kind)}>{isReading ? 'reading…' : 'Reload'}</Button>
</div>
{/if}
{#if asked?.state === 'failed'}<MessageCard message={askedMessage(asked, undefined, stand ? 'This is the last state known.' : '')} isAlert />{/if}

{#if tab === 'summary'}{@render summaryTab()}
{:else if tab === 'workers' && stands['overview-workers']}
  {@const view = stands['overview-workers'].data}
  {@render unread(view.missing)}
  {#each heldFirst(view.workers) as w, i (i)}
    <Card.Root size="sm" class={[ITEM, isHeld(w.state) && 'border-l-look border-l-4']}>
      <p class={META}><b class="text-foreground font-mono">{w.id}</b> <span>{withBoard(w.lane, w.board)}</span> <span>{w.role}</span></p>
      <p><span class={isHeld(w.state) ? 'bg-look text-background rounded-md px-2 py-0.5 font-semibold' : w.state === 'idle' ? 'text-muted-foreground' : 'font-semibold'}>{words.states[w.state]}</span> <span class="text-muted-foreground">seen for {w.seen}</span></p>
      <p>{w.title}</p>
      {#if w.stands}<p class="text-muted-foreground">{w.stands}</p>{/if}
      {#if w.report}<p>Last report: {w.report}</p>{/if}
    </Card.Root>
  {:else}<p class="text-muted-foreground px-4 py-8 text-center">{words.noWorkers}</p>{/each}
{:else if tab === 'queue' && stands['overview-board']}
  {@const view = stands['overview-board'].data}
  {@render unread(view.missing)}
  {#if view.theirs.length > 0}
    <h2 class="mt-4 mb-2">{theirsTitle(view.theirs.length, [...new Set(view.theirs.map((x) => x.assignee))])}</h2>
    {#each view.theirs as x (x.id)}
      <Card.Root size="sm" class={ITEM}>
        <p class={META}><b class="text-foreground font-mono">{x.id}</b> <span>{withBoard(x.lane, x.board)}</span> <span>{x.assignee}</span>{#if x.verdict} <span>{x.verdict}</span>{/if}</p>
        {#if x.question}<p class="whitespace-pre-wrap">{x.question}</p>{/if}
      </Card.Root>
    {/each}
  {/if}
  {#if view.owed.length > 0}{@render rows(words.owed, view.owed)}{/if}
  {@render rows(words.working, view.working)}
  {@render rows(words.queue, view.queue)}
  {@render rows(words.parked, view.parked)}
{:else if tab === 'log' && stands['overview-board']}
  {@const view = stands['overview-board'].data}
  {@render unread(view.missing)}
  <h2 class="mt-4 mb-2">{words.history(HISTORY_DAYS)}</h2>
  {#each daysOf(view.history.flatMap((d) => d.events)) as d (d.day)}
    <h3 class="text-muted-foreground mt-3 mb-1.5">{d.day}</h3>
    {#each d.events as e (e.kind + e.id)}
      <Card.Root size="sm" class={ITEM}>
        <p class={META}><b class="text-foreground font-mono">{e.id}</b> <span>{clockOf(e.at)}</span> <span>{withBoard(e.lane, e.board)}</span></p>
        <p>{e.title}</p>
        <p class="text-muted-foreground">{e.kind === 'created' ? words.created : words.putBack}{e.who ? words.by + e.who : ''}</p>
      </Card.Root>
    {/each}
  {:else}<p class="text-muted-foreground">{words.none}</p>{/each}
{:else if tab === 'prs' && stands['overview-prs']}
  {@const all = stands['overview-prs'].data.rows}
  {#each PR_GROUPS as group (group)}
    {@const list = all.filter((p) => p.group === group)}
    {#if list.length > 0}
      <h2 class="mt-4 mb-2">{words.prGroups[group]} ({list.length})</h2>
      {#each list as p (p.number)}
        <Card.Root size="sm" class={ITEM}>
          <p class={META}>{#if p.url}<a class="text-back touch:min-h-11 inline-flex min-w-11 items-center underline" href={p.url} target="_blank" rel="noreferrer">#{p.number}</a>{:else}<b class="text-foreground font-mono">#{p.number}</b>{/if} <span>{p.tickets.length > 0 ? p.tickets.join(', ') : words.prNoTicket}</span>{#if p.draft} <span>{words.prDraft}</span>{/if}</p>
          <p>{p.title}</p>
          {#if p.reason}<p class="text-muted-foreground">{p.reason}</p>{/if}
        </Card.Root>
      {/each}
    {/if}
  {/each}
  {#if all.length === 0}<p class="text-muted-foreground px-4 py-8 text-center">No pull request is open.</p>{/if}
{:else if tab === 'reports' && reports}
  {#each reports.data.reports as r (reportKey(r))}
    <Card.Root size="sm" class={ITEM}>
      <p class={META}><b class="text-foreground font-mono">{r.ticket}</b> <span>{dateTime(r.at)}</span> <span>{r.origin}</span>{#if r.held} <span class="text-look">{r.held}</span>{/if}{#if r.isNew} <span class="text-look">new</span>{/if}</p>
      <p class="text-muted-foreground">{r.session ? `reached session ${r.session}${r.session === reports.session ? ', the cockpit that answered here' : ''}` : 'session not recorded'}</p>
      <p class="whitespace-pre-wrap">{r.text}</p>
    </Card.Root>
  {:else}<p class="text-muted-foreground px-4 py-8 text-center">No agent reports are kept for this project.</p>{/each}
  {#if reports.data.older > 0}
    <Button variant="outline" class="w-full" disabled={older?.state === 'asking'} onclick={() => onread('overview-reports', lastAt(reports.data))}>{older?.state === 'asking' ? 'reading…' : `${reports.data.older} older`}</Button>
    {#if older?.state === 'failed'}<MessageCard message={askedMessage(older)} isAlert />{/if}
  {/if}
{/if}
</Tabs.Content>
</Tabs.Root>

{#snippet unread(missing: readonly { name: string; why: string }[])}
  {#each missing as m (m.name)}<MessageCard message={messageOf({ kind: 'noBoard' }, words.boardUnread(m.name, m.why))} isAlert />{/each}
{/snippet}
