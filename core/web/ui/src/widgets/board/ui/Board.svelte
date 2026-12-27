<script lang="ts">
  import { tick, type Snippet } from 'svelte';
  import { flip } from 'svelte/animate';
  import { MediaQuery } from 'svelte/reactivity';
  import { crossfade } from 'svelte/transition';
  import { cursor, ticketState, type columns, type BoardData } from '@/entities/board';
  import { laneColour, laneIcon } from '@/entities/lane';
  import { BoardCard, workOf } from '@/entities/ticket';
  import { beginDrag, canDrag, carriesMove, dragged, endDrag, lanesOf, move, moveTo, range, startMoveDrag, toggle } from '@/features/move-ticket';
  import { counted } from '@/features/file-away';
  import Choice from '@/shared/ui/Choice.svelte';
  import Icon from '@/shared/ui/Icon.svelte';
  import { keepLane, keepView, recall, toggled, type View } from '../model/view';
  import Flow from './Flow.svelte';

  let { data, repo, cols, filter, band, selected = '', onopen, onfile, lead }: {
    data: BoardData;
    repo: string;
    cols: ReturnType<typeof columns>;
    // What narrows the cards, '' for nothing: matches must not hide folded.
    filter: string;
    band: boolean;
    selected?: string;
    onopen: (id: string) => void;
    onfile: () => void;
    lead?: Snippet; // a page state, drawn before the lanes
  } = $props();

  type Column = ReturnType<typeof columns>[number];

  // On a phone the lanes are swiped through, or listed below each other to unfold.
  const phone = new MediaQuery('max-width: 759px');
  let kept = $derived(recall(repo)); // written by show() and fold(), read again for another repository
  const isList = $derived(phone.current && kept.view === 'list');
  // By cards, not by thin: z widens the empty lanes.
  const lanes = $derived(isList ? cols.filter((c) => c.cards.length) : cols);
  // Under a filter every lane starts open, and what is folded there lasts until
  // the filter changes.
  let folded = $derived.by((): string[] => (void filter, []));
  const isUnfolded = (id: string) => (filter ? !folded.includes(id) : kept.open.includes(id));
  // The lanes whose cards are on screen: the ones the keyboard may reach.
  export const inSight = () => (isList ? lanes.filter((c) => isUnfolded(c.lane.id)) : cols);

  function show(view: string) {
    kept = { ...kept, view: view as View };
    keepView(view as View);
    board?.scrollTo(0, 0);
  }

  async function fold(id: string, section: Element | null) {
    if (filter) folded = toggled(folded, id);
    else {
      kept = { ...kept, open: toggled(kept.open, id) };
      keepLane(repo, id, kept.open.includes(id));
    }
    if (isUnfolded(id)) return;
    await tick(); // the lane may have been folded from far down, its header stuck on top
    section?.scrollIntoView({ block: 'nearest' });
  }

  // File away stands on the last lane while it holds a ticket to file.
  const toFile = $derived(counted(data, false));
  const unsent = $derived(new Set(data.unsent ?? []));
  // Looked at again now and then: a session that goes quiet changes nothing on
  // disk, and its card must stop naming an agent all the same.
  let now = $state(Date.now());
  $effect(() => {
    const t = setInterval(() => (now = Date.now()), 30_000);
    return () => clearInterval(t);
  });
  const work = $derived(workOf(data.sessions, data.stale_after_ms, now));
  // One state per card, for the card and its mark on the flow map.
  const states = $derived(new Map(cols.flatMap((c) => c.cards.map((x) => [x.key, ticketState(x.ticket, c.lane, work.has(x.ticket.id))] as const))));
  let board = $state<HTMLElement>();
  // The snap holds on to the lane it sat on, which puts a new page state off screen.
  $effect(() => {
    if (lead) board?.scrollTo({ left: 0 });
  });

  // A card that changes lane slides across, one that changes place in its lane
  // glides; with motion switched off in the system both are instant.
  const still = matchMedia('(prefers-reduced-motion: reduce)').matches;
  const [send, receive] = crossfade({ duration: still ? 0 : 240 });
  const glide = still ? 0 : 200;

  // The lane the pointer is over, when a drop there would move something.
  let over = $state('');

  // Ctrl or Cmd picks a card, Shift a range of its lane; neither opens it.
  function pick(e: MouseEvent, id: string, lane: string[], can: boolean) {
    if (!(e.ctrlKey || e.metaKey || e.shiftKey)) return;
    e.preventDefault();
    e.stopPropagation();
    if (!can) return;
    move.picked = e.shiftKey ? range(move.picked, lane, move.anchor, id) : toggle(move.picked, id);
    move.anchor = id;
  }

  // A click on the card makes it the current one, as a press of its button does.
  function current(li: HTMLElement, key: string) {
    cursor.id = key;
    li.querySelector<HTMLElement>('button.title')?.focus({ preventScroll: true });
  }

  function start(e: DragEvent, id: string) {
    const from = lanesOf(data.tickets, dragged(id, move.picked));
    startMoveDrag(e, Object.keys(from));
    beginDrag(from, data.tickets);
  }

  // Only our own drag, onto a lane the board has, with a card from elsewhere.
  function dragover(e: DragEvent, lane: string, unknown: boolean | undefined) {
    if (unknown || !move.dragging || !carriesMove(e)) return;
    e.preventDefault();
    over = Object.values(move.dragging).every((l) => l === lane) ? '' : lane;
  }

  function dragleave(e: DragEvent) {
    if (!(e.currentTarget as Element).contains(e.relatedTarget as Node | null)) over = '';
  }

  function drop(e: DragEvent, lane: string) {
    over = '';
    const from = move.dragging;
    if (!from || !carriesMove(e)) return;
    e.preventDefault();
    endDrag();
    void moveTo(data, from, lane);
  }
