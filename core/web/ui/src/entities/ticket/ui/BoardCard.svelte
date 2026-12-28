<script lang="ts">
  import { boardView, slots, type BoardData, type BoardLane, type BoardTicket, type TicketState } from '@/entities/board';
  import { goalLine, milestoneChips, placeBadges, roundOf, stateBadge, tagChips, ticks } from '../model/card';
  import { wordsFor, type Mark } from '@/shared/lib/marks';
  import Marked from '@/shared/ui/Marked.svelte';
  import { initial } from '@/shared/lib/initial';

  // One card of the board: handle, milestone and assignee; the title; the goal
  // (not on compact cards); why it does not move, how far it is and its tags;
  // what an agent is doing.
  // Everything of the ticket is drawn as text, never as markup.
  let { ticket, lane, state, agent, unsent, tags, milestones, band = false, selected = false, filed = false, marks = [], onopen }: {
    ticket: BoardTicket;
    lane: BoardLane;
    state: TicketState;
    // What the session that names the ticket says; absent for a claim alone.
    agent?: { doing: string; model: string };
    unsent: ReadonlySet<string>;
    tags: BoardData['tags'];
    milestones: BoardData['milestones'];
    // The reader wants the ring.
    band?: boolean;
    selected?: boolean;
    filed?: boolean;
    marks?: Mark[];
    onopen: (id: string) => void;
  } = $props();

  const goal = $derived(goalLine(ticket.goal));
  const badge = $derived(stateBadge(ticket, lane, state));
  const beside = $derived(placeBadges(ticket, unsent));
  const steps = $derived(ticks(ticket));
  const settled = $derived(steps.filter((s) => s === 'done').length);
  const round = $derived(roundOf(ticket, lane));
  const tagged = $derived(tagChips(ticket, tags));
  const held = $derived(milestoneChips(ticket, milestones));
  const mine = $derived(ticket.card?.assignee_me ?? false);
  const hit = $derived(wordsFor(marks, 'assignee').some((w) => w && ticket.assignee?.toLowerCase().includes(w.toLowerCase())));
  // Round a card an agent works, or one that waits for a person.
  const ring = $derived(band && (state === 'work' || state === 'wait'));
</script>

