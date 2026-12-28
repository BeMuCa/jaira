<script lang="ts">
  import { MilestoneBox, type Roadmap } from '@/entities/milestone';
  import Icon from '@/shared/ui/Icon.svelte';
  import { PAD_X, arrowPath, picture, same, targetKey, targets, type Box, type Target } from '../model/geometry';

  // The milestone roadmap, left to right: a box per placed milestone, an arrow
  // from each predecessor (the parent solid, further ones dashed) and the [+]
  // targets. The arrows are drawn in SVG, the boxes and [+] are buttons placed
  // over it by the geometry. The picture scrolls inside its own frame, so a
  // large roadmap never widens the page.
  let { data, sel, onselect, onopen, onplus }: {
    data: Roadmap;
    sel: Target;
    onselect: (t: Target) => void;
    onopen: (id: string) => void;
    onplus: (t: Target) => void;
  } = $props();

  let frame: HTMLElement;

  // Focus is the selection: the page moves it with the arrows (and after a
  // dialog gives focus back), and a focus or click sets the selection, so Enter
  // and Space always act on what is highlighted. `keep` leaves focus alone when
  // it is outside the graph.
  export function focusTarget(t: Target, keep = false) {
    if (keep && !frame.contains(document.activeElement)) return;
    const el = frame.querySelector<HTMLElement>(`[data-target="${CSS.escape(targetKey(t))}"]`);
    // focus() alone may leave a box half outside a narrow frame.
    el?.focus({ preventScroll: true });
    el?.scrollIntoView({ block: 'nearest', inline: 'nearest' });
  }
  const focused = (t: Target) => {
    if (!same(sel, t)) onselect(t);
  };

  const p = $derived(picture(data.grid));
  const byId = $derived(Object.fromEntries(data.milestones.map((m) => [m.id, m])));
  const plus = $derived(targets(data.grid, p, sel).filter((t) => t.target.kind !== 'bubble'));
  const plusText: Record<string, string> = { below: 'Next', far: 'New swimlane' };

  const plusLabel = (t: Target) => {
    if (t.kind === 'far') return 'Add a milestone as a swimlane of its own';
    const label = byId[t.id]?.label ?? t.id;
    return t.kind === 'right' ? `Add a milestone beside ${label}` : `Add a milestone after ${label}`;
  };
  const at = (b: Box) => `position:absolute;left:${b.x}px;top:${b.y}px;width:${b.w}px;height:${b.h}px`;
</script>

<div class="frame" data-graph role="group" aria-label="Milestone roadmap" bind:this={frame}>
  <div class="canvas" style:width="{p.width}px" style:height="{p.height}px">
    <svg width={p.width} height={p.height} viewBox="0 0 {p.width} {p.height}" aria-hidden="true">
      <defs>
        <marker id="roadmap-head" markerWidth="9" markerHeight="9" refX="7" refY="4.5" orient="auto" markerUnits="userSpaceOnUse">
          <path d="M2 1L7 4.5L2 8" class="head" />
        </marker>
      </defs>
      {#each p.lines as y (y)}
        <line class="lane" x1={PAD_X} x2={p.width - PAD_X} y1={y} y2={y} />
      {/each}
      {#each data.grid.arrows as a (a.from + '>' + a.to)}
        <path class="arrow" class:extra={a.extra} d={arrowPath(p, a)} marker-end="url(#roadmap-head)" />
      {/each}
    </svg>

    {#each data.grid.bubbles as b (b.id)}
      {@const m = byId[b.id]}
      {@const t: Target = { kind: 'bubble', id: b.id }}
      {#if m}
        <MilestoneBox
          milestone={m} on={same(sel, t)} style={at(p.boxes[b.id])} aria-pressed={same(sel, t)}
          data-target={targetKey(t)} onfocus={() => focused(t)}
          onclick={() => { onselect(t); onopen(b.id); }}
        />
      {/if}
    {/each}

    {#each plus as t (targetKey(t.target))}
      <button
        type="button" class="plus" class:on={same(sel, t.target)} style={at(t.box)}
        aria-label={plusLabel(t.target)} title={plusLabel(t.target)}
        data-target={targetKey(t.target)} onfocus={() => focused(t.target)}
        onclick={() => { onselect(t.target); onplus(t.target); }}
      ><Icon name="plus" />{plusText[t.target.kind]}</button>
    {/each}
  </div>
</div>

<style>
  .frame { overflow: auto; max-width: 100%; max-height: 100%; }
  .canvas { position: relative; }
  svg { display: block; }
  .lane { stroke: var(--line2); stroke-dasharray: 4 4; }
  .arrow { fill: none; stroke: var(--icon2); stroke-width: 1.5; stroke-linecap: round; stroke-linejoin: round; }
  .arrow.extra { stroke-dasharray: 6 4; }
  .head { fill: none; stroke: var(--icon2); stroke-width: 1.5; stroke-linecap: round; stroke-linejoin: round; }
  .plus {
    display: flex; align-items: center; justify-content: center; gap: 6px; padding: 0; white-space: nowrap;
    border: 1.5px dashed var(--line2); border-radius: var(--r-el); background: none; color: var(--text2);
  }
  .plus:hover, .plus.on { color: var(--text); background: var(--hover); }
  .plus.on { border: 1.5px solid var(--accent); }
</style>
