<script lang="ts">
  let { latest, current, onclick }: { latest: string; current: string; onclick: () => void } = $props();
</script>

<button class="pill" {onclick} title="jaira {latest} is out, this is {current}. Open the release notes.">^ {latest}</button>

<style>
  .pill {
    padding: 0.25rem 0.6rem; border: 1px solid var(--accent); border-radius: 99px; background: none;
    color: var(--accent); font-size: 0.82rem; font-weight: 600; font-variant-numeric: tabular-nums;
    transition: background var(--ease);
  }
  .pill:hover { background: var(--hover); }
</style>
