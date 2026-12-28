<script lang="ts">
  // Enter on a [+]: a new milestone, or one that exists already.
  let { where, onnew, onconnect, oncancel }: {
    where: string;
    onnew: () => void;
    onconnect: () => void;
    oncancel: () => void;
  } = $props();
</script>

<h2>Add a milestone</h2>
<p class="hint">It goes {where}.</p>
<div class="actions">
  <button class="btn primary" onclick={onnew}>New milestone</button>
  <button class="btn" onclick={onconnect}>Connect an existing one</button>
  <button class="btn" onclick={oncancel}>Cancel</button>
</div>

<style>
  h2 { margin: 0 0 6px; }
  .hint { margin: 0 0 12px; color: var(--text2); font-size: 12px; }
  .actions { display: flex; flex-wrap: wrap; gap: 8px; }
</style>
