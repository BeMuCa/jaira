<script lang="ts">
  import { onMount } from 'svelte';
  import { answerName, fetchName, type NameAnswer, type NameQuestion } from '../api/name';

  let { repo, onanswered }: { repo: string; onanswered: () => void } = $props();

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
      show(await fetchName(repo));
    } catch { /* a page without the question is still the page */ }
  });

  async function answer(a: NameAnswer) {
    busy = true;
    try {
      show(await answerName(repo, a));
      onanswered();
    } catch (err) {
      error = (err as Error).message;
    } finally {
      busy = false;
    }
  }
</script>

{#if q && q.ask !== ''}
  <form class="choose-name" aria-label="Your name" onsubmit={(e) => { e.preventDefault(); void answer({ do: q?.ask === 'name' ? 'set' : 'here', name: name.trim() }); }}>
    {#if q.ask === 'name'}
      <label>What should jaira call you? <input class="field" bind:value={name} required autocomplete="nickname" /></label>
      <p class="hint">The name stands on your tickets, in the chat and in <code>jaira people</code>, on every board of this computer.</p>
    {:else if q.ask === 'rename'}
      <p>On this board you are {q.here}. Rename to {q.name}? {q.here} stays yours as an alias.</p>
    {:else if other}
      <label>Your name on this board <input class="field" bind:value={name} required autocomplete="nickname" /></label>
      <p class="hint">Elsewhere you stay {q.name}.</p>
    {:else}
      <p>{q.here} is already on this board's people list. Is that you?</p>
    {/if}
    {#if error}<p class="error" role="alert">{error}</p>{/if}
    <div class="actions">
      {#if q.ask === 'name' || other}
        <button class="btn sm primary" type="submit" disabled={busy}>Save</button>
      {:else if q.ask === 'rename'}
        <button class="btn sm primary" type="button" disabled={busy} onclick={() => answer({ do: 'rename' })}>Rename</button>
        <button class="btn sm" type="button" disabled={busy} onclick={() => answer({ do: 'keep' })}>Keep {q.here}</button>
      {:else}
        <button class="btn sm primary" type="button" disabled={busy} onclick={() => answer({ do: 'join' })}>That is me</button>
        <button class="btn sm" type="button" disabled={busy} onclick={() => { other = true; }}>Somebody else</button>
      {/if}
    </div>
  </form>
{/if}

<style>
  .choose-name { display: flex; flex-wrap: wrap; align-items: center; gap: 6px 12px; margin: 0 20px 8px; padding: 8px 12px; border-radius: var(--r-el); background: var(--neutral); }
  label { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; }
  p { margin: 0; overflow-wrap: anywhere; }
  .hint { font-size: 12px; color: var(--text2); }
  .error { color: var(--err-t); }
  .actions { display: flex; gap: 8px; }
  @media (max-width: 759px) { .choose-name { margin: 0 12px 8px; } }
</style>
