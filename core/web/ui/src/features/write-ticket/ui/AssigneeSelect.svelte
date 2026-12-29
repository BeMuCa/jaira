<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import { newId, UnlockButton, useWriter } from '@/entities/phone';
  import { Refused } from '@/shared/api';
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

  const writer = useWriter();
  let form = $state.raw<TicketForm>();
  // svelte-ignore state_referenced_locally
  let now = $state(assignee);
  // svelte-ignore state_referenced_locally
  let picked = $state(assignee);
  let busy = $state(false);
  // Changed elsewhere while the ticket is open; not over a choice being saved.
  $effect(() => {
    const a = assignee;
    untrack(() => { if (!busy) now = picked = a; });
  });
  let said = $state('');
  let error = $state('');
  // Why the names could not be read; over with the next good read.
  let unread = $state('');

  async function load() {
    try {
      // Only its people are read, and those are the same on every board.
      form = await fetchForm('default');
      await writer.look(form);
      unread = '';
    } catch (e) { unread = (e as Error).message; }
  }
  onMount(load);

  async function pick() {
    busy = true;
    error = said = '';
    try {
      const { unsent } = await setAssignee(id, picked, now, await writer.signing(newId()));
      now = picked;
      said = unsent ? `Saved on this computer, not sent yet: ${unsent}` : 'Saved.';
    } catch (e) {
      picked = now;
      error = e instanceof Refused ? e.message : `jaira web did not answer (${(e as Error).message}). It may be saved all the same: open the ticket again to see.`;
    } finally {
      busy = false;
      onchanged();
    }
  }
</script>

<svelte:document onvisibilitychange={() => { if (document.visibilityState === 'visible') void load(); }} />

<div class="grid gap-1">
  {#if form && writer.access === 'open'}
    <label class="text-muted-foreground flex flex-wrap items-center gap-2">Assignee
      <NativeSelect.Root class="text-foreground max-w-full" bind:value={picked} onchange={pick} disabled={busy}>
        <NativeSelect.Option value="">nobody</NativeSelect.Option>
        {#each choicesFor(form.people, now) as p (p)}<NativeSelect.Option value={p}>{p}</NativeSelect.Option>{/each}
      </NativeSelect.Root>
    </label>
  {:else}
    <p class="text-muted-foreground">Assignee <span class="text-foreground">{now || 'nobody'}</span></p>
    {#if writer.access === 'locked'}<div><UnlockButton {writer} label="Unlock to change it" /></div>{/if}
  {/if}
  <p class="text-muted-foreground text-sm empty:hidden" role="status">{busy ? 'Saving…' : said}</p>
  {#if error || unread}<p class="text-destructive text-sm" role="alert">{error || unread}</p>{/if}
</div>
