<script lang="ts">
  import { EpicProgress, nameBeside, type Epic } from '@/entities/epic';
  import { TicketCard } from '@/entities/ticket';
  import { DropTarget, startTicketDrag } from '@/features/assign-to-epic';
  import { addQuestion, closeQuestion, visible } from '@/features/close-epic';
  import { CreateEpicForm } from '@/features/create-epic';
  import { EditEpicForm, type EpicEdit } from '@/features/edit-epic';
  import { Badge } from '@/shared/ui/badge';
  import { Button } from '@/shared/ui/button';
  import * as Card from '@/shared/ui/card';
  import * as Dialog from '@/shared/ui/dialog';
  import { renderMarkdown } from '@/shared/lib';

  let { epics, expanded = false, onassign, onremove, onclose, onreopen, oncreate, onedit, onopen }: {
    epics: Epic[];
    // Open every epic's ticket list: a filter's matches must not hide folded.
    // Unset again, each epic is back as the person left it.
    expanded?: boolean;
    // from is the epic the ticket was dragged out of, empty from the left.
    // force is set only after the person confirmed a drop into a closed epic.
    onassign: (epic: string, id: string, from: string, force: boolean) => void;
    // force is set only after the person confirmed closing with unfinished tickets.
    onclose: (epic: string, force: boolean) => void;
    onreopen: (epic: string) => void;
    // Takes a member out of the epic: the Remove button, a tap with no drag.
    onremove: (epic: string, id: string) => void;
    oncreate: (name: string, title: string, description: string) => Promise<void>;
    // Resolves when the edit is written; throws with the server's message.
    onedit: (name: string, edit: EpicEdit) => Promise<void>;
    onopen: (id: string) => void;
  } = $props();

  // Which epics the person unfolded by hand, by name. Only a toggle made
  // while nothing is forced open counts: the page's own opening is not theirs.
  let unfolded = $state<Record<string, boolean>>({});
  // The one epic whose editor is open, by name.
  let editing = $state('');
  // Closed epics are finished features: hidden unless the person asks.
  let showClosed = $state(false);
  const closedCount = $derived(epics.filter((e) => e.closed).length);
  const listed = $derived(visible(epics, showClosed));

  // The question before a write, and that write. Answered no, or closed, it
  // writes nothing; answered yes, it goes with force, past the refusal the
  // question stood for.
  let asking = $state.raw<{ question: string; yes: string; write: () => void }>();
  let isAsking = $state(false);
  function confirmed(question: string | null, yes: string, write: () => void) {
    if (question === null) return write();
    asking = { question, yes, write };
    isAsking = true;
  }

  function drop(epic: Epic, id: string, from: string) {
    if (from === epic.name) return;
    const q = addQuestion(epic);
    confirmed(q, 'Put it in', () => onassign(epic.name, id, from, q !== null));
  }

  function close(epic: Epic) {
    const q = closeQuestion(epic);
    confirmed(q, 'Close it', () => onclose(epic.name, q !== null));
  }

  // A key without a break wraps instead of widening the page.
  const KEY = 'touch:min-h-8 h-auto min-h-5 max-w-full shrink whitespace-normal';
</script>

