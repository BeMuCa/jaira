<script lang="ts">
  import { NoteItem, type FullTicket } from '@/entities/ticket';
  import { NewText, send, takes } from '@/features/edit-ticket';

  let { repo, ticket }: { repo: string; ticket: FullTicket } = $props();

  // A ticket worked over many rounds carries dozens of notes; the newest say
  // where it stands, so the older ones fold away until asked for.
  const SHOWN = 5;
  let all = $state(false);
  const notes = $derived(ticket.panel.notes);
  const hidden = $derived(all ? 0 : Math.max(0, notes.length - SHOWN));
</script>

{#if hidden > 0}
  <button class="btn sm" onclick={() => (all = true)}>Show all {notes.length} notes ({hidden} older)</button>
{/if}
<ol>
  {#each notes.slice(hidden) as note}
    <NoteItem {note} />
  {:else}
    <li class="muted">No notes yet.</li>
  {/each}
</ol>
{#if takes(ticket, 'note')}
  <NewText {repo} id={ticket.id} name="note" label="New note" placeholder="add a note (Ctrl+Enter)" button="Add note" multiline
    send={(r, i, text) => send(r, i, 'POST', '/notes', { text })} />
{/if}

<style>
  ol { padding: 0; margin: 0; list-style: none; }
  .muted { color: var(--text2); }
  button { align-self: flex-start; }
</style>
