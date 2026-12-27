<script lang="ts">
  import { placeOf, type FullTicket } from '@/entities/ticket';
  import type { BoardData } from '@/entities/board';
  import {
    Checklist, Pickers, PhoneAssignee, SavedText, draftOf, itemsOf, keyOf, takes,
    type Draft, type FieldName, type Section,
  } from '@/features/edit-ticket';
  import { rows } from '@/features/filter-board';
  import { age, dateTime, renderMarkdown } from '@/shared/lib';
  import { isLocalHost } from '@/shared/lib/host';

  let { repo, project, ticket, data, parking, unsaved }: {
    repo: string;
    // The key of the board's main checkout; another than repo in a linked worktree.
    project: string;
    ticket: FullTicket;
    data: BoardData | null;
    // The ticket's lane parks work: its reason for waiting is current.
    parking: boolean;
    unsaved: Draft[];
  } = $props();

  let editBody = $state(false);
  const p = $derived(ticket.panel);
  const edit = $derived(takes(ticket, 'fields'));
  const draftFor = (name: FieldName) => draftOf(repo, ticket.id, keyOf({ kind: 'field', name }));
  // Read only, an empty field is not shown, unless something was typed into it.
  const offered = (name: FieldName, value: string) => edit || !!value.trim() || !!draftFor(name);
  const bodyOpen = $derived(editBody || !!draftFor('body'));
  const rest = $derived(p.rest.trim() ? renderMarkdown(p.rest) : '');
  const owed = (field: string) => p.owed[field] ?? '';
  // On its own, the assignee reaches a ticket on its ref too.
  const assigns = $derived(takes(ticket, 'assignee'));
  // The board's tickets only, not its logbook, and by the alphabet.
  const people = $derived(data ? rows({ ...data, logbook: [] }, 'user').map((r) => r.value).sort((a, b) => a.localeCompare(b)) : []);
  // Through --allow-host only what a phone signed is written.
  const remote = !isLocalHost();
  const MODES: [string, string][] = [['', 'autonomous'], ['conversational', 'conversational']];

  const when = $derived(
    ticket.created_at
      ? `${dateTime(ticket.created_at)} · ${age(ticket.created_at)} old` +
          (ticket.updated_at && Date.parse(ticket.updated_at) - Date.parse(ticket.created_at) > 60_000
            ? `, touched ${age(ticket.updated_at)} ago`
            : '')
      : '',
  );
</script>

{#snippet field(name: FieldName, label: string, value: string, multiline: boolean, placeholder: string)}
  <SavedText {repo} id={ticket.id} target={{ kind: 'field', name }} {value} {label} {multiline} {placeholder} readonly={!edit} />
{/snippet}

{#snippet checks(section: Section, title: string)}
  <Checklist {repo} id={ticket.id} {section} {title} items={itemsOf(ticket, section)}
    edit={takes(ticket, 'items')} add={takes(ticket, 'add-item')} drafts={unsaved} />
{/snippet}

{#if offered('goal', ticket.goal) || owed('goal')}
  <section>
    <h3>Goal</h3>
    {@render field('goal', 'Goal', ticket.goal, true, owed('goal') ? `owed by ${owed('goal')}` : 'no goal yet')}
  </section>
{/if}
{@render checks('plan', 'Plan')}
{#if !ticket.dod_items?.length && ticket.definition_of_done.trim()}
  <section><h3>Done when</h3><p class="text">{ticket.definition_of_done}</p></section>
{/if}
{@render checks('dod', 'Done when')}
{#if offered('context', ticket.context)}
  <section><h3>Context</h3>{@render field('context', 'Context', ticket.context, true, 'why this ticket exists')}</section>
{/if}
{#if rest || edit || bodyOpen}
  <section>
    <h3>Body</h3>
    {#if bodyOpen}
      {@render field('body', 'Body', ticket.body, true, '')}
      <button class="btn sm" onclick={() => (editBody = false)} disabled={!!draftFor('body')}>Done</button>
    {:else}
      {#if rest}<div class="md">{@html rest}</div>{/if}
      {#if edit}<button class="btn sm" onclick={() => (editBody = true)}>Edit body</button>{/if}
    {/if}
  </section>
{/if}
{@render checks('after-done', 'After done')}
{#if edit || (parking && ticket.blocked_reason.trim()) || draftFor('waiting_on')}
  <section><h3>Waiting on</h3>{@render field('waiting_on', 'Waiting on', ticket.blocked_reason, true, 'nothing')}</section>
{/if}
{#if offered('question', ticket.question)}
  <section><h3>Question</h3>{@render field('question', 'Question', ticket.question, true, 'no open question')}</section>
{/if}

<dl class="meta">
  {#if remote && assigns}
    <dt>assignee</dt><dd>{#key ticket.id}<PhoneAssignee {repo} {project} {ticket} names={people} />{/key}</dd>
  {:else if assigns || offered('assignee', ticket.assignee)}
    <dt>assignee</dt>
    <dd>
      <SavedText {repo} id={ticket.id} target={{ kind: 'field', name: 'assignee' }} value={ticket.assignee} label="Assignee" placeholder="nobody" suggest={people} readonly={!assigns} />
    </dd>
  {/if}
  {#if data}<Pickers {repo} {ticket} {data} />{/if}
  {#if offered('tier', ticket.model_tier)}<dt>tier</dt><dd>{@render field('tier', 'Tier', ticket.model_tier, false, 'not set')}</dd>{/if}
  {#if offered('mode', ticket.mode)}
    <dt>mode</dt>
    <dd>
      <SavedText {repo} id={ticket.id} target={{ kind: 'field', name: 'mode' }} value={ticket.mode} label="Mode" options={MODES} readonly={!edit} />
    </dd>
  {/if}
  {#if ticket.creator}<dt>creator</dt><dd>{ticket.creator}</dd>{/if}
  {#if ticket.updated_by}<dt>changed by</dt><dd>{ticket.updated_by}</dd>{/if}
  {#if when}<dt>when</dt><dd>{when}{placeOf(ticket) === 'logbook' ? ', filed away' : ''}</dd>{/if}
  <dt>id</dt><dd class="id">{ticket.id}</dd>
</dl>

<style>
  .text { white-space: pre-wrap; overflow-wrap: anywhere; margin: 0; }
  .meta { display: grid; grid-template-columns: 104px minmax(0, 1fr); gap: 8px 12px; margin: 0; align-items: center; }
  .meta :global(dt) { color: var(--text2); }
  .meta dd { margin: 0; min-width: 0; overflow-wrap: anywhere; display: flex; flex-wrap: wrap; align-items: baseline; gap: 0.1rem 0.5rem; }
  .id { font-family: var(--mono); font-size: 0.85rem; user-select: all; }
  .md { overflow-wrap: anywhere; margin-bottom: 0.4rem; }
  .md :global(pre) { overflow-x: auto; padding: 0.5rem; background: var(--body); border-radius: 4px; }
  .md :global(code) { font-family: var(--mono); font-size: 0.9em; }
  .md :global(h1), .md :global(h2), .md :global(h3), .md :global(h4) { font-size: 0.95rem; margin: 0.75rem 0 0.25rem; }
  h3 { margin: 0 0 0.35rem; }
</style>
