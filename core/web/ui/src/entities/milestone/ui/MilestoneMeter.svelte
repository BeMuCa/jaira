<script lang="ts">
  // The bar under a milestone, filled by done/total in --c. The figures stand in
  // text beside it, so it says nothing to a screen reader.
  import { ratio } from '../model/ratio';

  let { done, total }: { done: number; total: number } = $props();
</script>

<span class="meter" aria-hidden="true"><i style:transform="scaleX({ratio(done, total)})"></i></span>

<style>
  .meter { display: block; height: 6px; border-radius: 9px; background: var(--line2); overflow: hidden; }
  i { display: block; height: 100%; border-radius: inherit; background: var(--c, var(--ok)); transform-origin: 0 0; transition: transform var(--slow) var(--curve); }
  @media (forced-colors: active) {
    .meter { outline: 1px solid CanvasText; }
    i { forced-color-adjust: none; background: CanvasText; }
  }
</style>
