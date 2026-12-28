<script lang="ts">
  import { dateTime } from '@/shared/lib';
  import MessageCard from './MessageCard.svelte';
  import { messageOf } from '../model/message';
  import { ageOf } from '../model/overview';
  import { groupsOf, silent, stateOf, type Workers } from '../model/workers';

  // now is on the computer's clock. error: why the workers could not be read; the
  // last ones stay.
  let { all, now, error }: { all?: Workers; now: number; error: string } = $props();

  const ago = (iso: string) => ageOf(Date.parse(iso), now);
</script>

{#if error}<MessageCard message={messageOf({ kind: 'again' }, `The workers could not be read: ${error}${all ? '\nThis is the last state known.' : ''}`)} isAlert />{/if}
{#if all}
  <p class="muted" role="status">All projects and computers, as of {dateTime(all.at)}</p>
  {#each groupsOf(all.workers) as g (g.title)}
    <h2>{g.title} ({g.rows.length})</h2>
    <ul>
      {#each g.rows as w, i (i)}
        <li class={['wait-card', w.waits_for_person && 'tone-look']}>
          <p class="meta muted"><b class="mono">{w.ticket}</b> <span>{w.lane || 'off the board'}</span>{#if w.role !== 'worker'} <span>started for {w.role}</span>{/if}</p>
          {#if w.title}<p>{w.title}</p>{/if}
          <p><b>{w.project}</b> on <b>{w.computer}</b>{w.this_computer ? ' (this computer)' : ''}</p>
          <p class="meta muted"><span class={w.waits_for_person ? 'held' : w.quiet ? '' : 'strong'}>{stateOf(w)}</span> <span>started <time datetime={w.since}>{ago(w.since)}</time></span>{#if w.quiet} <span class="late">last heard <time datetime={w.heard}>{dateTime(w.heard)}</time></span>{/if}</p>
          {#if w.question}<p>{w.question}</p>{/if}
        </li>
      {/each}
    </ul>
  {:else}<p class="empty">No worker runs, on any computer known here.</p>{/each}
  {#if silent(all.computers).length > 0}
    <h2>Quiet computers</h2>
    <ul class="muted">
      {#each silent(all.computers) as c (c.fingerprint + c.project)}
        <li>{c.computer}, {c.project}: {#if c.heard}last heard <time datetime={c.heard}>{dateTime(c.heard)}</time>{:else}nothing heard. Does <code>jaira worker listen</code> run there?{/if}</li>
      {/each}
    </ul>
  {/if}
  {#if all.problems.length > 0}<MessageCard message={messageOf({ kind: 'incomplete' }, ['This list may be incomplete:', ...all.problems].join('\n'))} isAlert />{/if}
{:else if !error}<p class="empty">Loading…</p>{/if}

<style>
  h2 { margin: 1rem 0 0.5rem; }
  ul { margin: 0; padding: 0; list-style: none; }
  .meta { display: flex; flex-wrap: wrap; align-items: baseline; gap: 0.1rem 0.75rem; font-size: 0.9rem; }
  .meta .mono { color: var(--text); }
  .held { padding: 0 0.45rem; border-radius: var(--r-in); font-weight: 600; color: var(--surface); background: var(--t-orange); }
  .strong { font-weight: 600; color: var(--text); }
  .late { color: var(--t-orange); }
</style>
