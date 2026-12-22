<script lang="ts">
  import { slots, type Band, type BoardTicket } from '@/entities/board';
  import { shortAssignee } from '../model/assignee';
  import { goalLine, type Flag } from '../model/card';
  import { wordsFor, type Mark } from '@/shared/lib/marks';
  import Marked from '@/shared/ui/Marked.svelte';

  // One card of the board: four rows (title, one-line goal, handle and
  // assignee, flags) between a bar of tag colours and a bar of milestone
  // colours. Everything of the ticket is drawn as text, never as markup.
  let { ticket, flags, tagColours, milestoneColours, band = '', selected = false, filed = false, marks = [], onopen }: {
    ticket: BoardTicket;
    flags: Flag[];
    tagColours: (number | undefined)[];
    milestoneColours: (number | undefined)[];
    band?: Band;
    selected?: boolean;
    filed?: boolean;
    marks?: Mark[];
    onopen: (id: string) => void;
  } = $props();

  const goal = $derived(goalLine(ticket.goal));
  const left = $derived(slots(tagColours));
  const right = $derived(slots(milestoneColours));
  const mine = $derived(ticket.card?.assignee_me ?? false);
</script>

{#snippet bar(side: string, parts: ReturnType<typeof slots>)}
  <span class="bar {side}" aria-hidden="true">
    {#each parts as p}
      <span class="seg" style:--d={p?.dark} style:--l={p?.light} class:empty={!p}></span>
    {/each}
  </span>
{/snippet}

<!-- The whole card opens on a click, and Enter on the title button bubbles here.
     The button is not stretched over the card: Firefox starts no drag from one. -->
<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
<div class="card" class:selected class:filed class:band={band !== ''} data-band={band || undefined} title={ticket.title} onclick={() => onopen(ticket.id)}>
  {@render bar('left', left)}
  <div class="rows">
    <button class="title"><Marked text={ticket.title} words={wordsFor(marks, 'title')} /></button>
    {#if goal}<p class="goal"><Marked text={goal} words={wordsFor(marks, 'goal')} /></p>{/if}
    <p class="meta">
      <span class="handle"><Marked text={ticket.handle} words={wordsFor(marks, 'id')} /></span>
      {#if ticket.assignee}
        <span class="who" class:other={!mine} title={ticket.assignee}>{mine ? '' : '@'}<Marked text={shortAssignee(ticket.assignee)} words={wordsFor(marks, 'assignee')} /></span>
      {/if}
    </p>
    {#if flags.length}
      <p class="flags">
        {#each flags as f (f.id)}<span class="flag {f.tone}" title={f.title}>{f.text}</span>{/each}
      </p>
    {/if}
  </div>
  {@render bar('right', right)}
</div>

<style>
  .card {
    --band-c: transparent;
    position: relative; cursor: pointer; display: flex; gap: 0.45rem; padding: 0.55rem 0.5rem;
    border: 1px solid var(--line); border-radius: 8px; background: var(--card);
    content-visibility: auto; contain-intrinsic-size: auto 5.5rem;
    transition: background var(--ease), border-color var(--ease);
  }
  .card:hover { border-color: var(--muted); }
  .card.selected { background: color-mix(in srgb, var(--accent) 14%, var(--card)); }
  .card.selected .title { font-weight: 700; }
  .card.filed { opacity: 0.8; }

  .rows { flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 0.15rem; }
  .title {
    all: unset; pointer-events: none; font-weight: 600; line-height: 1.3;
    overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
  }
  .title:focus-visible { outline: none; }
  .card:has(.title:focus-visible) { outline: 2px solid var(--accent); outline-offset: 1px; }
  .goal, .meta, .flags { margin: 0; font-size: 0.8rem; }
  .goal { color: var(--muted); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .meta { display: flex; gap: 0.5rem; min-width: 0; color: var(--muted); }
  .handle { font-family: var(--mono); font-size: 0.75rem; }
  .who { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .who.other { color: var(--waiting); }
  .flags { display: flex; flex-wrap: wrap; gap: 0.2rem 0.5rem; font-size: 0.75rem; }
  .flag { white-space: nowrap; color: var(--muted); }
  .flag.warn { color: var(--waiting); }
  .flag.err { color: var(--error); }
  .flag.asks { color: var(--waiting); }
  .flag.review { color: oklch(var(--lane-l) var(--lane-c) 290); }
  .flag.agentic { color: oklch(var(--lane-l) var(--lane-c) 200); }
  .flag.ok { color: oklch(var(--lane-l) var(--lane-c) 145); }

  .bar { flex: none; width: 4px; display: flex; flex-direction: column; border-radius: 2px; overflow: hidden; }
  .seg { flex: 1; background: var(--d); }
  .seg.empty { background: transparent; }
  :global([data-theme='light']) .seg { background: var(--l); }
  :global([data-theme='light']) .seg.empty { background: transparent; }

  /* The band: a ring that runs round a card an agent works, a fresh agent
     reviews, or a person must answer. */
  @property --a { syntax: '<angle>'; initial-value: 0deg; inherits: false; }
  .card[data-band='agent'] { --band-c: #1fa39a; }
  .card[data-band='review'] { --band-c: #8a6fe0; }
  .card[data-band='human'] { --band-c: #d98a1f; }
  .card.band::before {
    content: ''; position: absolute; inset: -1px; border-radius: inherit; padding: 2px; pointer-events: none;
    background: conic-gradient(from var(--a), transparent 0 55%, var(--band-c) 90%, transparent);
    -webkit-mask: linear-gradient(#000 0 0) content-box exclude, linear-gradient(#000 0 0);
    mask: linear-gradient(#000 0 0) content-box exclude, linear-gradient(#000 0 0);
    animation: run 3s linear infinite;
  }
  @keyframes run { to { --a: 360deg; } }
  /* No motion asked for: the ring stays, still, so the state is not lost. */
  @media (prefers-reduced-motion: reduce) {
    .card.band::before { animation: none; background: var(--band-c); }
  }
</style>
