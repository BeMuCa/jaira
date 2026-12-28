<script lang="ts">
  import { dateTime } from '@/shared/lib';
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

  // Those that came since the last visit first: they are why one looks.
  const mine = $derived(few([...(tickets ?? [])].sort((a, b) => Number(isSince(b.since, before)) - Number(isSince(a.since, before)))));
</script>

{#snippet handle(id: string)}<b class="mono">{id}</b>{/snippet}
{#snippet fresh()}<span class="tone-look mark">new</span>{/snippet}
{#snippet sentence(s: Said | undefined, none: string)}
  {#if s}
    <p>{s.text}</p>
    <p class="meta muted">{#if s.tickets}{@render handle(s.tickets)} {/if}<span>written {s.age}</span></p>
  {:else}<p class="muted">{none}</p>{/if}
{/snippet}

{#if error}<MessageCard message={messageOf({ kind: 'again' }, `The summary could not be read: ${error}${summary ? '\nThis is the last state known.' : ''}`)} isAlert />{/if}
{#if summary}
  {@const s = summary}
  {@const past = happened(s, before)}
  {@const asked = few(s.questions)}
  {@const needed = s.written?.needed ?? []}
  {@const waiting = tickets?.length ?? 0}
  {@const problems = [...new Set([...s.problems, ...unread])]}
  <p class="muted" role="status">As of {dateTime(s.at)}</p>

  <section aria-labelledby="summary-now">
    <h2 id="summary-now">Now</h2>
    <article class="wait-card">
      {@render sentence(nowOf(s, now), 'No session has written what it works on.')}
      {#if s.working.length > 0}
        <p>{s.working.length === 1 ? 'One ticket is being worked on:' : `${s.working.length} tickets are being worked on:`}</p>
        <ul>
          {#each s.working as t (t.handle)}<li>{@render handle(t.handle)} {t.title} <span class="muted">({t.lane})</span></li>{/each}
        </ul>
      {:else}<p class="muted">No ticket is being worked on.</p>{/if}
    </article>
  </section>

  <section aria-labelledby="summary-past">
    <h2 id="summary-past">{before ? `Since you were away (${dateTime(new Date(before.at).toISOString())})` : 'Lately'}</h2>
    {#if before && past.lines.length > 0 && !past.lines.some((l) => l.isNew)}<p class="muted">Nothing new. This was before:</p>{/if}
    <ul>
      {#each past.lines as l (l.key)}
        <li><article class={['wait-card', l.isNew && 'tone-look']}>
          <p class="meta muted"><time datetime={l.at}>{dateTime(l.at)}</time>{#if l.tickets} {@render handle(l.tickets)}{/if}{#if l.isNew} {@render fresh()}{/if}</p>
          <p>{l.text}</p>
        </article></li>
      {:else}<li class="muted">Nothing is written down yet.</li>{/each}
    </ul>
    {#if past.more}<p class="muted">{past.more}</p>{/if}
  </section>

  <section aria-labelledby="summary-mine">
    <h2 id="summary-mine">Waiting for you</h2>
    {#if needed.length > 0}
      <article class="wait-card">
        <ul>{#each needed as n, i (i)}<li>{n}</li>{/each}</ul>
        {#if s.written?.if_yes}<p>If yes: {s.written.if_yes}</p><p>If no: {s.written.if_no}</p>{/if}
      </article>
    {/if}
    {#if waiting > 0}
      <h3>{waiting === 1 ? 'One ticket' : `${waiting} tickets`}</h3>
      <ul>
        {#each mine.first as t (t.key)}
          {@const isNew = isSince(t.since, before)}
          <li><article class={['wait-card', isNew && 'tone-look']}><p class="meta muted">{@render handle(t.id)} <span>{t.lane}</span>{#if isNew} {@render fresh()}{/if}</p><p>{t.title}</p></article></li>
        {/each}
      </ul>
      {#if mine.more > 0}<p class="muted">and {mine.more} more</p>{/if}
    {/if}
    {#if s.questions.length > 0}
      <h3>{s.questions.length === 1 ? 'One question' : `${s.questions.length} questions`}</h3>
      <ul>
        {#each asked.first as q, i (i)}
          {@const isNew = isSince(q.asked, before)}
          <li><article class={['wait-card', isNew && 'tone-look']}><p class="meta muted">{#if q.asked}<time datetime={q.asked}>{dateTime(q.asked)}</time>{/if}{#if q.ticket} {@render handle(q.ticket)}{/if}{#if isNew} {@render fresh()}{/if}</p><p>{q.question}</p></article></li>
        {/each}
      </ul>
      {#if asked.more > 0}<p class="muted">and {asked.more} more</p>{/if}
    {/if}
    {#if !tickets}<p class="muted">The tickets that wait for you are not read yet.</p>{/if}
    {#if needed.length + waiting + s.questions.length === 0}{#if tickets}<p class="muted">Nothing waits for you.</p>{/if}
    {:else}<p><a class="pr" href="#waiting">Answer under Waiting</a></p>{/if}
  </section>

  <section aria-labelledby="summary-next">
    <h2 id="summary-next">Next</h2>
    <article class="wait-card">{@render sentence(nextOf(s, now), 'No session has written what comes next.')}</article>
  </section>
  {#if problems.length > 0}<MessageCard message={messageOf({ kind: 'incomplete' }, ['This summary may be incomplete:', ...problems].join('\n'))} />{/if}
{:else if !error}<p class="empty">Loading…</p>{/if}

<style>
  .meta { display: flex; flex-wrap: wrap; align-items: baseline; gap: 0.1rem 0.75rem; font-size: 0.9rem; }
  .meta .mono { color: var(--text); }
  h2 { margin: 1rem 0 0.5rem; }
  h3 { margin: 0 0 0.4rem; }
  ul { display: grid; gap: 0.5rem; margin: 0 0 0.75rem; padding: 0; list-style: none; }
  .mark { color: var(--tone); }
  .pr { display: inline-flex; align-items: center; min-height: 44px; color: var(--info-t); }
</style>
