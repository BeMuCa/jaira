<script lang="ts">
  // One value out of a few: a segmented control for up to four, a dropdown for
  // more (a value written into a file by hand makes five). id names the control,
  // labelledby the text of its row.
  let { id, labelledby, options, value, onpick }: {
    id: string;
    labelledby: string;
    options: { value: string; text: string }[];
    value: string;
    onpick: (v: string) => void;
  } = $props();
</script>

{#if options.length <= 4}
  <div class="seg" {id} role="group" aria-labelledby={labelledby}>
    {#each options as o (o.value)}
      <button type="button" data-value={o.value} aria-pressed={o.value === value} onclick={() => o.value !== value && onpick(o.value)}>{o.text}</button>
    {/each}
  </div>
{:else}
  <select class="field" {id} aria-labelledby={labelledby} {value} onchange={(e) => onpick(e.currentTarget.value)}>
    {#each options as o (o.value)}<option value={o.value}>{o.text}</option>{/each}
  </select>
{/if}

<style>
  @media (max-width: 759px) {
    .seg button { height: 36px; padding: 0 10px; }
  }
</style>
