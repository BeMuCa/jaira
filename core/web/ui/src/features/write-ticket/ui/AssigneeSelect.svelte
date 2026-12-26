<script lang="ts">
  import { onMount } from 'svelte';
  import * as NativeSelect from '@/shared/ui/native-select';
  import { fetchForm, setAssignee } from '../api/write';
  import { choicesFor } from '../model/ticket';
  import type { TicketForm } from '../model/types';

  let { id, assignee, onchanged }: {
    id: string;
    assignee: string;
    // Called after a refusal too: somebody else changed the ticket then.
    onchanged: () => void;
  } = $props();

  let form = $state.raw<TicketForm>();
  // svelte-ignore state_referenced_locally
  let now = $state(assignee);
  // svelte-ignore state_referenced_locally
  let picked = $state(assignee);
  let busy = $state(false);
  let said = $state('');
  let error = $state('');

  onMount(async () => {
    try { form = await fetchForm(); } catch (e) { error = (e as Error).message; }
  });

  async function pick() {
    busy = true;
    error = said = '';
    try {
      const { unsent } = await setAssignee(id, picked, now);
      now = picked;
      said = unsent ? `Saved on this computer, not sent yet: ${unsent}` : 'Saved.';
    } catch (e) {
      picked = now;
      error = (e as Error).message;
    } finally {
      busy = false;
      onchanged();
    }
  }
</script>

<div class="grid gap-1">
  {#if form && !form.read_only}
    <label class="text-muted-foreground flex flex-wrap items-center gap-2">Assignee
      <NativeSelect.Root class="text-foreground max-w-full" bind:value={picked} onchange={pick} disabled={busy}>
        <NativeSelect.Option value="">nobody</NativeSelect.Option>
        {#each choicesFor(form.people, now) as p (p)}<NativeSelect.Option value={p}>{p}</NativeSelect.Option>{/each}
      </NativeSelect.Root>
    </label>
  {:else}
    <p class="text-muted-foreground">Assignee <span class="text-foreground">{now || 'nobody'}</span></p>
  {/if}
  <p class="text-muted-foreground text-sm empty:hidden" role="status">{busy ? 'Saving…' : said}</p>
  {#if error}<p class="text-destructive text-sm" role="alert">{error}</p>{/if}
</div>
