<script lang="ts">
  // signoff: finished and waiting for a person to accept it, counted apart
  // from done so it reads neither as finished nor as untouched.
  let { done, signoff = 0, total }: { done: number; signoff?: number; total: number } = $props();
  const pct = (n: number) => (total === 0 ? 0 : Math.round((n / total) * 100));
  const label = $derived(signoff > 0 ? `${done} done · ${signoff} in signoff of ${total}` : `${done} of ${total} done`);
</script>

<div class="bg-muted relative h-6 overflow-hidden rounded-md" title={label}>
  <div class="bg-back/30 absolute inset-y-0 left-0" style:width="{pct(done)}%"></div>
  <div class="bg-look/40 absolute inset-y-0" style:left="{pct(done)}%" style:width="{pct(signoff)}%"></div>
  <span class="relative px-2 text-xs leading-6">{label}</span>
</div>
