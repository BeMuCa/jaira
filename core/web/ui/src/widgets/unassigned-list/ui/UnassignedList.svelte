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
  <section>
    <div class="head">
      <h2>In no epic</h2>
      <span class="count">{tickets.length}</span>
    </div>
    {#if tickets.length === 0}
      <p class="drophint">{empty}</p>
    {:else}
      <ul>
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

<style>
  section { display: grid; grid-template-columns: minmax(0, 1fr); gap: 8px; align-content: start; min-height: 8rem; min-width: 0; }
  .head { display: flex; align-items: center; gap: 8px; height: 40px; }
  h2 { margin: 0; }
  .count { font-size: 12px; color: var(--text2); font-variant-numeric: tabular-nums; }
  ul { display: grid; grid-template-columns: minmax(0, 1fr); gap: 8px; padding: 0; margin: 0; }
</style>
