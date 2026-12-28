<script lang="ts">
  import { untrack } from 'svelte';
  import { EpicProgress, nameBeside, type Epic } from '@/entities/epic';
  import { TicketCard } from '@/entities/ticket';
  import { DropTarget, startTicketDrag } from '@/features/assign-to-epic';
  import { addQuestion, closeQuestion, visible } from '@/features/close-epic';
  import { EditEpicForm, type EpicEdit } from '@/features/edit-epic';
  import { renderMarkdown } from '@/shared/lib';
  import { readSetting, writeSetting } from '@/shared/lib/theme';

  let { repo, epics, expanded = false, onassign, onremove, onclose, onreopen, onedit, onopen }: {
    // What is unfolded is remembered for each repository on its own.
    repo: string;
    // hidden counts the tickets of an epic the filter keeps out of the list,
    // elsewhere those on another board than the one shown.
    epics: (Epic & { hidden: number; elsewhere: number })[];
    // Open every epic's ticket list: a filter's matches must not hide folded.
    // Unset again, each epic is back as the person left it. Nothing folds meanwhile.
    expanded?: boolean;
    // from is the epic the ticket was dragged out of, empty from the left.
    // force is set only after the person confirmed a drop into a closed epic.
    onassign: (epic: string, id: string, from: string, force: boolean) => void;
    // force is set only after the person confirmed closing with unfinished tickets.
    onclose: (epic: string, force: boolean) => void;
    onreopen: (epic: string) => void;
    // Takes a member out of the epic: the x button, a tap with no drag.
    onremove: (epic: string, id: string) => void;
    // Resolves when the edit is written; throws with the server's message.
    onedit: (name: string, edit: EpicEdit) => Promise<void>;
    onopen: (id: string) => void;
  } = $props();

  // The epics the person unfolded, by name: any other one, a new one too, is
  // folded. The page is keyed on the repo, so the key is read once.
  const key = untrack(() => `jaira-epics-open:${repo}`);
  let unfolded = $state.raw(stored());
  function stored(): string[] {
    try {
      const v: unknown = JSON.parse(readSetting(key) ?? '[]');
      return Array.isArray(v) ? v.filter((n) => typeof n === 'string') : [];
    } catch {
      return [];
    }
  }
  function remember(names: string[], open: boolean) {
    const rest = unfolded.filter((n) => !names.includes(n));
    unfolded = open ? [...rest, ...names] : rest;
    writeSetting(key, JSON.stringify(unfolded));
  }
  // The one epic whose editor is open, by name.
  let editing = $state('');
  // Closed epics are finished features: hidden unless the person asks.
  let showClosed = $state(false);
  const closedCount = $derived(epics.filter((e) => e.closed).length);
  const listed = $derived(visible(epics, showClosed));
  // The shown epics that have a list to fold, and whether any of them is open.
  const foldable = $derived(listed.filter((e) => e.tickets.length > 0).map((e) => e.name));
  const anyOpen = $derived(expanded || foldable.some((n) => unfolded.includes(n)));

  // A question answered no writes nothing; answered yes, the write goes with
  // force, past the refusal the question stood for.
  function drop(epic: Epic, id: string, from: string) {
    if (from === epic.name) return;
    const q = addQuestion(epic);
    if (q && !confirm(q)) return;
    onassign(epic.name, id, from, q !== null);
  }

  function close(epic: Epic) {
    const q = closeQuestion(epic);
    if (q && !confirm(q)) return;
    onclose(epic.name, q !== null);
  }
</script>

