<script lang="ts">
  import { LaneBadge } from '@/entities/lane';
  import type { Milestone } from '@/entities/message';
  import * as Dialog from '@/shared/ui/dialog';

  let { milestone: m, onopen }: { milestone: Milestone; onopen: (id: string) => void } = $props();
</script>

<Dialog.Title class="pr-8 text-lg leading-snug font-semibold">{m.name}</Dialog.Title>
<p class="text-muted-foreground">Milestone · {m.tickets.filter((t) => t.done).length} of {m.tickets.length} done</p>
{#if m.goal}<p>{m.goal}</p>{/if}
<ul class="grid gap-1">
  {#each m.tickets as t (t.id)}
    <li><button type="button" class="hover:bg-accent focus-visible:ring-ring/50 touch:min-h-11 flex w-full flex-wrap items-center gap-x-2 rounded-lg px-2 py-1 text-left outline-none focus-visible:ring-3" onclick={() => onopen(t.id)}>
      <span class="font-mono">{t.handle}</span> <span class="min-w-0 flex-1">{t.title}</span> {#if t.lane}<LaneBadge lane={t.lane} />{/if}</button></li>
  {:else}<li class="text-muted-foreground">No ticket is in it.</li>{/each}
</ul>
