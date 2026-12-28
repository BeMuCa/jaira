<script lang="ts">
  import type { BoardLane, BoardSession, BoardTicket } from '@/entities/board';
  import { liveSessions, sessionLines } from '@/entities/ticket';
  import Popover from '@/shared/ui/Popover.svelte';

  // The agents working in this repository, behind one header button.
  let { sessions, staleAfterMs, lanes, tickets, onopen }: {
    sessions: BoardSession[];
    staleAfterMs: number;
    lanes: BoardLane[];
    tickets: Record<string, BoardTicket[]>;
    onopen: (id: string) => void;
  } = $props();

  // Re-read now and then so a session that goes quiet is dimmed without a
  // change event: nothing on disk changes when an agent merely stops.
  let now = $state(Date.now());
  $effect(() => {
    const t = setInterval(() => (now = Date.now()), 30_000);
    return () => clearInterval(t);
  });
  const lines = $derived(sessionLines(sessions, staleAfterMs, now));
  const count = $derived(liveSessions(lines));
  const noun = $derived(count === 1 ? 'agent' : 'agents');

  // Live first; each with its ticket's title and lane when this board has it.
  const list = $derived(
    [...lines]
      .sort((a, b) => Number(a.quiet) - Number(b.quiet))
      .map((s) => {
        const lane = lanes.find((l) => tickets[l.id]?.some((t) => t.id === s.ticket));
        const title = lane && tickets[lane.id].find((t) => t.id === s.ticket)?.title;
        return { ...s, doing: s.focus || title || s.handle, lane: lane?.name };
      }),
  );

  let button = $state() as HTMLButtonElement;
  let open = $state(false);
</script>

<button bind:this={button} class="btn ghost agents" aria-expanded={open} aria-label="{count} {noun}" title="Agents working in this repository" onclick={() => (open = true)}>
  {#if count > 0}<span class="live" aria-hidden="true"></span>{/if}<span class="n">{count}<span class="txt">&nbsp;{noun}</span></span>
</button>

{#if open}
  <Popover label="Agents" anchor={button} width={380} onclose={() => (open = false)}>
    <h3>Working in this repository</h3>
    {#each list as s (s.id)}
      <svelte:element
        this={s.ticket ? 'button' : 'div'}
        class="item row"
        class:quiet={s.quiet}
        role={s.ticket ? 'button' : undefined}
        onclick={s.ticket ? (e: MouseEvent) => { (e.currentTarget as Element).closest('dialog')!.close(); onopen(s.ticket); } : undefined}
      >
        <span class="live" class:hollow={s.quiet} aria-hidden="true"></span>
        <span class="what">
          <span class="doing">{s.doing}</span>
          <span class="sub">{[s.handle, s.model, s.lane, s.reasoning, s.note].filter(Boolean).join(' · ')}</span>
        </span>
      </svelte:element>
    {:else}
      <p class="none">No agent is working right now.</p>
    {/each}
  </Popover>
{/if}

<style>
  .n { font-variant-numeric: tabular-nums; }
  .live { position: relative; width: 8px; height: 8px; border-radius: 99px; background: var(--info); flex: none; }
  .live::after { content: ''; position: absolute; inset: 0; border-radius: inherit; background: inherit; animation: ping 2s var(--curve) infinite; }
  .live.hollow { background: none; box-shadow: inset 0 0 0 1.5px var(--icon2); }
  .live.hollow::after { content: none; }
  @keyframes ping { 0% { opacity: 0.55; transform: none; } 70%, 100% { opacity: 0; transform: scale(2.6); } }
  .row { align-items: flex-start !important; }
  .row .live { margin-top: 6px; }
  .what { flex: 1; min-width: 0; }
  .doing { display: block; font-weight: 500; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .sub { display: block; color: var(--text2); font-size: 12px; overflow-wrap: anywhere; }
  .quiet { opacity: 0.55; }
  .none { margin: 0; padding: 8px; color: var(--text2); font-size: 12px; }
  @media (forced-colors: active) { .live { forced-color-adjust: none; } }
</style>
