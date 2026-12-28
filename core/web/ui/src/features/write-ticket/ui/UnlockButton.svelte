<script lang="ts">
  import { Button } from '@/shared/ui/button';
  import type { Writer } from '../model/writer.svelte';

  let { writer, label }: { writer: Writer; label: string } = $props();

  let error = $state('');
  let busy = $state(false);

  // The passkey is asked for only straight inside the tap: nothing is waited for
  // before it.
  async function unlock() {
    busy = true;
    error = '';
    try {
      await writer.unlock();
    } catch (e) {
      error = (e as Error).message;
    }
    busy = false;
  }
</script>

<Button type="button" disabled={busy || !writer.isReady} onclick={unlock}>{label}</Button>
{#if error}<p class="text-destructive text-sm" role="alert">Not unlocked: {error}</p>{/if}
