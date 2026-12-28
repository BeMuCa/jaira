<script lang="ts">
  import { tick, untrack } from 'svelte';
  import XIcon from '@lucide/svelte/icons/x';
  import { LaneBadge } from '@/entities/lane';
  import { newId } from '@/entities/phone';
  import { projectKey, Refused } from '@/shared/api';
  import { Button } from '@/shared/ui/button';
  import * as Card from '@/shared/ui/card';
  import { Input } from '@/shared/ui/input';
  import * as NativeSelect from '@/shared/ui/native-select';
  import { Textarea } from '@/shared/ui/textarea';
  import { createTicket, fetchForm } from '../api/write';
  import { draftFrom, keeper, keptAs, newDraft, offeredOnly } from '../model/draft';
  import { outcome } from '../model/ticket';
  import type { Created, TicketForm } from '../model/types';
  import { useWriter } from '../model/writer.svelte';
  import UnlockButton from './UnlockButton.svelte';

  let { board, isShown, oncreated, onopen }: {
    // The board the ticket goes on, '' with all of them shown.
    board: string;
    // The names to choose from are read again each time the form is shown.
    isShown: boolean;
    oncreated: () => void;
    onopen: (id: string) => void;
  } = $props();

  let form = $state.raw<TicketForm>();
  // Kept in the browser with every letter: a reload, or a phone that drops the
  // page in the background, loses nothing.
  const KEPT = `jaira-new-ticket:${projectKey()}`;
  const store = keeper(KEPT, () => localStorage);
  let draft = $state(draftFrom(store.news()?.kept ?? null, newId()));
  const ticket = $derived(draft.ticket);
  const writer = useWriter();
  let missing = $state.raw<string[]>([]);
  let error = $state('');
  // Why the form could not be read, so that nobody knows yet who may write.
  let unread = $state('');
  let busy = $state(false);
  let made = $state.raw<Created>();
  let el = $state<HTMLFormElement>();

  const result = $derived(made && outcome(made));

  $effect(() => store.keep(draft));
  // Takes over what another tab wrote, while this one sends its own too: what
  // is sent is a copy.
  function takeOver() {
    const news = store.news();
    if (news) draft = draftFrom(news.kept, newId());
  }

  $effect(() => {
    void board;
    if (isShown) untrack(() => void load());
  });
  // Not while it is sent: what went through is told by the draft still reading
  // as it was sent.
  function fit() {
    if (form && !busy) draft.ticket = offeredOnly(draft.ticket, form);
  }
  // Only the last one started counts: an earlier one may be for another board.
  let loads = 0;
  async function load() {
    const n = ++loads;
    takeOver();
    try {
      const read = await fetchForm(board);
      if (n !== loads) return;
      form = read;
      fit();
      await writer.look(form);
      unread = '';
    } catch (e) {
      if (n === loads) unread = (e as Error).message;
    }
  }

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    if (busy) return;
    busy = true;
    error = '';
    missing = [];
    made = undefined;
    const sent = $state.snapshot(draft);
    const target = board;
    try {
      made = await createTicket(sent.ticket, target, await writer.signing(sent.id));
      takeOver();
      // What another tab typed since is not what was sent, and stays.
      if (keptAs(draft) === keptAs(sent)) draft = newDraft(newId());
      oncreated();
    } catch (err) {
      takeOver();
      error = failed(err as Error);
      missing = err instanceof Refused ? err.missing : [];
    } finally {
      busy = false;
      fit();
    }
    await tick();
    el?.querySelector<HTMLElement>('[aria-invalid=true]')?.focus();
  }

  function failed(e: Error): string {
    if (e instanceof Refused) {
      // The number is used up: the next press is a ticket of its own, and the
      // person was told to look first.
      if (e.kind === 'unclear') draft.id = newId();
      const before = e.before as Created | undefined;
      return before ? `${before.handle} is there already, from an earlier press and with the text as it was then. What stands here now is not sent: press again to make a second ticket of it.` : e.message;
    }
    return form?.read_only
      ? `jaira web did not answer (${e.message}). The ticket may be there all the same: press again, it is not made twice.`
      : e.message;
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

<!-- A phone drops its connection, and its session ends, behind a dark screen. -->
<svelte:document onvisibilitychange={() => { if (isShown && document.visibilityState === 'visible') void load(); }} />

<svelte:window onstorage={(e) => { if (e.key === KEPT) takeOver(); }} />

{#snippet need(field: string)}{#if missing.includes(field)}<span class="text-destructive">is missing</span>{/if}{/snippet}

{#if writer.access === 'never'}
  <p class="text-muted-foreground">This address only reads. Write a ticket on the computer where <code>jaira web</code> runs.</p>
{:else if writer.access === 'unregistered'}
  <p class="text-muted-foreground">No device is registered yet. Run <code>jaira web device add</code> on the computer where <code>jaira web</code> runs and type its code under Waiting; then you can write a ticket here.</p>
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
    {#if unread}<p class="text-destructive" role="alert">jaira web did not say whether you may write here: {unread}</p>{/if}
    <div class="flex flex-wrap items-center gap-3">
      {#if writer.access === 'locked'}<UnlockButton {writer} label="Unlock to create" />
      {:else if unread && !writer.access}<Button onclick={load}>Try again</Button>
      {:else}<Button type="submit" disabled={busy || !writer.access}>{busy ? 'Creating…' : 'Create ticket'}</Button>{/if}
      {#if form}<span class="text-muted-foreground flex items-center gap-1.5 text-sm">It lands in <LaneBadge lane={form.lane} />{#if board}on board {board}{/if}</span>{/if}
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
