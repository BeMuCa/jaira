<script lang="ts">
  import type { BoardSession } from '@/entities/board';
  import { sessionLines } from '@/entities/ticket';

  // The agents working in this repository, one line each, between the header
  // and the lanes. Hidden when there are none; collapsible when there are.
  let { sessions, staleAfterMs }: { sessions: BoardSession[]; staleAfterMs: number } = $props();

  // Re-read now and then so a session that goes quiet is dimmed without a
  // change event: nothing on disk changes when an agent merely stops.
  let now = $state(Date.now());
  $effect(() => {
    const t = setInterval(() => (now = Date.now()), 30_000);
    return () => clearInterval(t);
  });
  const lines = $derived(sessionLines(sessions, staleAfterMs, now));
</script>

{#if lines.length > 0}
  <details class="strip" open>
    <summary>Agents <span class="n">{lines.length}</span></summary>
    <ul>
      {#each lines as s (s.id)}
        <li class:quiet={s.quiet}>
          <span class="dot" aria-hidden="true">{s.quiet ? '○' : '●'}</span>
          <span class="focus">{s.focus}</span>
          {#if s.handle}<span class="handle">{s.handle}</span>{/if}
          {#if s.model}<span class="model">{s.model}</span>{/if}
          {#if s.reasoning}<span class="why">— {s.reasoning}</span>{/if}
          {#if s.note}<span class="why">({s.note})</span>{/if}
        </li>
      {/each}
    </ul>
  </details>
{/if}

<style>
  .strip { margin: 0 1.25rem 0.6rem; padding: 0.35rem 0.75rem; border: 1px solid var(--line); border-radius: var(--radius-sm); background: var(--panel); font-size: 0.85rem; }
  summary { cursor: pointer; color: var(--muted); font-weight: 600; }
  .n { font-variant-numeric: tabular-nums; font-weight: 400; }
  ul { list-style: none; margin: 0.3rem 0 0.1rem; padding: 0; display: grid; gap: 0.15rem; }
  li { display: flex; gap: 0.5rem; min-width: 0; white-space: nowrap; }
  .dot { color: oklch(var(--lane-l) var(--lane-c) 145); }
  .focus { overflow: hidden; text-overflow: ellipsis; min-width: 0; }
  .handle { font-family: var(--mono); color: var(--muted); }
  .model { color: oklch(var(--lane-l) var(--lane-c) 200); }
  .why { color: var(--muted); overflow: hidden; text-overflow: ellipsis; }
  li.quiet { opacity: 0.55; }
  li.quiet .dot { color: var(--muted); }

  @media (max-width: 699px) { .strip { margin: 0 0.75rem 0.5rem; } }
</style>
