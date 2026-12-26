<script lang="ts">
  import { dateTime } from '@/shared/lib';
  import { Badge } from '@/shared/ui/badge';
  import * as Card from '@/shared/ui/card';
  import MessageCard from './MessageCard.svelte';
  import { messageOf } from '../model/message';
  import { few, happened, isSince, nextOf, nowOf, type Said, type Summary } from '../model/summary';
  import type { Seen } from '../model/visit';
  import type { Card as Ticket } from '../model/waiting';

  // tickets wait for the person, the longest first; undefined until the list was
  // read. unread: what is missing from it. now is on the computer's
  // clock. before: how far the person had read when they last left. error: why
  // the summary could not be read; the last one stays.
  let { summary, tickets, unread, now, before, error }: { summary?: Summary; tickets?: readonly Ticket[]; unread: readonly string[]; now: number; before?: Seen; error: string } = $props();

  const NEW = 'border-l-good border-l-4';
  const META = 'text-muted-foreground flex flex-wrap items-baseline gap-x-3 text-sm';
  // Those that came since the last visit first: they are why one looks.
  const mine = $derived(few([...(tickets ?? [])].sort((a, b) => Number(isSince(b.since, before)) - Number(isSince(a.since, before)))));
</script>

{#snippet handle(id: string)}<b class="text-foreground font-mono">{id}</b>{/snippet}
{#snippet fresh()}<Badge variant="outline" class="border-good text-good">new</Badge>{/snippet}
{#snippet sentence(s: Said | undefined, none: string)}
  {#if s}
    <p>{s.text}</p>
    <p class={META}>{#if s.tickets}{@render handle(s.tickets)} {/if}<span>written {s.age}</span></p>
  {:else}<p class="text-muted-foreground">{none}</p>{/if}
{/snippet}

{#if error}<MessageCard message={messageOf({ kind: 'again' }, `The summary could not be read: ${error}${summary ? '\nThis is the last state known.' : ''}`)} isAlert />{/if}
{#if summary}
  {@const s = summary}
  {@const past = happened(s, before)}
  {@const asked = few(s.questions)}
  {@const needed = s.written?.needed ?? []}
  {@const waiting = tickets?.length ?? 0}
  {@const problems = [...new Set([...s.problems, ...unread])]}
  <p class="text-muted-foreground" role="status">As of {dateTime(s.at)}</p>

  <section aria-labelledby="summary-now">
    <h2 id="summary-now" class="mt-4 mb-2">Now</h2>
    <Card.Root size="sm" class="gap-1 px-(--card-spacing)">
      {@render sentence(nowOf(s, now), 'No session has written what it works on.')}
      {#if s.working.length > 0}
        <p class="mt-1">{s.working.length === 1 ? 'One ticket is being worked on:' : `${s.working.length} tickets are being worked on:`}</p>
        <ul class="grid gap-1">
          {#each s.working as t (t.handle)}<li>{@render handle(t.handle)} {t.title} <span class="text-muted-foreground">({t.lane})</span></li>{/each}
        </ul>
      {:else}<p class="text-muted-foreground">No ticket is being worked on.</p>{/if}
    </Card.Root>
  </section>

  <section aria-labelledby="summary-past">
    <h2 id="summary-past" class="mt-4 mb-2">{before ? `Since you were away (${dateTime(new Date(before.at).toISOString())})` : 'Lately'}</h2>
    {#if before && past.lines.length > 0 && !past.lines.some((l) => l.isNew)}<p class="text-muted-foreground mb-2">Nothing new. This was before:</p>{/if}
    <ul class="grid gap-2">
      {#each past.lines as l (l.key)}
        <li><Card.Root size="sm" class={['gap-1 px-(--card-spacing)', l.isNew && NEW]}>
          <p class={META}><time datetime={l.at}>{dateTime(l.at)}</time>{#if l.tickets} {@render handle(l.tickets)}{/if}{#if l.isNew} {@render fresh()}{/if}</p>
          <p>{l.text}</p>
        </Card.Root></li>
      {:else}<li class="text-muted-foreground">Nothing is written down yet.</li>{/each}
    </ul>
    {#if past.more}<p class="text-muted-foreground mt-2">{past.more}</p>{/if}
  </section>

  <section aria-labelledby="summary-mine">
    <h2 id="summary-mine" class="mt-4 mb-2">Waiting for you</h2>
    {#if needed.length > 0}
      <Card.Root size="sm" class="mb-2 gap-1 px-(--card-spacing)">
        <ul class="grid gap-1">{#each needed as n, i (i)}<li>{n}</li>{/each}</ul>
        {#if s.written?.if_yes}<p>If yes: {s.written.if_yes}</p><p>If no: {s.written.if_no}</p>{/if}
      </Card.Root>
    {/if}
    {#if waiting > 0}
      <h3 class="mb-1.5">{waiting === 1 ? 'One ticket' : `${waiting} tickets`}</h3>
      <ul class="mb-3 grid gap-2">
        {#each mine.first as t (t.key)}
          {@const isNew = isSince(t.since, before)}
          <li><Card.Root size="sm" class={['gap-1 px-(--card-spacing)', isNew && NEW]}><p class={META}>{@render handle(t.id)} <span>{t.lane}</span>{#if isNew} {@render fresh()}{/if}</p><p>{t.title}</p></Card.Root></li>
        {/each}
      </ul>
      {#if mine.more > 0}<p class="text-muted-foreground mb-3">and {mine.more} more</p>{/if}
    {/if}
    {#if s.questions.length > 0}
      <h3 class="mb-1.5">{s.questions.length === 1 ? 'One question' : `${s.questions.length} questions`}</h3>
      <ul class="grid gap-2">
        {#each asked.first as q, i (i)}
          {@const isNew = isSince(q.asked, before)}
          <li><Card.Root size="sm" class={['gap-1 px-(--card-spacing)', isNew && NEW]}><p class={META}>{#if q.asked}<time datetime={q.asked}>{dateTime(q.asked)}</time>{/if}{#if q.ticket} {@render handle(q.ticket)}{/if}{#if isNew} {@render fresh()}{/if}</p><p>{q.question}</p></Card.Root></li>
        {/each}
      </ul>
      {#if asked.more > 0}<p class="text-muted-foreground mt-2">and {asked.more} more</p>{/if}
    {/if}
    {#if !tickets}<p class="text-muted-foreground">The tickets that wait for you are not read yet.</p>{/if}
    {#if needed.length + waiting + s.questions.length === 0}{#if tickets}<p class="text-muted-foreground">Nothing waits for you.</p>{/if}
    {:else}<p class="mt-2"><a class="text-back touch:min-h-11 inline-flex items-center underline" href="#waiting">Answer under Waiting</a></p>{/if}
  </section>

  <section aria-labelledby="summary-next">
    <h2 id="summary-next" class="mt-4 mb-2">Next</h2>
    <Card.Root size="sm" class="gap-1 px-(--card-spacing)">{@render sentence(nextOf(s, now), 'No session has written what comes next.')}</Card.Root>
  </section>
  {#if problems.length > 0}<MessageCard message={messageOf({ kind: 'incomplete' }, ['This summary may be incomplete:', ...problems].join('\n'))} />{/if}
{:else if !error}<p class="text-muted-foreground px-4 py-8 text-center">Loading…</p>{/if}
