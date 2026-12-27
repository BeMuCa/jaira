<script lang="ts">
  import { onMount } from 'svelte';
  import { Button } from '@/shared/ui/button';
  import * as Card from '@/shared/ui/card';
  import { Input } from '@/shared/ui/input';
  import { answerName, fetchName, type NameAnswer, type NameQuestion } from '../api/name';

  let q = $state.raw<NameQuestion>();
  let name = $state('');
  let error = $state('');
  let busy = $state(false);
  // They said the person on the list is somebody else, and type another name.
  let other = $state(false);

  function show(next: NameQuestion) {
    q = next;
    name = next.suggested;
    error = '';
    other = false;
  }

  onMount(async () => {
    try {
      show(await fetchName());
    } catch { /* a page without the question is still the page */ }
  });

  async function answer(a: NameAnswer) {
    busy = true;
    try {
      show(await answerName(a));
    } catch (err) {
      error = (err as Error).message;
    } finally {
      busy = false;
    }
  }
</script>

{#if q && q.ask !== ''}
  <Card.Root size="sm" class="mb-4 max-w-prose"><form class="grid gap-3 px-(--card-spacing)" onsubmit={(e) => { e.preventDefault(); void answer({ do: q?.ask === 'name' ? 'set' : 'here', name: name.trim() }); }}>
    {#if q.ask === 'name'}
      <label class="grid gap-1">What should jaira call you? <Input bind:value={name} required autocomplete="nickname" /></label>
      <p class="text-muted-foreground text-sm">The name stands on your tickets, in the chat and in <code>jaira people</code>, on every board of this computer.</p>
    {:else if q.ask === 'rename'}
      <p>On this board you are {q.here}. Rename to {q.name}? {q.here} stays yours as an alias.</p>
    {:else if other}
      <label class="grid gap-1">Your name on this board <Input bind:value={name} required autocomplete="nickname" /></label>
      <p class="text-muted-foreground text-sm">Elsewhere you stay {q.name}.</p>
    {:else}
      <p>{q.here} is already on this board's people list. Is that you?</p>
    {/if}
    {#if error}<p class="text-destructive" role="alert">{error}</p>{/if}
    <div class="flex gap-2">
      {#if q.ask === 'name' || other}
        <Button type="submit" disabled={busy}>Save</Button>
      {:else if q.ask === 'rename'}
        <Button disabled={busy} onclick={() => answer({ do: 'rename' })}>Rename</Button>
        <Button variant="outline" disabled={busy} onclick={() => answer({ do: 'keep' })}>Keep {q.here}</Button>
      {:else}
        <Button disabled={busy} onclick={() => answer({ do: 'join' })}>That is me</Button>
        <Button variant="outline" disabled={busy} onclick={() => { other = true; }}>Somebody else</Button>
      {/if}
    </div>
  </form></Card.Root>
{/if}