<section class="grid content-start gap-3">
  <h2>Epics <small class="text-muted-foreground font-normal">{listed.length}</small></h2>
  {#if closedCount > 0}
    <label class="text-muted-foreground touch:min-h-11 flex items-center gap-2 text-sm"><input type="checkbox" bind:checked={showClosed} /> Show closed ({closedCount})</label>
  {/if}
  <CreateEpicForm {oncreate} />
  {#if listed.length === 0}
    <p class="text-muted-foreground">{closedCount > 0 ? 'No open epics.' : 'No epics yet.'}</p>
  {/if}
  {#each listed as epic (epic.name)}
    <DropTarget ondropticket={(t) => drop(epic, t.id, t.from)}>
      <Card.Root size="sm" class={epic.closed ? 'opacity-70' : ''}><Card.Content class="grid gap-2">
        <header class="grid gap-2">
          <h3 class="text-base">{epic.title}{#if nameBeside(epic)} <small class="text-muted-foreground ml-2 font-mono text-xs font-normal" title="the name to type into 'jaira epic …'">{nameBeside(epic)}</small>{/if}{#if epic.closed} <Badge variant="outline" class="ml-2">closed</Badge>{/if}</h3>
          <EpicProgress done={epic.done} signoff={epic.signoff} total={epic.total} />
        </header>
        {#if editing === epic.name}
          <EditEpicForm
            {epic}
            oncancel={() => (editing = '')}
            onsave={async (edit) => {
              await onedit(epic.name, edit);
              editing = '';
            }}
          />
        {:else}
          {#if epic.description}<p class="whitespace-pre-line">{epic.description}</p>{/if}
          {#if epic.external?.length}
            <p class="flex flex-wrap gap-1.5">
              {#each epic.external as x (x.key)}
                <!-- link is set by the server only for an http(s) url. -->
                {#if x.link}<Badge variant="outline" class="{KEY} underline" href={x.link} target="_blank" rel="noopener noreferrer">{x.key}</Badge>{:else}<Badge variant="outline" class={KEY} title={x.url}>{x.key}</Badge>{/if}
              {/each}
            </p>
          {/if}
          {#if epic.text}
            <!-- Folded by default: the description line says what it is, the text says it at length. -->
            <details>
              <summary class="text-muted-foreground touch:py-2.5 text-sm">Text</summary>
              <!-- renderMarkdown escapes raw HTML and sanitises what is left. -->
              <div class="md">{@html renderMarkdown(epic.text)}</div>
            </details>
          {/if}
          <div class="flex gap-2">
            <Button variant="outline" size="sm" onclick={() => (editing = epic.name)}>Edit</Button>
            {#if epic.closed}
              <Button variant="outline" size="sm" onclick={() => onreopen(epic.name)}>Reopen</Button>
            {:else}
              <Button variant="outline" size="sm" onclick={() => close(epic)}>Close</Button>
            {/if}
          </div>
        {/if}
        <details
          open={expanded || !!unfolded[epic.name]}
          ontoggle={(e) => !expanded && (unfolded[epic.name] = e.currentTarget.open)}
        >
          <summary class="text-muted-foreground touch:py-2.5 text-sm">{epic.tickets.length} tickets</summary>
          <ul class="mt-2 grid gap-1.5">
            {#each epic.tickets as ticket (ticket.id)}
              <!-- Only a member line can be dragged or removed: a follow-up has none
                   to move, and its card names the member that brings it in. -->
              <TicketCard
                {ticket}
                {onopen}
                draggable={ticket.direct}
                ondragstart={ticket.direct ? (e) => startTicketDrag(e, ticket.id, epic.name) : undefined}
                onremove={ticket.direct ? () => onremove(epic.name, ticket.id) : undefined}
                removeLabel={`Take ${ticket.handle} out of ${epic.title}`}
              />
            {/each}
          </ul>
        </details>
      </Card.Content></Card.Root>
    </DropTarget>
  {/each}
</section>

<Dialog.Root bind:open={isAsking}>
  {#if asking}
    {@const { question, yes, write } = asking}
    <Dialog.Content showCloseButton={false}>
      <Dialog.Title class="leading-normal font-normal">{question}</Dialog.Title>
      <Dialog.Footer>
        <Button variant="outline" onclick={() => (isAsking = false)}>Cancel</Button>
        <!-- Once: the button can still be pressed while the dialog fades out. -->
        <Button onclick={() => { if (!isAsking) return; isAsking = false; write(); }}>{yes}</Button>
      </Dialog.Footer>
    </Dialog.Content>
  {/if}
</Dialog.Root>
