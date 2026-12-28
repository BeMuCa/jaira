<script lang="ts">
  import { markCap, marks, visibleRange, type columns, type TicketState } from '@/entities/board';
  import { laneColour } from '@/entities/lane';

  // The whole pipeline above the lanes: one stage per lane with a mark per
  // ticket. A click scrolls the board to the lane, a card dropped on a stage
  // moves as if dropped on the lane, and the bar shows the lanes in sight.
  let { cols, states, board, over, ondragover, ondragleave, ondrop }: {
    cols: ReturnType<typeof columns>;
    states: ReadonlyMap<string, TicketState>;
    board: HTMLElement | undefined;
    over: string;
    ondragover: (e: DragEvent, lane: string, unknown: boolean | undefined) => void;
    ondragleave: (e: DragEvent) => void;
    ondrop: (e: DragEvent, lane: string) => void;
  } = $props();

  let row = $state<HTMLElement>();
  let bar = $state<HTMLElement>();

  function sync() {
    if (!board || !row || !bar) return;
    const b = board.getBoundingClientRect();
    const lanes = [...board.querySelectorAll('section[data-lane]')].map((e) => e.getBoundingClientRect());
    const x = row.getBoundingClientRect().left;
    const stages = [...row.querySelectorAll('[data-stage]')].map((e) => e.getBoundingClientRect()).map((r) => ({ left: r.left - x, width: r.width }));
    const { start, width } = visibleRange(lanes, stages, b.left, b.right);
    bar.style.transform = `translateX(${start}px)`;
    bar.style.width = `${width}px`;
  }

  // Scrolling, a resize, and lanes that come, go or turn thin all move the bar.
  $effect(() => {
    const el = board;
    if (!el?.firstElementChild || !row) return;
    const seen = new ResizeObserver(sync);
    for (const e of [el, el.firstElementChild, row]) seen.observe(e);
    el.addEventListener('scroll', sync, { passive: true });
    return () => {
      seen.disconnect();
      el.removeEventListener('scroll', sync);
    };
  });
  $effect(() => {
    void cols;
    sync();
  });

  function jump(id: string) {
    const lane = board?.querySelector(`section[data-lane="${CSS.escape(id)}"]`);
    if (!board || !lane) return;
    const b = board.getBoundingClientRect();
    const l = lane.getBoundingClientRect();
    const still = matchMedia('(prefers-reduced-motion: reduce)').matches;
    board.scrollBy({ left: l.left - b.left - Math.max(12, (b.width - l.width) / 2), top: -board.scrollTop, behavior: still ? 'auto' : 'smooth' });
  }
</script>

<div class="flow" role="group" aria-label="Pipeline, one mark per ticket">
  <!-- A stage never gets too narrow for its marks and the +n: the map scrolls. -->
  <div class="stages" bind:this={row} style:min-width={`${cols.length * (markCap(cols.length) < 5 ? 80 : 96)}px`}>
    {#each cols as c (c.lane.id)}
      {@const m = marks(c.cards.filter((x) => !x.filed).map((x) => states.get(x.key) ?? ''), cols.length)}
      {@const name = `${c.title}: ${c.count} ${c.count === 1 ? 'ticket' : 'tickets'}`}
      <button class="stage" class:over={over === c.lane.id} data-stage={c.lane.id} style:--lane={laneColour(c.lane.id)} title={name} aria-label={name}
        onclick={() => jump(c.lane.id)} ondragover={(e) => ondragover(e, c.lane.id, c.lane.unknown)} {ondragleave} ondrop={(e) => ondrop(e, c.lane.id)}>
        <span class="pips" aria-hidden="true">
          {#each m.shown as s}<span class="pip {s}"></span>{:else}<span class="none"></span>{/each}
          {#if m.more}<span class="plusn">+{m.more}</span>{/if}
        </span>
        <span class="name">{c.title}</span>
      </button>
    {/each}
    <span class="rule"></span><span class="bar" bind:this={bar}></span>
  </div>
</div>

<style>
  .flow { flex: none; margin: 0 20px 8px; overflow-x: auto; scrollbar-width: thin; scrollbar-color: var(--neutral) transparent; }
  .stages { position: relative; display: flex; padding-bottom: 6px; }
  .stage { flex: 1 1 0; min-width: 0; padding: 6px 6px 8px; border: 0; border-radius: var(--r-in); background: none; text-align: left; }
  .stage:hover { background: var(--hover); }
  .stage:focus-visible { outline-offset: -2px; }
  .stage.over { background: var(--press); box-shadow: inset 0 0 0 2px var(--lane); }
  .name { display: block; font-size: 12px; line-height: 18px; color: var(--text2); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .pips { display: flex; align-items: center; gap: 4px; height: 14px; }
  .pip { width: 7px; height: 7px; border-radius: 99px; flex: none; box-shadow: inset 0 0 0 1.5px var(--icon2); }
  .pip.work { background: var(--lane); box-shadow: 0 0 0 2px color-mix(in srgb, var(--lane) 35%, transparent); }
  .pip.wait { background: var(--orange); box-shadow: none; border-radius: 1px; transform: rotate(45deg); }
  .pip.done { background: var(--green); box-shadow: none; }
  .pip.stop { background: var(--red); box-shadow: none; border-radius: 1px; }
  .plusn { font-size: 12px; line-height: 14px; color: var(--text2); font-variant-numeric: tabular-nums; }
  .none { width: 10px; height: 1.5px; background: var(--line2); }
  .rule, .bar { position: absolute; left: 0; bottom: 0; height: 3px; border-radius: 9px; }
  .rule { right: 0; background: var(--line); }
  .bar { width: 0; background: var(--accent); pointer-events: none; }

  @media (forced-colors: active) {
    .pip, .none, .bar { forced-color-adjust: none; }
    .stage.over { outline: 2px solid Highlight; }
  }
  @media (max-width: 759px) {
    .flow { margin: 0 12px 8px; }
    .rule, .bar { display: none; }
  }
</style>
