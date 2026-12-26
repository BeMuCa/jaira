<script lang="ts">
  import { laneColour, type Lane } from '@/entities/lane';
  import { BoardCard, type Ticket } from '@/entities/ticket';
  import { Button } from '@/shared/ui/button';
  import { columns } from '../model/columns';

  let { lanes, tickets, onopen }: { lanes: Lane[]; tickets: Ticket[]; onopen: (id: string) => void } = $props();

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
    look();
  });

  // The strip follows, so the lane on screen is always named in it.
  $effect(() => {
    const c = all(strip).find((c) => c.dataset.lane === here);
    if (strip && c) strip.scrollBy({ left: leftIn(strip, c) - (strip.clientWidth - c.offsetWidth) / 2 });
  });
</script>

<!-- On a phone one lane at a time: swipe, or jump with the strip. Empty lanes
     are left out there; at a computer each is a narrow column. -->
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
        <ul class="grid min-h-0 content-start gap-1.5 overflow-y-auto px-2 pt-0.5 pb-2">
          {#each c.tickets as ticket (ticket.id)}<BoardCard {ticket} {onopen} />{/each}
        </ul>
      {/if}
    </section>
  {/each}
</div>
