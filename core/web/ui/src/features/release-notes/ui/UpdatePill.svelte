<script lang="ts">
  let { latest, current, onclick }: { latest: string; current: string; onclick: () => void } = $props();
</script>

<button class="badge blue pill" {onclick} title="jaira {latest} is out, this is {current}. Open the release notes.">^ {latest}</button>

<style>
  .pill { font-variant-numeric: tabular-nums; }
</style>
