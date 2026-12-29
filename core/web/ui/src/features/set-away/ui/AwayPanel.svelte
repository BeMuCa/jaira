<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import { newId, usePhone, type Signing } from '@/entities/phone';
  import { Refused } from '@/shared/api';
  import { dateTime } from '@/shared/lib';
  import { fetchAway, setAway } from '../api/away';
  import { commonOf, STATES, summaryOf, untilOf } from '../model/away';
  import type { AwayChange, AwayProject, Where } from '../model/types';

  // phone is the page's own; isUnlocked says that its session is open.
  let { phone, isUnlocked }: { phone: ReturnType<typeof usePhone>; isUnlocked: boolean } = $props();

  const REFRESH_MS = 60_000;

  let projects = $state.raw<AwayProject[]>();
  let error = $state('');
  let isBusy = $state(false);
  // When away or the phone ends by itself, as a time of day; '' for never.
  let until = $state('');
  // Whether this address shows and takes it only signed.
  let isSigned = false;
  async function signing(): Promise<Signing | undefined> {
    if (!isSigned) return undefined;
    const open = await phone.read();
    if (!open) throw new Refused('The page is locked. Unlock it and press again.', 'locked');
    return { open, id: newId(), at: phone.here() };
  }

  // Only the load started last may write the panel.
  let loads = 0;
  async function load() {
    const n = ++loads;
    try {
      let got = await fetchAway();
      isSigned = !!got.read_only;
      if (isSigned) got = isUnlocked ? await fetchAway(await signing()) : {};
      if (n !== loads) return;
      projects = got.projects;
      error = '';
    } catch (e) {
      if (n !== loads) return;
      if (e instanceof Refused && e.kind === 'locked') projects = undefined;
      else error = `Where you are could not be read: ${(e as Error).message}`;
    }
  }

  async function press(state: Where, key?: string) {
    if (isBusy) return;
    isBusy = true;
    error = '';
    const end = state === 'here' ? undefined : untilOf(until, new Date())?.toISOString();
    const to: AwayChange = { ...(key === undefined ? { all: true as const } : { key }), state, ...(end && { until: end }) };
    try {
      const by = await signing();
      loads++;
      projects = (await setAway(to, by)).projects;
    } catch (e) {
      error = `Not changed: ${(e as Error).message}`;
    } finally {
      isBusy = false;
    }
  }

  // Locked or unlocked meanwhile: read again.
  $effect(() => {
    void isUnlocked;
    untrack(() => void load());
  });
  onMount(() => {
    const t = setInterval(load, REFRESH_MS);
    const back = () => { if (document.visibilityState === 'visible') void load(); };
    document.addEventListener('visibilitychange', back);
    return () => {
      clearInterval(t);
      document.removeEventListener('visibilitychange', back);
    };
  });
</script>

{#snippet choice(name: string, now: Where | undefined, key?: string)}
  <div class="row" role="group" aria-label={name}>
    {#each STATES as [state, label] (state)}
      <button class="btn" aria-pressed={now === state} disabled={isBusy} onclick={() => press(state, key)}>{label}</button>
    {/each}
  </div>
{/snippet}

{#if projects && projects.length > 0}
  <details class="wait-card">
    <summary><b>Where you are</b> <span class="muted">{summaryOf(projects)}</span></summary>
    <p class="muted">Away: no reports, the teamlead goes on working and collects its questions. On the phone: short answers. Being away is no consent.</p>
    <label>Ends by itself at <input class="field" type="time" bind:value={until} /></label>
    <ul>
      {#if projects.length > 1}
        <li><p><b>All projects</b></p>{@render choice('All projects', commonOf(projects))}</li>
      {/if}
      {#each projects as p (p.key)}
        <li>
          <p>{p.name}{#if p.state !== 'here' && p.until} <span class="muted">until {dateTime(p.until)}</span>{/if}</p>
          {@render choice(p.name, p.state, p.key)}
        </li>
      {/each}
    </ul>
  </details>
{/if}
{#if error}<p class="tone-bad why" role="alert">{error}</p>{/if}

<style>
  summary { min-height: 44px; align-content: center; cursor: pointer; }
  label { display: flex; align-items: center; gap: 0.5rem; margin-top: 0.5rem; }
  label .field { width: 8rem; }
  ul { display: grid; gap: 0.75rem; list-style: none; margin: 0.75rem 0 0; padding: 0; }
  .why { color: var(--tone); }
</style>