{#snippet dot(colour: number | undefined, square = false)}
  {@const c = slots([colour])[0]}
  <span class="dot" class:square aria-hidden="true" style:background={c ? `light-dark(${c.light}, ${c.dark})` : undefined}></span>
{/snippet}

<!-- The whole card opens on a click, and Enter on the title button bubbles here.
     The button is not stretched over the card: Firefox starts no drag from one. -->
<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
<div class="card" class:selected class:filed class:ring title={ticket.title} onclick={() => onopen(ticket.id)}>
  <div class="row">
    <span class="handle"><Marked text={ticket.handle} words={wordsFor(marks, 'id')} /></span>
    <span class="ms">
      {#each held.shown as m}{@render dot(m.colour)}<span class="cut">{m.name}</span>{/each}
      {#if held.rest.length}<span class="more" title={[...held.shown.map((m) => m.name), ...held.rest].join(', ')}>+{held.rest.length}</span>{/if}
    </span>
    {#if ticket.assignee}
      <span class="av" class:other={!mine} class:hit role="img" aria-label={ticket.assignee} title={ticket.assignee}>{initial(ticket.assignee)}</span>
    {/if}
  </div>
  <button class="title"><span class="clamp"><Marked text={ticket.title} words={wordsFor(marks, 'title')} /></span></button>
  {#if goal && !boardView.compact}<p class="goal cut"><Marked text={goal} words={wordsFor(marks, 'goal')} /></p>{/if}
  <div class="row facts">
    {#if badge}<span class="badge {badge.tone}" title={badge.title}>{badge.text}</span>{/if}
    {#each beside as b (b.text)}<span class="badge {b.tone}" title={b.title}>{b.text}</span>{/each}
    {#if round}<span class="sub">Round {round}</span>{/if}
    {#if steps.length}
      <span class="ticks" aria-hidden="true">{#each steps as s}<i class={s}></i>{/each}</span>
      <span class="sub n" title={`Done when: ${settled} of ${steps.length}`}>{settled}/{steps.length}</span>
    {/if}
    {#each tagged.shown as g}<span class="tag sub">{@render dot(g.colour, true)}<span class="cut">{g.name}</span></span>{/each}
    {#if tagged.rest.length}<span class="sub" title={[...tagged.shown.map((g) => g.name), ...tagged.rest].join(', ')}>+{tagged.rest.length}</span>{/if}
  </div>
  {#if state === 'work'}
    <div class="doing-line">
      <span class="live" aria-hidden="true"></span>
      <span class="cut grow" title={agent?.doing}>{agent?.doing || 'Being worked on'}</span>
      {#if agent?.model}<span class="model cut">{agent.model}</span>{/if}
    </div>
  {/if}
</div>

<style>
  .card {
    position: relative; cursor: pointer; display: flex; flex-direction: column; gap: 6px; padding: 12px; min-width: 0;
    border-radius: var(--r-box); background: var(--surface); box-shadow: 0 0 0 1px var(--line); user-select: none;
    content-visibility: auto; contain-intrinsic-size: auto 8rem;
    transition: box-shadow var(--fast) var(--curve);
  }
  .card:hover { box-shadow: 0 0 0 1px var(--line), var(--sh-low); }
  .card.selected { box-shadow: 0 0 0 2px var(--accent); }
  .card.selected .title { font-weight: 700; }
  .card.filed { opacity: 0.8; }
  .card:has(.title:focus-visible) { outline: 1.5px solid var(--icon2); }

  .row { display: flex; align-items: center; gap: 8px; min-width: 0; }
  .facts { flex-wrap: wrap; gap: 6px 8px; }
  .facts:empty { display: none; }
  .handle { font: 12px var(--mono); color: var(--text2); flex: none; }
  .ms { display: flex; align-items: center; gap: 5px; flex: 1; min-width: 0; font-size: 12px; color: var(--text2); }
  .more { flex: none; }
  .av { display: grid; place-items: center; width: 20px; height: 20px; border-radius: 99px; flex: none; font-size: 10px; font-weight: 700; background: var(--b-gray); color: var(--t-gray); }
  .av.other { background: var(--b-purple); color: var(--t-purple); }
  .av.hit { outline: 2px solid var(--t-orange); outline-offset: 1px; }
  .title { all: unset; pointer-events: none; display: block; font-weight: 500; line-height: 20px; }
  .clamp { display: -webkit-box; -webkit-box-orient: vertical; -webkit-line-clamp: 2; line-clamp: 2; overflow: hidden; overflow-wrap: anywhere; }
  .cut { min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .goal { margin: 0; }
  .goal, .sub { font-size: 12px; color: var(--text2); }
  .n { font-variant-numeric: tabular-nums; }
  .badge { max-width: 100%; overflow: hidden; }
  /* Ticks give way, so sixty of them fit the card as three do. */
  .ticks { display: flex; gap: 2px; min-width: 0; max-width: 100%; }
  .ticks i { flex: 0 1 10px; width: 10px; min-width: 1px; height: 4px; border-radius: 2px; background: var(--line2); }
  .ticks i.done { background: var(--ok); }
  .ticks i.doing { background: var(--info); }
  .tag { display: inline-flex; align-items: center; gap: 5px; min-width: 0; max-width: 100%; }
  .dot { width: 8px; height: 8px; border-radius: 99px; background: var(--gray); flex: none; }
  .dot.square { border-radius: 2px; }
  .doing-line { display: flex; align-items: center; gap: 8px; margin: 2px -12px -12px; padding: 7px 12px; border-top: 1px solid var(--line); font-size: 12px; color: var(--text2); }
  .grow { flex: 1; }
  .model { flex: none; max-width: 40%; }
  .live { width: 8px; height: 8px; border-radius: 99px; background: var(--lane, var(--info)); flex: none; }

  /* The ring. Inside the card's box: content-visibility clips what is outside. */
  @property --a { syntax: '<angle>'; initial-value: 0deg; inherits: false; }
  .card.ring::before {
    content: ''; position: absolute; inset: 0; border-radius: inherit; padding: 1.5px; pointer-events: none;
    background: conic-gradient(from var(--a), transparent 0 62%, var(--lane, var(--info)));
    -webkit-mask: linear-gradient(#000 0 0) content-box exclude, linear-gradient(#000 0 0);
    mask: linear-gradient(#000 0 0) content-box exclude, linear-gradient(#000 0 0);
    animation: run 5s linear infinite;
  }
  @keyframes run { to { --a: 360deg; } }
  /* No motion asked for: the ring stays, still, so the state is not lost. */
  @media (prefers-reduced-motion: reduce) {
    .card.ring::before { background: var(--lane, var(--info)); }
  }
  /* Forced colours drop shadows and fills: the states keep an edge, the marks their colour. */
  @media (forced-colors: active) {
    .card { outline: 1px solid CanvasText; }
    .card.selected { outline: 3px solid Highlight; }
    .card:has(.title:focus-visible) { outline: 2px dashed Highlight; }
    .card.ring::before, .ticks i, .dot, .live { forced-color-adjust: none; }
  }
</style>
