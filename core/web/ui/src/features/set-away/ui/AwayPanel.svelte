<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import { newId, useWriter } from '@/entities/phone';
  import { Refused } from '@/shared/api';
  import { lang, words } from '@/shared/lang';
  import { dateTime } from '@/shared/lib';
  import { Button } from '@/shared/ui/button';
  import * as Card from '@/shared/ui/card';
  import { Input } from '@/shared/ui/input';
  import { fetchAway, setAway } from '../api/away';
  import { commonOf, mandateOf, questionOf, STATES, summaryOf, untilOf } from '../model/away';
  import type { AwayChange, AwayProject, Where } from '../model/types';

  // isUnlocked: the page's own session is open; it is this one's too.
  let { isUnlocked }: { isUnlocked: boolean } = $props();

  const REFRESH_MS = 60_000;

  let projects = $state.raw<AwayProject[]>();
  let error = $state('');
  let isBusy = $state(false);
  // When away or the phone ends by itself, as a time of day; '' for never.
  let until = $state('');
  const writer = useWriter();
  const question = $derived(questionOf(projects ?? [], lang()));

  // Only the load started last may write the panel.
  let loads = 0;
  async function load() {
    const n = ++loads;
    try {
      let got = await fetchAway();
      await writer.look(got);
      if (got.read_only) got = writer.access === 'open' ? await fetchAway(await writer.signing(newId())) : {};
      if (n !== loads) return;
      projects = got.projects;
      error = '';
    } catch (e) {
      if (n !== loads) return;
      if (e instanceof Refused && e.kind === 'locked') projects = undefined;
      else error = `Where you are could not be read: ${(e as Error).message}`;
    }
  }

  function press(state: Where, key?: string) {
    const end = state === 'here' ? undefined : untilOf(until, new Date())?.toISOString();
    const to: AwayChange = { ...(key === undefined ? { all: true as const } : { key }), state, ...(end && { until: end }) };
    return send(to);
  }

  async function send(to: AwayChange) {
    if (isBusy) return;
    isBusy = true;
    error = '';
    try {
      const by = await writer.signing(newId());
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
  <div class="flex flex-wrap gap-1.5" role="group" aria-label={name}>
    {#each STATES as [state] (state)}
      <Button size="sm" class="touch:min-h-11" variant={now === state ? 'default' : 'outline'} aria-pressed={now === state} disabled={isBusy} onclick={() => press(state, key)}>{words()[state]}</Button>
    {/each}
  </div>
{/snippet}

{#if question}
  <Card.Root size="sm" class="my-3 gap-2 px-(--card-spacing)">
    <p class="font-semibold">{question.text}</p>
    <div class="flex flex-wrap items-center gap-1.5">
      <Button size="sm" class="touch:min-h-11" disabled={isBusy} onclick={() => send({ back: true })}>{question.yes}</Button>
      {#if question.no}
        <!-- No takes this device's signature: the mandate goes on by it. -->
        <Button size="sm" class="touch:min-h-11" variant="outline" disabled={isBusy || !isUnlocked} onclick={() => send({ back: false })}>{question.no}</Button>
        {#if !isUnlocked}<span class="text-muted-foreground text-sm">{question.locked}</span>{/if}
      {/if}
    </div>
  </Card.Root>
{/if}
{#if projects && projects.length > 0}
  <Card.Root size="sm" class="my-3 px-(--card-spacing)">
    <details>
      <summary class="touch:min-h-11 cursor-pointer content-center"><b>Where you are</b> <span class="text-muted-foreground">{summaryOf(projects)}</span></summary>
      <p class="text-muted-foreground mt-2 text-sm">Away: no reports, the teamlead goes on working and collects its questions. On the phone: short answers. Being away is no consent: only where you turned on "{words().mandateOn}" does it accept and merge your tickets meanwhile.</p>
      <label class="mt-3 flex items-center gap-2 text-sm">Ends by itself at <Input type="time" class="w-32" bind:value={until} /></label>
      <ul class="mt-3 grid gap-3">
        {#if projects.length > 1}
          <li><p class="mb-1 font-semibold">All projects</p>{@render choice('All projects', commonOf(projects))}</li>
        {/if}
        {#each projects as p (p.key)}
          <li>
            <p class="mb-1">{p.name}{#if p.state !== 'here' && p.until} <span class="text-muted-foreground text-sm">until {dateTime(p.until)}</span>{/if}</p>
            {@render choice(p.name, p.state, p.key)}
            <div class="mt-1.5 flex flex-wrap items-center gap-2 text-sm">
              <!-- On takes this device's signature; off is anybody's. -->
              <Button size="sm" class="touch:min-h-11" variant={p.mandate ? 'default' : 'outline'} disabled={isBusy || (!p.mandate && !isUnlocked)} onclick={() => send({ key: p.key, mandate: !p.mandate })}>{p.mandate ? words().mandateOff : words().mandateOn}</Button>
              <span class="text-muted-foreground">{mandateOf(p)}{#if !p.mandate && !isUnlocked}{' '}Unlock this device to turn it on.{/if}</span>
            </div>
          </li>
        {/each}
      </ul>
    </details>
  </Card.Root>
{/if}
{#if error}<p class="text-destructive my-2 text-sm" role="alert">{error}</p>{/if}
