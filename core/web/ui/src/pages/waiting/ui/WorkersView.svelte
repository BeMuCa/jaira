<script lang="ts">
  import { dateTime } from '@/shared/lib';
  import * as Card from '@/shared/ui/card';
  import MessageCard from './MessageCard.svelte';
  import { messageOf } from '../model/message';
  import { ageOf } from '../model/overview';
  import { groupsOf, silent, stateOf, type Workers } from '../model/workers';

  // now is on the computer's clock. error: why the workers could not be read; the
  // last ones stay.
  let { all, now, error }: { all?: Workers; now: number; error: string } = $props();

  const META = 'text-muted-foreground flex flex-wrap items-baseline gap-x-3 text-sm';
  const ago = (iso: string) => ageOf(Date.parse(iso), now);
</script>

{#if error}<MessageCard message={messageOf({ kind: 'again' }, `The workers could not be read: ${error}${all ? '\nThis is the last state known.' : ''}`)} isAlert />{/if}
{#if all}
  <p class="text-muted-foreground" role="status">All projects and computers, as of {dateTime(all.at)}</p>
  {#each groupsOf(all.workers) as g (g.title)}
    <h2 class="mt-4 mb-2">{g.title} ({g.rows.length})</h2>
    <ul class="grid gap-2.5">
      {#each g.rows as w, i (i)}
        <li><Card.Root size="sm" class={['gap-1 px-(--card-spacing)', w.waits_for_person && 'border-l-look border-l-4']}>
          <p class={META}><b class="text-foreground font-mono">{w.ticket}</b> <span>{w.lane || 'off the board'}</span>{#if w.role !== 'worker'} <span>started for {w.role}</span>{/if}</p>
          {#if w.title}<p>{w.title}</p>{/if}
          <p><b>{w.project}</b> on <b>{w.computer}</b>{w.this_computer ? ' (this computer)' : ''}</p>
          <p class={META}><span class={w.waits_for_person ? 'bg-look text-background rounded-md px-2 py-0.5 font-semibold' : w.quiet ? '' : 'text-foreground font-semibold'}>{stateOf(w)}</span> <span>started <time datetime={w.since}>{ago(w.since)}</time></span>{#if w.quiet} <span class="text-look">last heard <time datetime={w.heard}>{dateTime(w.heard)}</time></span>{/if}</p>
          {#if w.question}<p>{w.question}</p>{/if}
        </Card.Root></li>
      {/each}
    </ul>
  {:else}<p class="text-muted-foreground px-4 py-8 text-center">No worker runs, on any computer known here.</p>{/each}
  {#if silent(all.computers).length > 0}
    <h2 class="mt-4 mb-2">Quiet computers</h2>
    <ul class="text-muted-foreground grid gap-1">
      {#each silent(all.computers) as c (c.fingerprint + c.project)}
        <li>{c.computer}, {c.project}: {#if c.heard}last heard <time datetime={c.heard}>{dateTime(c.heard)}</time>{:else}nothing heard. Does <code>jaira worker listen</code> run there?{/if}</li>
      {/each}
    </ul>
  {/if}
  {#if all.problems.length > 0}<MessageCard message={messageOf({ kind: 'incomplete' }, ['This list may be incomplete:', ...all.problems].join('\n'))} isAlert />{/if}
{:else if !error}<p class="text-muted-foreground px-4 py-8 text-center">Loading…</p>{/if}