<section>
  <div class="head">
    <h2>Epics</h2>
    <span class="count">{listed.length}</span>
    <span class="grow"></span>
    {#if foldable.length > 0}
      <button class="btn ghost sm" disabled={expanded} onclick={() => remember(foldable, !anyOpen)}>{anyOpen ? 'Collapse all' : 'Expand all'}</button>
    {/if}
    {#if closedCount > 0}
      <button class="btn ghost sm" aria-pressed={showClosed} onclick={() => (showClosed = !showClosed)}>{showClosed ? 'Hide closed' : `Show closed (${closedCount})`}</button>
    {/if}
  </div>
  {#if listed.length === 0}
    <p class="drophint">{closedCount > 0 ? 'No open epics.' : 'No epics yet.'}</p>
  {/if}
  {#each listed as epic (epic.name)}
    <DropTarget ondropticket={(t) => drop(epic, t.id, t.from)}>
      <article class:closed={epic.closed} data-epic={epic.name}>
        <header>
          <div class="names">
            <h3 title={epic.title}>{epic.title}</h3>
            {#if nameBeside(epic)}<small class="name" title="the name to type into 'jaira epic …'">{nameBeside(epic)}</small>{/if}
          </div>
          {#if epic.closed}<span class="badge">Closed</span>{/if}
          {#if editing !== epic.name}
            <button class="btn ghost sm" onclick={() => (editing = epic.name)}>Edit</button>
            {#if epic.closed}
              <button class="btn ghost sm" onclick={() => onreopen(epic.name)}>Reopen</button>
            {:else}
              <button class="btn ghost sm" onclick={() => close(epic)}>Close</button>
            {/if}
          {/if}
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
          {#if epic.description}<p class="desc">{epic.description}</p>{/if}
          {#if epic.external?.length}
            <p class="keys">
              {#each epic.external as x (x.key)}
                <!-- link is set by the server only for an http(s) url. -->
                {#if x.link}<a class="badge" href={x.link} target="_blank" rel="noopener noreferrer">{x.key}</a>{:else}<span class="badge" title={x.url}>{x.key}</span>{/if}
              {/each}
            </p>
          {/if}
          {#if epic.text}
            <!-- Folded by default: the description line says what it is, the text says it at length. -->
            <details class="text">
              <summary>Text</summary>
              <!-- renderMarkdown escapes raw HTML and sanitises what is left. -->
              <div class="md">{@html renderMarkdown(epic.text)}</div>
            </details>
          {/if}
        {/if}
        <EpicProgress done={epic.done} signoff={epic.signoff} total={epic.total} />
        {#if epic.tickets.length === 0}
          <p class="drophint">
            {#if epic.hidden > 0}No ticket of this epic matches the filter.{:else if epic.elsewhere > 0}No ticket of this epic is on this board.{:else if epic.closed}No tickets.{:else}No tickets yet. Your teamlead proposes them.{/if}
          </p>
        {:else}
          <!-- toggle also fires when the page opens or closes the list itself: the
               list then agrees with what is remembered, and nothing is written. -->
          <details
            class="members"
            open={expanded || unfolded.includes(epic.name)}
            ontoggle={(e) => !expanded && e.currentTarget.open !== unfolded.includes(epic.name) && remember([epic.name], e.currentTarget.open)}
          >
            <summary onclick={(e) => expanded && e.preventDefault()}>{epic.tickets.length} {epic.tickets.length === 1 ? 'ticket' : 'tickets'}</summary>
            <ul>
              {#each epic.tickets as ticket (ticket.id)}
                <!-- Only a member line can be dragged or removed: a follow-up has none
                     to move, and its row names the member that brings it in. -->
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
        {/if}
      </article>
    </DropTarget>
  {/each}
</section>

<style>
  section { display: grid; grid-template-columns: minmax(0, 1fr); gap: 16px; align-content: start; min-width: 0; }
  .head { display: flex; align-items: center; gap: 8px; height: 32px; }
  h2 { margin: 0; }
  .count { font-size: 12px; color: var(--text2); font-variant-numeric: tabular-nums; }
  .grow { flex: 1; }
  article { display: grid; grid-template-columns: minmax(0, 1fr); gap: 8px; padding: 16px; border-radius: var(--r-box); background: var(--surface); box-shadow: 0 0 0 1px var(--line); }
  header { display: flex; align-items: center; flex-wrap: wrap; gap: 4px 8px; }
  .names { flex: 1 1 12rem; display: flex; align-items: baseline; gap: 8px; min-width: 0; }
  h3 { margin: 0; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .desc { margin: 0; color: var(--text2); white-space: pre-line; overflow-wrap: anywhere; }
  .keys { display: flex; flex-wrap: wrap; gap: 6px; margin: 0; }
  ul { display: grid; grid-template-columns: minmax(0, 1fr); gap: 8px; padding: 0; margin: 8px 0 0; }
  .md { margin-top: 0.3rem; overflow-wrap: anywhere; }
  .md :global(:is(h1, h2, h3)) { font-size: 0.95rem; margin: 0.6rem 0 0.3rem; }
  .md :global(p) { margin: 0.3rem 0; }
  .closed { opacity: 0.7; }
  summary { cursor: pointer; color: var(--text2); font-size: 12px; }
  small { color: var(--text2); }
  /* What a person types has to be readable whole, without a tooltip. */
  .name { flex: 0 1 auto; max-width: 50%; min-width: 0; overflow-wrap: anywhere; font-family: var(--mono); font-size: 12px; }
  /* The short name is what a person types: on a phone it goes under a long title. */
  @media (max-width: 759px) { .names { flex-wrap: wrap; row-gap: 0; } .names .name { max-width: 100%; } }
  @media (forced-colors: active) { article { outline: 1px solid transparent; } }
</style>
