<script lang="ts">
  // signoff: finished and waiting for a person to accept it, counted apart
  // from done so it reads neither as finished nor as untouched.
  let { done, signoff = 0, total }: { done: number; signoff?: number; total: number } = $props();
  const share = (n: number) => (total === 0 ? 0 : (n / total) * 100);
  const label = $derived(signoff > 0 ? `${done} done · ${signoff} in signoff of ${total}` : `${done} of ${total} done`);
</script>

<div class="progress" title={label}>
  <div class="meter" aria-hidden="true">
    <i style:width="{share(done)}%"></i><i class="signoff" style:width="{share(signoff)}%"></i>
  </div>
  <span>{label}</span>
</div>

<style>
  .progress { display: flex; align-items: center; gap: 8px; }
  .meter { flex: 1; display: flex; height: 6px; border-radius: 9px; background: var(--line2); overflow: hidden; }
  i { display: block; height: 100%; background: var(--ok); transition: width var(--slow) var(--curve); }
  .signoff { background: var(--orange); }
  span { font-size: 12px; color: var(--text2); white-space: nowrap; font-variant-numeric: tabular-nums; }
  @media (forced-colors: active) { .meter, i { forced-color-adjust: none; } }
</style>
