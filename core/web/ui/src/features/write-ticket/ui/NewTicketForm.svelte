<script lang="ts">
  import { tick } from 'svelte';
  import XIcon from '@lucide/svelte/icons/x';
  import { LaneBadge } from '@/entities/lane';
  import { Refused } from '@/shared/api';
  import { Button } from '@/shared/ui/button';
  import * as Card from '@/shared/ui/card';
  import { Input } from '@/shared/ui/input';
  import * as NativeSelect from '@/shared/ui/native-select';
  import { Textarea } from '@/shared/ui/textarea';
  import { createTicket, fetchForm } from '../api/write';
  import { emptyTicket, outcome } from '../model/ticket';
  import type { Created, TicketForm } from '../model/types';

  let { isShown, oncreated, onopen }: {
    // The names to choose from are read again each time the form is shown.
    isShown: boolean;
    oncreated: () => void;
    onopen: (id: string) => void;
  } = $props();

  let form = $state.raw<TicketForm>();
  let ticket = $state(emptyTicket());
  let missing = $state.raw<string[]>([]);
  let error = $state('');
  let busy = $state(false);
  let made = $state.raw<Created>();
  let el = $state<HTMLFormElement>();

  const result = $derived(made && outcome(made));

  $effect(() => {
    if (isShown) void load();
  });
  async function load() {
    try {
      form = await fetchForm();
    } catch (e) {
      error = (e as Error).message;
    }
  }

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    if (busy) return;
    busy = true;
    error = '';
    missing = [];
    made = undefined;
    try {
      made = await createTicket(ticket);
      ticket = emptyTicket();
      oncreated();
    } catch (err) {
      error = (err as Error).message;
      missing = err instanceof Refused ? err.missing : [];
    } finally {
      busy = false;
    }
    await tick();
    el?.querySelector<HTMLElement>('[aria-invalid=true]')?.focus();
  }

  async function addItem() {
    ticket.dod.push('');
    await tick();
    el?.querySelector<HTMLElement>(`[data-item="${ticket.dod.length - 1}"]`)?.focus();
  }

  // Enter in an item goes to the next one instead of sending the form.
  function itemKey(e: KeyboardEvent) {
    if (e.key !== 'Enter' || e.isComposing) return;
    e.preventDefault();
    void addItem();
  }

  const FIELD = 'grid gap-1 text-sm text-muted-foreground';
  const bad = (field: string) => (missing.includes(field) ? true : undefined);
</script>

{#snippet need(field: string)}{#if missing.includes(field)}<span class="text-destructive">is missing</span>{/if}{/snippet}

{#if form?.read_only}
  <p class="text-muted-foreground">This address only reads. Write a ticket on the computer where <code>jaira web</code> runs.</p>
{:else}
  <Card.Root><form bind:this={el} class="px-(--card-spacing)" onsubmit={submit} novalidate>
    <!-- Closed while it is sent: the answer empties the form. -->
    <fieldset class="grid min-w-0 gap-4" disabled={busy}>
    <label class={FIELD}><span>Title {@render need('title')}</span>
      <Input class="text-foreground" bind:value={ticket.title} aria-invalid={bad('title')} /></label>
    <label class={FIELD}><span>Goal – what is true once it is done {@render need('goal')}</span>
      <Textarea class="text-foreground" rows={2} bind:value={ticket.goal} aria-invalid={bad('goal')} /></label>
    <label class={FIELD}><span>Context – what is wrong today, what led to this, what is known {@render need('context')}</span>
      <Textarea class="text-foreground" rows={5} bind:value={ticket.context} aria-invalid={bad('context')} /></label>
    <fieldset class={FIELD}>
      <legend class="mb-1">Definition of done – each item can be checked {@render need('dod')}</legend>
      {#each ticket.dod as _, i (i)}
        <div class="flex gap-1.5">
          <Input class="text-foreground" data-item={i} aria-label="Item {i + 1}" bind:value={ticket.dod[i]} aria-invalid={i === 0 ? bad('dod') : undefined} onkeydown={itemKey} />
          {#if ticket.dod.length > 1}<Button variant="ghost" size="icon" aria-label="Remove item {i + 1}" onclick={() => ticket.dod.splice(i, 1)}><XIcon /></Button>{/if}
        </div>
      {/each}
      <Button variant="outline" size="sm" class="text-foreground justify-self-start" onclick={addItem}>+ Item</Button>
    </fieldset>
    <label class={FIELD}><span>Assignee {@render need('assignee')}</span>
      <NativeSelect.Root class="text-foreground max-w-full" bind:value={ticket.assignee} aria-invalid={bad('assignee')}>
        <NativeSelect.Option value="">Choose who does it</NativeSelect.Option>
        {#each form?.people ?? [] as p (p)}<NativeSelect.Option value={p}>{p}</NativeSelect.Option>{/each}
      </NativeSelect.Root></label>
    {#if form?.tags.length}
      <fieldset class={FIELD}>
        <legend class="mb-1">Tags</legend>
        <div class="text-foreground flex flex-wrap gap-1.5">
          {#each form.tags as t (t)}
            <label class="border-input has-checked:border-primary has-checked:bg-accent touch:min-h-11 flex min-h-7 min-w-0 cursor-pointer items-center gap-1.5 rounded-lg border px-2.5">
              <input type="checkbox" value={t} bind:group={ticket.tags} />{t}</label>
          {/each}
        </div>
      </fieldset>
    {/if}
    {#if error}<p class="text-destructive" role="alert">{error}</p>{/if}
    <div class="flex flex-wrap items-center gap-3">
      <Button type="submit" disabled={busy || !form}>{busy ? 'Creating…' : 'Create ticket'}</Button>
      {#if form}<span class="text-muted-foreground flex items-center gap-1.5 text-sm">It lands in <LaneBadge lane={form.lane} /></span>{/if}
    </div>
    </fieldset>
  </form></Card.Root>
{/if}
<div role="status">
  {#if made && result}
    <div class={['mt-3 grid justify-items-start gap-1.5 rounded-lg border px-3 py-2', result.isProblem && 'border-look']}>
      <p class={[result.isProblem && 'text-look']}>{result.text}</p>
      {#if result.reason}<p class="text-muted-foreground text-sm whitespace-pre-line">What it said: {result.reason}</p>{/if}
      <Button variant="outline" size="sm" onclick={() => made && onopen(made.id)}>Open {made.handle}</Button>
    </div>
  {/if}
</div>