</script>

{#if phone.current}
  <div class="view">
    <span id="board-view">Show lanes as</span>
    <Choice id="board-view-choice" labelledby="board-view" options={[{ value: 'swipe', text: 'Swipe' }, { value: 'list', text: 'List' }]} value={kept.view} onpick={show} />
  </div>
{/if}
<!-- The list's headers name every filled lane: no map beside them. -->
{#if !isList}
  <Flow {cols} {states} {board} {over} ondragover={dragover} ondragleave={dragleave} ondrop={drop} />
{/if}
<!-- One scroller for both ways, and one row in it: every lane is as tall as the
     tallest, so headers stick and a short lane takes a drop wherever it is. -->
<div class="board" class:list={isList} bind:this={board}>
  <div class="lanes">
  {#if lead}<div class="lead">{@render lead()}</div>{/if}
  {#each lanes as c (c.lane.id)}
    {@const canFile = c.lane.id === toFile.lane && toFile.ids.length > 0}
    <section class="lane" class:thin={c.thin} data-lane={c.lane.id} class:over={over === c.lane.id} aria-label={c.thin ? `${c.title}, empty` : c.title} style:--lane={laneColour(c.lane.id)}
      ondragover={(e) => dragover(e, c.lane.id, c.lane.unknown)} ondragleave={dragleave} ondrop={(e) => drop(e, c.lane.id)}>
      {#if isList}
        {@const isOpen = isUnfolded(c.lane.id)}
        <header>
          <h2 title={c.title}>
            <button class="fold" aria-expanded={isOpen} onclick={(e) => fold(c.lane.id, e.currentTarget.closest('section'))}>
              <Icon name={isOpen ? 'up' : 'down'} />
              {@render kind(c, true)}
              <span class="title">{c.title}</span>
              <span class="n">{c.count}</span>
            </button>
          </h2>
          {@render extras(c, canFile)}
        </header>
        {#if isOpen}{@render cards(c)}{/if}
      {:else if c.thin}
        {#if canFile}
          <button class="btn ghost sm ico" onclick={onfile} aria-label="File away" title="Move finished tickets to the logbook"><Icon name="logbook" size={15} /></button>
        {/if}
        <span class="vname">{c.title}</span>
      {:else}
        <header>
          {@render kind(c)}
          <h2 title={c.title}>{c.title}</h2>
          <span class="n">{c.count}</span>
          {@render extras(c, canFile)}
        </header>
        {#if !c.cards.length}<p class="drophint">Nothing here</p>{/if}
        {@render cards(c)}
      {/if}
    </section>
  {/each}
  </div>
</div>

<!-- mute: inside a button its title would join the button's name. -->
{#snippet kind(c: Column, mute = false)}
  {@const agentic = c.lane.kind === 'work' && c.lane.agentic}
  <span class="kind" aria-hidden={mute || undefined} title={c.lane.kind !== 'work' ? c.lane.kind : agentic ? 'agent lane' : 'manual lane'}><Icon name={laneIcon(c.lane)} size={15} /></span>
{/snippet}

{#snippet extras(c: Column, canFile: boolean)}
  {#if c.lane.unknown}<span class="ro" title="No lane file installed for this lane">read-only</span>{/if}
  {#if canFile}
    <button class="btn ghost sm file" onclick={onfile} title="Move finished tickets to the logbook">File away</button>
  {/if}
{/snippet}

{#snippet cards(c: Column)}
  <ul class="cards">
    {#each c.cards as card (card.key)}
      {@const id = card.ticket.id}
      {@const can = canDrag(card.ticket, card.filed, move.pending)}
      {@const picked = !card.filed && move.picked.includes(id)}
      <!-- The title button stays the control; the keyboard's drag is m. -->
      <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
      <li data-card={card.key} onfocusin={() => (cursor.id = card.key)} onclick={(e) => current(e.currentTarget, card.key)} animate:flip={{ duration: glide }} in:receive={{ key: card.key }} out:send={{ key: card.key }}
        draggable={can} class:picked class:lifted={!card.filed && !!move.dragging?.[id]} aria-label={picked ? `picked: ${card.ticket.title}` : undefined}
        onclickcapture={(e) => pick(e, id, c.cards.filter((x) => canDrag(x.ticket, x.filed, move.pending)).map((x) => x.ticket.id), can)}
        onmousedown={(e) => e.shiftKey && e.preventDefault()}
        ondragstart={(e) => can && start(e, id)}
        ondragend={() => { over = ''; endDrag(); }}>
        <BoardCard
          ticket={card.ticket} filed={card.filed} lane={c.lane} state={states.get(card.key) ?? ''}
          agent={work.get(id)} {unsent} tags={data.tags} milestones={data.milestones}
          {band} selected={selected === id} {onopen} marks={data.marks}
        />
      </li>
    {/each}
  </ul>
{/snippet}

<style>
  .board { flex: 1; min-height: 0; overflow: auto; padding: 0 20px 20px; scroll-padding: 48px 20px 8px; scrollbar-width: thin; scrollbar-color: var(--neutral) transparent; }
  .lead { flex: 0 1 360px; min-width: 200px; align-self: flex-start; }
  .lanes { display: flex; gap: 12px; align-items: stretch; min-height: 100%; width: max-content; min-width: 100%; }
  .lane { flex: 0 0 288px; min-width: 0; display: flex; flex-direction: column; padding: 0 6px 12px; border-radius: var(--r-box); }
  .lane.thin { flex-basis: 44px; align-items: center; gap: 8px; padding: 8px 0; background: light-dark(#0000000a, #ffffff0a); }
  .vname { position: sticky; top: 8px; writing-mode: vertical-rl; color: var(--text2); font-weight: 500; white-space: nowrap; }
  header { position: sticky; top: 0; z-index: 4; display: flex; align-items: center; gap: 8px; height: 40px; flex: none; margin: 0 -6px; padding: 0 6px 0 10px; background: var(--body); border-radius: var(--r-box); }
  .kind { display: grid; color: var(--lane); }
  h2 { margin: 0; font-size: 14px; font-weight: 600; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .n { color: var(--text2); font-variant-numeric: tabular-nums; font-size: 12px; }
  .file { margin-left: auto; }
  .ro { margin-left: auto; color: var(--t-orange); font-size: 12px; }
  .view { display: flex; align-items: center; justify-content: space-between; gap: 8px; flex: none; margin: 0 12px 8px; color: var(--text2); font-size: 12px; }
  .fold { display: flex; align-items: center; gap: 8px; width: 100%; min-height: 44px; padding: 0 6px; border: 0; border-radius: var(--r-in); background: none; color: inherit; font: inherit; text-align: left; }
  .fold:focus-visible { outline-offset: -2px; }
  .title { min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .drophint { display: grid; place-items: center; height: 56px; flex: none; margin: 0 0 8px; border: 1.5px dashed var(--line2); border-radius: var(--r-box); color: var(--text2); font-size: 12px; }
  /* 1px, or the sticky header covers the top of the first card's edge. */
  .cards { list-style: none; margin: 0; padding: 1px 0 0; flex: 1; display: flex; flex-direction: column; gap: 8px; }
  .cards > li { list-style: none; min-width: 0; }
  /* Picked is filled, the current card (focus) is ringed; a card can be both. */
  .cards > li.picked :global(.card.card) { box-shadow: 0 0 0 2px var(--info); background: color-mix(in srgb, var(--info) 8%, var(--surface)); }
  .cards > li.lifted { opacity: 0.35; }
  .lane.over { background: var(--hover); box-shadow: inset 0 0 0 2px var(--lane); }
  /* Solid, or the cards scrolled under it show through. */
  .lane.over header { background: linear-gradient(var(--hover), var(--hover)), var(--body); }

  @media (forced-colors: active) {
    .cards > li.picked :global(.card.card) { outline: 3px solid Highlight; }
    .lane.over { outline: 2px solid Highlight; }
  }
  @media (max-width: 759px) {
    .board { padding: 0 12px 12px; scroll-snap-type: x proximity; scroll-padding-inline: 12px; }
    .lead, .lane { scroll-snap-align: start; }
    .lane { flex-basis: min(300px, 82vw); }
    .lane.thin { flex-basis: 44px; }
    /* The list: one column of full width, where a flex-basis would be a height. */
    .board.list { scroll-snap-type: none; }
    .list .lanes { flex-direction: column; gap: 4px; width: auto; min-width: 0; min-height: 0; }
    .list .lead, .list .lane { flex: none; width: auto; align-self: stretch; }
    .list .lane { padding-bottom: 0; }
    .list header { height: 44px; padding-left: 4px; }
    .list h2 { flex: 1; }
    .list .cards { padding-bottom: 8px; }
  }
</style>
