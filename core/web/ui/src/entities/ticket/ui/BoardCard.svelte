<script lang="ts">
  import { Badge } from '@/shared/ui/badge';
  import { Button } from '@/shared/ui/button';
  import { behindRef } from '../model/behind';
  import type { Ticket } from '../model/types';
  import { PLACE_LABELS } from '../model/place';
  import { shortAssignee } from '../model/assignee';

  // A card in the column of its lane, which it does not repeat.
  let { ticket, onopen }: { ticket: Ticket; onopen: (id: string) => void } = $props();
</script>

<!-- The button reaches over the whole card: a finger opens it anywhere. -->
<li class="bg-background hover:border-input relative rounded-lg border px-2.5 py-2">
  <Button variant="link" class="touch:h-auto h-auto w-full justify-start p-0 text-left text-[length:inherit] whitespace-normal after:absolute after:inset-0 after:rounded-lg" title={ticket.title} onclick={() => onopen(ticket.id)}><span class="line-clamp-3">{ticket.title}</span></Button>
  <p class="text-muted-foreground mt-1 flex flex-wrap items-center gap-x-2 gap-y-1 text-xs">
    <span class="font-mono">{ticket.handle}</span>
    <span title={ticket.assignee}>{ticket.assignee ? shortAssignee(ticket.assignee) : 'nobody'}</span>
    {#if ticket.board}<span>board {ticket.board}</span>{/if}
    {#if ticket.question}<strong class="text-look">question</strong>{/if}
    {#if ticket.place === 'ref'}<span>{PLACE_LABELS.ref}</span>{/if}
    {#if ticket.behind_ref}<span class="text-look relative z-1" title={behindRef(ticket.handle)}>file behind ref</span>{/if}
    {#each new Set(ticket.tags) as tag (tag)}<Badge variant="outline" class="text-muted-foreground h-auto max-w-full shrink py-0 whitespace-normal">{tag}</Badge>{/each}
  </p>
</li>
