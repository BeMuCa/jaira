<script lang="ts">
  import { TicketCard, isFiled, type Ticket } from '@/entities/ticket';
  import { DropTarget, startTicketDrag } from '@/features/assign-to-epic';

  let { tickets, empty, onremove, onopen }: {
    tickets: Ticket[];
    // What the column says when it shows nothing.
    empty: string;
    // A ticket dragged here out of an epic leaves that epic.
    onremove: (epic: string, id: string) => void;
    onopen: (id: string) => void;
  } = $props();
</script>

<DropTarget ondropticket={(t) => t.from && onremove(t.from, t.id)}>
  <section class="min-h-24">
    <h2 class="mb-2">Tickets in no epic <small class="text-muted-foreground font-normal">{tickets.length}</small></h2>
    {#if tickets.length === 0}
      <p class="text-muted-foreground">{empty}</p>
    {:else}
      <ul class="grid gap-1.5">
        {#each tickets as ticket (ticket.id)}
          <!-- A filed ticket is read, not sorted: it has left the board. -->
          <TicketCard
            {ticket}
            {onopen}
            draggable={!isFiled(ticket.place)}
            ondragstart={isFiled(ticket.place) ? undefined : (e) => startTicketDrag(e, ticket.id)}
          />
        {/each}
      </ul>
    {/if}
  </section>
</DropTarget>
