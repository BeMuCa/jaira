<script lang="ts">
  import { Button } from '@/shared/ui/button';
  import { age, date } from '@/shared/lib';
  import type { Ticket } from '../model/types';
  import { PLACE_LABELS, badgeLane, fate } from '../model/place';
  import { shortAssignee } from '../model/assignee';
  import { handleOf } from '../model/handle';
  import { LaneBadge } from '@/entities/lane';

  let { ticket, draggable = false, ondragstart, onopen, onremove, removeLabel = 'Remove' }: {
    ticket: Ticket;
    draggable?: boolean;
    ondragstart?: (e: DragEvent) => void;
    onopen?: (id: string) => void;
    // Set, the card carries a button that takes the ticket out of where it
    // is listed: a tap does what a drag does, where there is no drag.
    onremove?: () => void;
    // What the button says to a screen reader.
    removeLabel?: string;
  } = $props();

  const how = $derived(fate(ticket));
</script>

<li
  class={['bg-background grid grid-cols-[auto_minmax(0,1fr)_auto] items-baseline gap-x-2.5 gap-y-1 rounded-lg border px-3 py-2',
    draggable && 'cursor-grab', how === 'left' && 'opacity-60', how === 'rejected' && 'border-l-bad border-l-4', !ticket.direct && 'border-dashed']}
  {draggable}
  {ondragstart}
>
  <span class="text-muted-foreground font-mono">{ticket.handle}</span>
  <Button variant="link" class={['touch:h-auto touch:min-h-9 h-auto justify-start p-0 text-left text-[length:inherit] whitespace-normal', how === 'done' && 'text-muted-foreground line-through']} onclick={() => onopen?.(ticket.id)}>{ticket.title}</Button>
  <LaneBadge lane={badgeLane(ticket)} />
  {#if onremove}
    <Button variant="outline" size="sm" class="col-start-3 row-start-2" aria-label={removeLabel} title={removeLabel} onclick={onremove}>Remove</Button>
  {/if}
  {#if ticket.assignee}
    <span class="text-muted-foreground col-start-2 text-xs" title={ticket.assignee}>{shortAssignee(ticket.assignee)}</span>
  {/if}
  {#if ticket.accepted_while_away}
    <span class="text-look col-start-2 text-xs">accepted by the teamlead, the person was away</span>
  {/if}
  {#if ticket.shipment}
    <span class="text-muted-foreground col-start-2 text-xs">ships with {ticket.shipment.name}: {ticket.shipment.done} of {ticket.shipment.total} done</span>
  {/if}
  {#if ticket.short_path}
    <span class="text-look col-start-2 text-xs">{ticket.short_path}: not checked: {ticket.not_checked?.join(', ')}</span>
  {/if}
  {#if ticket.place && ticket.place !== 'board'}
    <span class="text-muted-foreground col-start-2 text-xs">{PLACE_LABELS[ticket.place]}{#if how === 'left'}{' · left unfinished'}{/if}</span>
  {/if}
  {#if how === 'rejected'}
    <span class="text-destructive col-start-2 text-xs">rejected: {ticket.rejected}{#if ticket.rejected_why}{' – '}{ticket.rejected_why}{/if}</span>
  {/if}
  {#if ticket.created_at || ticket.updated_at}
    <span class="text-muted-foreground col-start-2 text-xs">
      {#if ticket.created_at}<time datetime={ticket.created_at}>created {date(ticket.created_at)}</time>{/if}
      {#if ticket.created_at && ticket.updated_at} · {/if}
      {#if ticket.updated_at}<time datetime={ticket.updated_at} title="Time since the ticket was last written">untouched {age(ticket.updated_at)}</time>{/if}
    </span>
  {/if}
  {#if !ticket.direct}
    <!-- It has no line in the epic to take out: the member it hangs off has. -->
    <span class="text-muted-foreground col-start-2 text-xs">
      {#if ticket.via}
        counted through
        <Button variant="link" class="touch:h-9 h-auto p-0 font-mono text-xs underline" title="Open the member whose line brings this ticket in" onclick={() => onopen?.(ticket.via!)}>{handleOf(ticket.via)}</Button>
        (follows/parent) — take that one out to remove this
      {:else}
        via follows/parent
      {/if}
    </span>
  {/if}
</li>
