<script lang="ts">
  // A milestone as a box: colour dot, name, done/total, goal and meter. It holds
  // its size for any text; the full name is its accessible name and its title.
  import type { HTMLButtonAttributes } from 'svelte/elements';
  import { slots } from '@/entities/board';
  import type { Milestone } from '../model/types';
  import MilestoneMeter from './MilestoneMeter.svelte';

  let { milestone: m, on = false, ...rest }: { milestone: Milestone; on?: boolean } & HTMLButtonAttributes = $props();

  const c = $derived(slots([m.colour])[0]);
</script>

<button
  type="button"
  {...rest}
  class="box"
  class:on
  style:--l={c?.light}
  style:--d={c?.dark}
  title={m.label}
  aria-label="{m.label}, {m.done} of {m.total} tickets done"
>
  <span class="row">
    <span class="dot"></span>
    <!-- The label carries the ID where two milestones share the name. -->
    <span class="name">{m.label === m.name ? '' : '⚠ '}{m.label}</span>
    <span class="count">{m.done}/{m.total}</span>
  </span>
  <span class="goal">{m.goal}</span>
  <MilestoneMeter done={m.done} total={m.total} />
</button>

<style>
  .box {
    --c: light-dark(var(--l, var(--text2)), var(--d, var(--text2)));
    width: 100%; height: 110px; padding: 14px; display: flex; flex-direction: column; gap: 8px; text-align: left; overflow: hidden;
    border: 0; border-radius: var(--r-box); background: var(--surface); box-shadow: 0 0 0 1px var(--line);
    transition: box-shadow var(--fast);
  }
  .box:hover { box-shadow: 0 0 0 1px var(--line), var(--sh-low); }
  .box.on { box-shadow: 0 0 0 2px var(--accent); }
  .row { display: flex; align-items: center; gap: 8px; }
  .dot { flex: none; width: 8px; height: 8px; border-radius: 99px; background: var(--c); }
  .name { flex: 1; min-width: 0; overflow: hidden; white-space: nowrap; text-overflow: ellipsis; font-weight: 600; }
  .count { flex: none; font-size: 12px; color: var(--text2); font-variant-numeric: tabular-nums; }
  .goal {
    display: -webkit-box; -webkit-box-orient: vertical; -webkit-line-clamp: 2; line-clamp: 2; overflow: hidden; overflow-wrap: anywhere;
    height: 40px; flex: none; font-size: 12px; line-height: 20px; color: var(--text2);
  }
  /* Forced colours drop fills and shadows: the box keeps an edge. */
  @media (forced-colors: active) {
    .box { outline: 1px solid CanvasText; }
    .box.on { outline: 3px solid Highlight; }
    .box:focus-visible { outline: 3px solid CanvasText; outline-offset: 3px; }
  }
</style>
