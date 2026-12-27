<script lang="ts">
  import { untrack } from 'svelte';
  import { MediaQuery } from 'svelte/reactivity';
  import ChevronRightIcon from '@lucide/svelte/icons/chevron-right';
  import { laneColour, type Lane } from '@/entities/lane';
  import { BoardCard, type Ticket } from '@/entities/ticket';
  import { Button } from '@/shared/ui/button';
  import { columns } from '../model/columns';
  import { keepLane, keepView, recall, toggled, type View } from '../model/view';

  let { project, lanes, tickets, filter, onopen }: {
    // The key the open lanes are kept under.
    project: string;
    lanes: Lane[];
    tickets: Ticket[];
    // What narrows the tickets, '' for nothing: matches must not hide folded.
    filter: string;
    onopen: (id: string) => void;
  } = $props();

  const VIEWS: { view: View; label: string }[] = [{ view: 'swipe', label: 'Swipe' }, { view: 'list', label: 'List' }];
  const phone = new MediaQuery('width < 48rem');
  let kept = $state.raw(untrack(() => recall(project)));
  const isList = $derived(phone.current && kept.view === 'list');
  // Under a filter every lane starts open. What is folded there lasts until
  // the filter changes; without one each lane is back as the person left it.
  let folded = $state.raw<string[]>([]);
  $effect(() => {
    void filter;
    folded = [];
  });
  const isUnfolded = (id: string) => (filter ? !folded.includes(id) : kept.open.includes(id));

  function show(view: View) {
    kept = { ...kept, view };
    keepView(view);
  }

  function fold(id: string) {
    if (filter) {
      folded = toggled(folded, id);
      return;
    }
    kept = { ...kept, open: toggled(kept.open, id) };
    keepLane(project, id, kept.open.includes(id));
  }

  const cols = $derived(columns(lanes, tickets));
  const filled = $derived(cols.filter((c) => c.tickets.length > 0));

  let board = $state<HTMLElement>();
  let strip = $state<HTMLElement>();
  // The lane a phone shows: the column nearest to the left edge.
  let here = $state('');

  const all = (e: HTMLElement | undefined) => [...(e?.querySelectorAll<HTMLElement>('[data-lane]') ?? [])].filter((c) => c.offsetWidth > 0);
  const leftIn = (e: HTMLElement, c: HTMLElement) => c.getBoundingClientRect().left - e.getBoundingClientRect().left;

  function look() {
    const b = board;
    if (!b) return;
    const off = (c: HTMLElement) => Math.abs(leftIn(b, c));
    const nearest = all(b).reduce<HTMLElement | undefined>((a, c) => (a && off(a) <= off(c) ? a : c), undefined);
    here = nearest?.dataset.lane ?? '';
  }

  function jump(id: string) {
    const c = all(board).find((c) => c.dataset.lane === id);
    if (!board || !c) return;
    const still = matchMedia('(prefers-reduced-motion: reduce)').matches;
    board.scrollBy({ left: leftIn(board, c), behavior: still ? 'auto' : 'smooth' });
  }

  // A filter or a reread can take the lane on screen away.
  $effect(() => {
    void filled;
    void isList;
    look();
  });

  // The strip follows, so the lane on screen is always named in it.
  $effect(() => {
    const c = all(strip).find((c) => c.dataset.lane === here);
    if (strip && c) strip.scrollBy({ left: leftIn(strip, c) - (strip.clientWidth - c.offsetWidth) / 2 });
  });
</script>

<!-- On a phone one lane at a time: swipe, or jump with the strip; or all of
     them below each other, to unfold. Empty lanes are left out there; at a
     computer each is a narrow column. -->
<div role="group" aria-label="Show lanes as" class="grid grid-cols-2 gap-1.5 md:hidden">
  {#each VIEWS as v (v.view)}
    <Button variant="outline" aria-pressed={kept.view === v.view} onclick={() => show(v.view)}>{v.label}</Button>
  {/each}
</div>

{#if isList}
  {#each filled as c (c.id)}
    {@const isOpen = isUnfolded(c.id)}
    <section aria-label="{c.title}, {c.tickets.length}" class="bg-sidebar rounded-lg border border-l-4" style="border-left-color: {laneColour(c.id)}">
      <h2>
        <Button variant="ghost" class="w-full justify-start text-base font-semibold" aria-expanded={isOpen} onclick={() => fold(c.id)}>
          <ChevronRightIcon class={isOpen ? 'rotate-90' : ''} aria-hidden="true" />
          <span class="truncate">{c.title}</span> <small class="text-muted-foreground font-normal">{c.tickets.length}</small>
        </Button>
      </h2>
      {#if isOpen}{@render cards(c.tickets, 'p-2')}{/if}
    </section>
  {/each}
{:else}
  <nav bind:this={strip} aria-label="Lanes" class="-mx-3 flex shrink-0 gap-1.5 overflow-x-auto px-3 py-1 md:hidden">
    {#each filled as c (c.id)}
      <Button variant="outline" data-lane={c.id} class="aria-[current]:bg-accent max-w-[80%] border-l-4 aria-[current]:font-semibold" style="border-left-color: {laneColour(c.id)}" aria-current={c.id === here ? 'true' : undefined} onclick={() => jump(c.id)}>
        <span class="truncate">{c.title}</span> <span class="text-muted-foreground font-normal">{c.tickets.length}</span>
      </Button>
    {/each}
  </nav>

  <div bind:this={board} onscroll={look} class="flex min-h-96 flex-[1_1_0] gap-2.5 overflow-x-auto max-md:snap-x max-md:snap-mandatory">
    {#each cols as c (c.id)}
      {@const isEmpty = c.tickets.length === 0}
      <section
        data-lane={c.id}
        aria-label="{c.title}, {isEmpty ? 'empty' : c.tickets.length}"
        class={['bg-sidebar flex min-h-0 shrink-0 flex-col rounded-lg border border-t-3', isEmpty ? 'w-10 max-md:hidden' : 'w-[88%] snap-start md:w-70', !isEmpty && filled.length === 1 && 'max-md:w-full']}
        style="border-top-color: {laneColour(c.id)}"
      >
        <h2 class={['text-sm', isEmpty ? 'text-muted-foreground max-h-full truncate px-2.5 py-3 [writing-mode:vertical-rl]' : 'flex items-baseline gap-2 px-3 py-2']} title={c.title}>
          {#if isEmpty}{c.title}{:else}<span class="truncate" style="color: {laneColour(c.id)}">{c.title}</span> <small class="text-muted-foreground font-normal">{c.tickets.length}</small>{/if}
        </h2>
        {#if !isEmpty}
          {@render cards(c.tickets, 'min-h-0 content-start overflow-y-auto px-2 pt-0.5 pb-2')}
        {/if}
      </section>
    {/each}
  </div>
{/if}

{#snippet cards(list: Ticket[], classes: string)}
  <ul class={['grid gap-1.5', classes]}>
    {#each list as ticket (ticket.id)}<BoardCard {ticket} {onopen} />{/each}
  </ul>
{/snippet}
