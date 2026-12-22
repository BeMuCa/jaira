<script lang="ts">
  import { flip } from 'svelte/animate';
  import { crossfade } from 'svelte/transition';
  import { cursor, type columns, type BoardData } from '@/entities/board';
  import { create, openBox, TitleBox, type Draft } from '@/features/create-ticket';
  import { laneColour } from '@/entities/lane';
  import { BoardCard, cardFlags, milestoneColours, tagColours } from '@/entities/ticket';
  import { beginDrag, canDrag, carriesMove, dragged, endDrag, lanesOf, move, moveTo, range, startMoveDrag, toggle } from '@/features/move-ticket';
  import Icon, { type IconName } from '@/shared/ui/Icon.svelte';

  let { data, repo, cols, band, selected = '', onopen, oncreated }: {
    data: BoardData;
    repo: string;
    cols: ReturnType<typeof columns>;
    oncreated: (d: Draft) => void;
    band: boolean;
    selected?: string;
    onopen: (id: string) => void;
  } = $props();

  const board = $derived(data.board === 'default' ? '' : data.board);
  const boxLane = $derived(create.box && create.box.repo === repo && create.box.board === board ? create.box.lane : '');
  // A ticket born in done would skip every gate, so no + there.
  const takes = (l: BoardData['lanes'][number]) => l.kind !== 'terminal' && !l.unknown;
  const unsent = $derived(new Set(data.unsent ?? []));
  const KIND: Record<string, IconName> = { work: 'work', human: 'user', terminal: 'check', parking: 'pause' };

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

  function start(e: DragEvent, id: string, title: string) {
    const from = lanesOf(data.tickets, dragged(id, move.picked));
    startMoveDrag(e, Object.keys(from), title);
    beginDrag(from);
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

<div class="board">
  {#each cols as c (c.lane.id)}
    {#if c.thin && boxLane !== c.lane.id}
      <section class="lane thin" data-lane={c.lane.id} class:over={over === c.lane.id} aria-label="{c.title}, empty" style:--lane={laneColour(c.lane.id)}
        ondragover={(e) => dragover(e, c.lane.id, c.lane.unknown)} ondragleave={dragleave} ondrop={(e) => drop(e, c.lane.id)}>
        {#if takes(c.lane)}
          <button class="add" onclick={() => openBox(repo, board, c.lane.id)} aria-label="New ticket in {c.title}" title="New ticket">+</button>
        {/if}
        <span class="vname">{c.title}</span>
      </section>
    {:else}
      <section class="lane" data-lane={c.lane.id} class:over={over === c.lane.id} aria-label={c.title} style:--lane={laneColour(c.lane.id)}
        ondragover={(e) => dragover(e, c.lane.id, c.lane.unknown)} ondragleave={dragleave} ondrop={(e) => drop(e, c.lane.id)}>
        <header>
          <span class="kind" title={c.lane.kind}><Icon name={KIND[c.lane.kind] ?? 'work'} size={15} /></span>
          <h2>{c.title}</h2>
          <span class="n">{c.count}</span>
          {#if c.lane.unknown}<span class="ro" title="No lane file installed for this lane">read-only</span>{/if}
          {#if takes(c.lane)}
            <button class="add end" onclick={() => openBox(repo, board, c.lane.id)} aria-label="New ticket in {c.title}" title="New ticket">+</button>
          {/if}
        </header>
        {#if boxLane === c.lane.id}<TitleBox {oncreated} />{/if}
        <ul class="cards">
          {#each c.cards as card (card.key)}
            {@const id = card.ticket.id}
            {@const can = canDrag(card.ticket, card.filed, move.pending)}
            {@const picked = !card.filed && move.picked.includes(id)}
            <!-- The title button stays the control; the keyboard's drag is m. -->
            <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
            <li data-card={card.key} onfocusin={() => (cursor.id = card.key)} onclick={(e) => current(e.currentTarget, card.key)} animate:flip={{ duration: glide }} in:receive={{ key: card.key }} out:send={{ key: card.key }}
              data-id={card.filed ? undefined : id} draggable={can} class:picked aria-label={picked ? `picked: ${card.ticket.title}` : undefined}
              onclickcapture={(e) => pick(e, id, c.cards.filter((x) => canDrag(x.ticket, x.filed, move.pending)).map((x) => x.ticket.id), can)}
              onmousedown={(e) => e.shiftKey && e.preventDefault()}
              ondragstart={(e) => can && start(e, id, card.ticket.title)}
              ondragend={() => { over = ''; endDrag(); }}>
              <BoardCard
                ticket={card.ticket} filed={card.filed}
                flags={cardFlags(card.ticket, c.lane, unsent)}
                tagColours={tagColours(card.ticket, data.tags)} milestoneColours={milestoneColours(card.ticket, data.milestones)}
                band={band && !card.filed ? (card.ticket.card?.band ?? '') : ''}
                selected={selected === card.ticket.id} {onopen} marks={data.marks}
              />
            </li>
          {/each}
        </ul>
      </section>
    {/if}
  {/each}
</div>

<style>
  .board { display: flex; gap: 0.75rem; align-items: stretch; flex: 1; min-height: 0; padding: 0.25rem 1.25rem 1rem; overflow-x: auto; }
  .lane {
    flex: 1 0 17rem; max-width: 26rem; min-width: 0; display: flex; flex-direction: column;
    background: var(--well); border: 1px solid var(--line); border-radius: 12px; overflow: hidden;
  }
  .lane.thin { flex: 0 0 2.4rem; align-items: center; padding-top: 0.8rem; border-top: 3px solid var(--lane); }
  .vname { writing-mode: vertical-rl; color: var(--muted); font-weight: 600; letter-spacing: 0.02em; white-space: nowrap; }
  header { display: flex; align-items: center; gap: 0.45rem; padding: 0.7rem 0.8rem 0.55rem; border-top: 3px solid var(--lane); }
  .kind { display: grid; color: var(--lane); }
  h2 { margin: 0; font-size: 0.9rem; font-weight: 650; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .n { color: var(--muted); font-variant-numeric: tabular-nums; font-size: 0.85rem; }
  .add { flex: none; width: 1.5rem; height: 1.5rem; padding: 0; border: 0; border-radius: var(--radius-sm); background: none; color: var(--muted); font-size: 1.1rem; line-height: 1; }
  .add:hover { background: var(--hover); color: var(--text); }
  .add.end { margin-left: auto; }
  .lane.thin .add { margin-bottom: 0.4rem; }
  .ro { margin-left: auto; color: var(--waiting); font-size: 0.75rem; }
  .cards { list-style: none; margin: 0; padding: 0 0.55rem 0.6rem; overflow-y: auto; flex: 1; display: flex; flex-direction: column; gap: 0.45rem; }
  /* Two stacked cards are told apart by shade, in place of a frame. */
  .cards > li:nth-child(even) :global(.card:not(.selected)) { background: color-mix(in srgb, var(--card) 94%, var(--text)); }
  .cards > li { list-style: none; }
  /* Picked is filled, the current card (focus) is ringed; a card can be both. */
  .cards > li.picked :global(.card.card) { border-color: var(--accent); background: color-mix(in srgb, var(--accent) 24%, var(--card)); }
  .lane.over { border-color: var(--accent); background: color-mix(in srgb, var(--accent) 10%, var(--well)); }
  /* The drop line: the card lands on top. */
  .lane.over .cards { box-shadow: inset 0 3px 0 var(--accent); }

  @media (max-width: 699px) {
    .board { padding: 0.25rem 0.75rem 0.75rem; }
    .lane { flex-basis: 85vw; }
  }
</style>
