<script lang="ts">
  import { onMount } from 'svelte';
  import { Refused } from '@/shared/api';
  import { Button } from '@/shared/ui/button';
  import * as Card from '@/shared/ui/card';
  import { Input } from '@/shared/ui/input';
  import { fetchName, setName } from '../api/name';

  let ask = $state(false);
  let name = $state('');
  let error = $state('');
  // The name refused because somebody has it; while it still stands in the
  // field, "That is me" may take it.
  let taken = $state('');
  let busy = $state(false);

  onMount(async () => {
    try {
      const q = await fetchName();
      name = q.suggested;
      ask = q.ask;
    } catch { /* a page without the question is still the page */ }
  });

  async function answer(value: string, join = false) {
    busy = true;
    try {
      await setName(value, join);
      ask = false;
    } catch (err) {
      error = (err as Error).message;
      taken = err instanceof Refused && err.kind === 'name-taken' ? value : '';
    } finally {
      busy = false;
    }
  }
</script>

{#if ask}
  <Card.Root size="sm" class="mb-4 max-w-prose"><form class="grid gap-3 px-(--card-spacing)" onsubmit={(e) => { e.preventDefault(); void answer(name.trim()); }}>
    <label class="grid gap-1">What should jaira call you? <Input bind:value={name} required autocomplete="nickname" /></label>
    <p class="text-muted-foreground text-sm">The name stands on your tickets, in the chat and in <code>jaira people</code>, on every board of this computer. <code>jaira whoami --set &lt;name&gt;</code> changes it later.</p>
    {#if error}<p class="text-destructive" role="alert">{error}</p>{/if}
    <div class="flex gap-2">
      <Button type="submit" disabled={busy}>Save</Button>
      {#if taken !== '' && taken === name.trim()}<Button variant="outline" disabled={busy} onclick={() => answer(taken, true)}>That is me</Button>{/if}
      <Button variant="outline" disabled={busy} onclick={() => answer('')}>Do not ask again</Button>
    </div>
  </form></Card.Root>
{/if}
