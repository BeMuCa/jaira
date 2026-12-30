<script lang="ts">
  import { untrack } from 'svelte';
  import XIcon from '@lucide/svelte/icons/x';
  import { onChange } from '@/entities/sync';
  import { NoteItem, PLACE_LABELS, badgeLane, fetchTicket, isFiled, type TicketDetail } from '@/entities/ticket';
  import { LaneBadge } from '@/entities/lane';
  import { AssigneeSelect } from '@/features/write-ticket';
  import { Button } from '@/shared/ui/button';
  import * as Dialog from '@/shared/ui/dialog';
  import { dateTime } from '@/shared/lib';

  let { ticket: opened, onclose, onchanged }: { ticket: TicketDetail; onclose: () => void; onchanged: () => void } = $props();

  // As opened, and then as it stands after each change. One that cannot be read
  // stays as it was: the list behind says why.
  let ticket = $state.raw(untrack(() => opened));
  let reads = 0;
  async function reread() {
    const n = ++reads;
    const now = await fetchTicket(ticket.id).catch(() => undefined);
    if (now && n === reads) ticket = now;
  }
  onChange(reread);

  // A ticket worked over several rounds carries dozens of notes; the newest
  // ones say where it stands, so the older ones fold away until asked for.
  const SHOWN = 5;
  let all = $state(false);
  // Counted once: a note that comes in while the ticket is open must not fold
  // away the one being read.
  const older = untrack(() => Math.max(0, ticket.notes.length - SHOWN));
  const hidden = $derived(all ? 0 : older);
  const notes = $derived(ticket.notes.slice(hidden));
</script>

<article class="grid min-w-0 gap-1">
  <header class="bg-popover sticky top-0 -mx-4 flex items-center gap-3 px-4 py-2">
    <span class="text-muted-foreground font-mono">{ticket.handle}</span>
    <LaneBadge lane={badgeLane(ticket)} />
    {#if ticket.place !== 'board'}<span class="text-muted-foreground text-sm">{PLACE_LABELS[ticket.place]}</span>{/if}
    <Button variant="ghost" size="icon-sm" class="ml-auto" onclick={onclose} aria-label="Close"><XIcon /></Button>
  </header>
  <Dialog.Title class="mb-1 text-lg leading-snug font-semibold">{ticket.title}</Dialog.Title>
  {#if ticket.rejected}
    <section class="border-destructive grid gap-0.5 rounded-lg border px-3 py-2" aria-label="Rejected">
      <strong>Rejected: {ticket.rejected.kind}</strong>
      {#if ticket.rejected.by || ticket.rejected.at}
        <small class="text-muted-foreground">{ticket.rejected.by ?? ''}{#if ticket.rejected.by && ticket.rejected.at}{', '}{/if}{#if ticket.rejected.at}{dateTime(ticket.rejected.at)}{/if}</small>
      {/if}
      {#if ticket.rejected.why}<p class="whitespace-pre-line">{ticket.rejected.why}</p>{/if}
    </section>
  {/if}
  {#if !isFiled(ticket.place)}
    <AssigneeSelect id={ticket.id} assignee={ticket.assignee} onchanged={() => { void reread(); onchanged(); }} />
  {:else if ticket.assignee}
    <p class="text-muted-foreground">Assignee <span class="text-foreground">{ticket.assignee}</span></p>
  {/if}
  {#if ticket.accepted_while_away}
    <p class="mt-3"><strong class="text-look">Accepted by the teamlead, the person was away</strong> · {dateTime(ticket.accepted_while_away)}</p>
  {/if}
  {#if ticket.shipment}
    <p class="mt-3">Ships with <strong>{ticket.shipment.name}</strong>: {ticket.shipment.done} of {ticket.shipment.total} done</p>
  {/if}
  {#if ticket.short_path}
    <p class="mt-3"><strong class="text-look">{ticket.short_path}: not checked: {ticket.not_checked?.join(', ')}</strong> · {ticket.short_path_why}</p>
  {/if}
  {#if ticket.goal}<h3 class="text-muted-foreground mt-3">Goal</h3><p class="whitespace-pre-line">{ticket.goal}</p>{/if}
  {#if ticket.context}<h3 class="text-muted-foreground mt-3">Context</h3><p class="whitespace-pre-line">{ticket.context}</p>{/if}
  {#if ticket.dod.length}
    <h3 class="text-muted-foreground mt-3">Definition of done</h3>
    <ul class="grid gap-1">
      {#each ticket.dod as item, i (i)}
        <li class={item.done ? 'text-muted-foreground' : ''}><span aria-hidden="true">{item.done ? '☑' : '☐'}</span> {item.text}</li>
      {/each}
    </ul>
  {/if}
  <h3 class="text-muted-foreground mt-3">Notes <small>{ticket.notes.length}</small></h3>
  {#if ticket.notes.length === 0}
    <p class="text-muted-foreground">No notes yet.</p>
  {:else}
    {#if hidden > 0}
      <Button variant="outline" size="sm" class="mb-1 justify-self-start" onclick={() => (all = true)}>Show all {ticket.notes.length} notes ({hidden} older)</Button>
    {/if}
    <ol>
      {#each notes as note, i (hidden + i)}
        <NoteItem {note} />
      {/each}
    </ol>
  {/if}
</article>
