<script lang="ts">
  import type { SyncState } from '@/entities/sync';
  import { clock } from '@/shared/lib';

  let { sync }: { sync: SyncState } = $props();
</script>

<div class="text-muted-foreground flex flex-wrap items-center gap-x-3 text-sm">
  <span>Last sync: {clock(sync.last_fetch)}</span>
  {#if sync.fetch_error}<span class="text-destructive" title={sync.fetch_error}>fetch failed</span>{/if}
  {#if sync.push_error}<span class="text-destructive" title={sync.push_error}>push failed — queued, retried on the next change</span>{/if}
  {#each sync.refused ?? [] as line}<span class="text-destructive whitespace-pre-line">{line}</span>{/each}
</div>
