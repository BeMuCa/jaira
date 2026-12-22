<script lang="ts">
  import {
    NoteItem, placeLabel, blockers, linkFor, commitsLabel, firstBlocker, handleOf, placeOf,
    type FullTicket,
  } from '@/entities/ticket';
  import type { BoardData } from '@/entities/board';
  import {
    Actions, Checklist, NewText, Pickers, SavedText, Unsaved, send, draftOf, draftsOf, noticeOf, unqueuedOf, dismissUnqueued,
    keyOf, itemsOf, shownInRow, readOnly, takes, type Draft, type FieldName, type Section,
  } from '@/features/edit-ticket';
  import { LaneBadge } from '@/entities/lane';
  import { age, dateTime, renderMarkdown } from '@/shared/lib';
  import { gapsOf } from '@/shared/lib/gaps';
  import { panelKey } from '@/shared/lib/keys';

  let { ticket, id, loading, notFound, error, parking = false, repo, data, onopen, onstep, onclose }: {
    repo: string;
    // The board on screen: its tags and milestones are the pickers' rows.
    data: BoardData | null;
    onclose: () => void;
    ticket: FullTicket | null;
    id: string;
    loading: boolean;
    notFound: boolean;
    error: string;
    // The ticket's lane parks work: its reason for waiting is current.
    parking?: boolean;
    // Open another ticket in the panel (a blocker, a link).
    onopen: (id: string) => void;
    // j and k: the next or previous ticket of this one's lane.
    onstep: (dir: 1 | -1) => void;
  } = $props();

  // A ticket worked over many rounds carries dozens of notes; the newest say
  // where it stands, so the older ones fold away until asked for.
  const SHOWN = 5;
  let allNotes = $state(false);
  let copied = $state(false);
  let links: HTMLElement | undefined = $state();

  let editBody = $state(false);

  // Another ticket starts folded, uncopied and with its body closed.
  $effect(() => {
    void id;
    allNotes = false;
    copied = false;
    editBody = false;
  });

  const unsaved = $derived(draftsOf(repo, ticket?.id ?? id));
  const locked = $derived(ticket ? readOnly(ticket) : '');
  const edit = $derived(!!ticket && takes(ticket, 'fields'));
  const draftFor = (name: FieldName) => (ticket ? draftOf(repo, ticket.id, keyOf({ kind: 'field', name })) : undefined);
  // Read only, an empty field is not shown, unless something was typed into it.
  const offered = (name: FieldName, value: string) => edit || !!value.trim() || !!draftFor(name);
  const bodyOpen = $derived(editBody || !!draftFor('body'));
  const MODES: [string, string][] = [['', 'autonomous'], ['conversational', 'conversational']];

  // What was typed and has no box on this screen.
  const homeless = $derived(
    !ticket
      ? unsaved
      : unsaved.filter((d: Draft) => {
          const s = d.slot;
          if (s.kind === 'item') return !shownInRow(unsaved, itemsOf(ticket, s.section), d);
          if (s.kind !== 'new') return false;
          if (s.name === 'note') return !takes(ticket, 'note');
          if (s.name === 'reject') return !takes(ticket, 'reject');
          if (s.name.startsWith('item/')) return !takes(ticket, 'add-item');
          return !takes(ticket, 'follow-up');
        }),
  );

  const p = $derived(ticket?.panel);
  const place = $derived(ticket ? placeOf(ticket) : 'board');
  const notes = $derived(p?.notes ?? []);
  const hiddenNotes = $derived(allNotes ? 0 : Math.max(0, notes.length - SHOWN));
  const shown = $derived(notes.slice(hiddenNotes));
  const rest = $derived(p?.rest.trim() ? renderMarkdown(p.rest) : '');
  const gaps = $derived(ticket ? gapsOf(ticket.review.gaps) : []);
  const owed = (field: string) => p?.owed[field] ?? '';
  const src = (field: string) => (p?.sources[field] ?? []).join('/');
  const blocked = $derived(ticket ? blockers(ticket) : []);
  const followed = $derived(ticket ? linkFor(p?.links.follows, ticket.follows) : undefined);
  const linkGroups = $derived(Object.entries(p?.links ?? {}).filter(([, l]) => l.length > 0));

  // A declared field is shown when it has a value, or when a lane still owes it.
  const declared = (field: string, value: string) => !!value.trim() || !!owed(field);
  const outcome = $derived(
    ticket
      ? [
          ['what', 'outcome-what', ticket.outcome.what],
          ['why', 'outcome-why', ticket.outcome.why],
          ['resolves', 'outcome-resolves', ticket.outcome.resolves],
        ].filter(([, f, v]) => declared(f, v))
      : [],
  );
  const reviewRows = $derived(
    ticket
      ? [
          ['summary', 'review-summary', ticket.review.summary],
          ['verdict', 'review-verdict', ticket.review.verdict],
          ['check', 'review-check', ticket.review.check],
        ].filter(([, f, v]) => declared(f, v))
      : [],
  );
  const showReview = $derived(reviewRows.length > 0 || gaps.length > 0 || !!owed('review-gaps'));

  const when = $derived(
    ticket?.created_at
      ? `${dateTime(ticket.created_at)} · ${age(ticket.created_at)} old` +
          (ticket.updated_at && Date.parse(ticket.updated_at) - Date.parse(ticket.created_at) > 60_000
            ? `, touched ${age(ticket.updated_at)} ago`
            : '')
      : '',
  );

  async function copy() {
    if (!ticket) return;
    try {
      await navigator.clipboard.writeText(ticket.id);
      copied = true;
      setTimeout(() => (copied = false), 1500);
    } catch {
      copied = false; // no clipboard on a plain-http page: the id stays selectable
    }
  }

  function key(e: KeyboardEvent) {
    const k = panelKey(e);
    if (!k || !ticket) return;
    e.preventDefault();
    if (k === 'y') void copy();
    else if (k === 'j') onstep(1);
    else if (k === 'k') onstep(-1);
    else if (k === 'b') {
      const b = firstBlocker(ticket);
      if (b) onopen(b);
    } else links?.scrollIntoView({ block: 'start' });
  }
</script>

<svelte:window onkeydown={key} />

<!-- A field's value, or who still owes it; `from` adds the lanes that declare it. -->
{#snippet val(field: string, value: string, from: boolean)}
  {#if value.trim()}
    {#if from && src(field)}<span class="muted">({src(field)})</span>{/if}
    <span class="text">{value}</span>
  {:else}<span class="muted">owed by {owed(field)}</span>{/if}
{/snippet}

{#snippet field(name: FieldName, label: string, value: string, multiline: boolean, placeholder: string)}
  <SavedText {repo} id={ticket!.id} target={{ kind: 'field', name }} {value} {label} {multiline} {placeholder} readonly={!edit} />
{/snippet}

{#snippet checks(section: Section, title: string)}
  <Checklist {repo} id={ticket!.id} {section} {title} items={itemsOf(ticket!, section)}
    edit={takes(ticket!, 'items')} add={takes(ticket!, 'add-item')} drafts={unsaved} />
{/snippet}

{#if ticket}
  {#key `${repo}/${ticket.id}`}
  <article aria-label={ticket.title}>
    <h2>
      <SavedText {repo} id={ticket.id} target={{ kind: 'field', name: 'title' }} value={ticket.title} label="Title"
        multiline oneLine big emptyReverts readonly={!edit} />
    </h2>
    {#if locked}<p class="flag">{locked}</p>{/if}
    {#if noticeOf(repo, ticket.id)}<p class="flag err" role="status">{noticeOf(repo, ticket.id)}</p>{/if}
    {#each unqueuedOf(repo, ticket.id) as [milestone, message]}
      <div class="flag err" role="status">
        {message} <button class="more" onclick={() => dismissUnqueued(repo, ticket!.id, milestone)}>Dismiss</button>
      </div>
    {/each}
    {#if ticket.rejected?.kind}
      <p class="flag err">Rejected: {ticket.rejected.kind}{ticket.rejected.why ? ` - ${ticket.rejected.why}` : ''}</p>
    {/if}
    <Unsaved list={homeless} />

    <dl class="meta">
      <dt>id</dt>
      <dd>
        <button class="id" onclick={copy} title="Copy the id (y)">{ticket.id}</button>
        {#if copied}<span class="ok">copied</span>{/if}
      </dd>
      <dt>lane</dt>
      <dd>
        <LaneBadge lane={place === 'logbook' ? 'archive' : ticket.status} />
        {#if p?.waiting === 'answer'}<span class="wait answer">▲ waiting on your answer</span>{/if}
        {#if p?.waiting === 'sign-off'}<span class="wait signoff">◆ waiting on your sign-off</span>{/if}
        {#if place !== 'board'}<span class="muted">{placeLabel(place)}</span>{/if}
      </dd>
      {#if offered('assignee', ticket.assignee)}<dt>assignee</dt><dd>{@render field('assignee', 'Assignee', ticket.assignee, false, 'nobody')}</dd>{/if}
      {#if ticket.creator}<dt>creator</dt><dd>{ticket.creator}</dd>{/if}
      {#if when}<dt>when</dt><dd>{when}</dd>{/if}
      {#if ticket.executed_by}<dt>executed-by</dt><dd>{ticket.executed_by}</dd>{/if}
      {#if offered('tier', ticket.model_tier)}<dt>tier</dt><dd>{@render field('tier', 'Tier', ticket.model_tier, false, 'not set')}</dd>{/if}
      {#if offered('mode', ticket.mode)}
        <dt>mode</dt>
        <dd>
          <SavedText {repo} id={ticket.id} target={{ kind: 'field', name: 'mode' }} value={ticket.mode} label="Mode" options={MODES} readonly={!edit} />
        </dd>
      {/if}
      {#if data}<Pickers {repo} {ticket} {data} />{/if}
    </dl>

    {#if offered('goal', ticket.goal) || owed('goal')}
      <section>
        <h3>Goal</h3>
        {@render field('goal', 'Goal', ticket.goal, true, owed('goal') ? `owed by ${owed('goal')}` : 'no goal yet')}
      </section>
    {/if}
    {#if offered('context', ticket.context)}
      <section><h3>Context</h3>{@render field('context', 'Context', ticket.context, true, 'why this ticket exists')}</section>
    {/if}
    {#if !ticket.dod_items?.length && ticket.definition_of_done.trim()}
      <section><h3>Done when</h3><p class="text">{ticket.definition_of_done}</p></section>
    {/if}
    {#if blocked.length > 0}
      <section>
        <h3>Blocked by</h3>
        <p class="refs">
          {#each blocked as b}
            {#if b.id}
              <button class="ref" onclick={() => onopen(b.id!)}>{b.text}</button>
            {:else}
              <span class="ref plain">{b.text}</span>
            {/if}
          {/each}
        </p>
      </section>
    {/if}
    {#if ticket.follows}<section><h3>Follows</h3><p class="refs">
      {#if followed}
        <button class="ref" onclick={() => onopen(followed.id)}>{handleOf(followed.id)}</button>
      {:else}<span class="ref plain">{handleOf(ticket.follows)}</span>{/if}
    </p></section>{/if}
    {#if edit || (parking && ticket.blocked_reason.trim()) || draftFor('waiting_on')}
      <section><h3>Waiting on</h3>{@render field('waiting_on', 'Waiting on', ticket.blocked_reason, true, 'nothing')}</section>
    {/if}
    {#if offered('question', ticket.question)}
      <section><h3>Question</h3>{@render field('question', 'Question', ticket.question, true, 'no open question')}</section>
    {/if}

    {#if outcome.length > 0}
      <section>
        <h3>Outcome</h3>
        <dl class="meta">
          {#each outcome as [label, field, value]}
            <dt>{label}</dt>
            <dd>{@render val(field, value, true)}</dd>
          {/each}
        </dl>
      </section>
    {/if}

    {#if showReview}
      <section>
        <h3>Review</h3>
        <dl class="meta">
          {#each reviewRows.slice(0, 1) as [label, field, value]}
            <dt>{label}</dt>
            <dd>{@render val(field, value, false)}</dd>
          {/each}
          {#if gaps.length > 0 || owed('review-gaps')}
            <dt>gaps</dt>
            <dd>
              {#each gaps as g}
                <p class="gap {g.cls}">
                  {#if g.cls}<span class="tag">{g.cls}</span>{/if}<span class="text">{g.text}</span>
                </p>
              {:else}
                <span class="muted">owed by {owed('review-gaps')}</span>
              {/each}
            </dd>
          {/if}
          {#each reviewRows.slice(1) as [label, field, value]}
            <dt>{label}</dt>
            <dd>{@render val(field, value, false)}</dd>
          {/each}
        </dl>
      </section>
    {/if}

    {#if p && p.lane_fields.length > 0}
      <section>
        <h3>Lane fields</h3>
        <dl class="meta">
          {#each p.lane_fields as f}
            <dt>{f.field}</dt>
            <dd>{@render val(f.field, f.value, true)}</dd>
          {/each}
        </dl>
      </section>
    {/if}

    {#if p && p.commits.shas.length > 0}
      <section>
        <h3>Commits {#if commitsLabel(p.commits.source)}<small>{commitsLabel(p.commits.source)}</small>{/if}</h3>
        {#if p.commits.stat}
          <pre class="stat">{p.commits.stat}</pre>
        {:else}
          <p class="shas">{p.commits.shas.join(' ')}</p>
        {/if}
      </section>
    {/if}

    {#if p && p.missing.length > 0}
      <p class="flag">Before this can start: {p.missing.join(', ')}</p>
    {/if}

    {@render checks('plan', 'Plan')}
    {@render checks('dod', 'Done when')}
    {@render checks('after-done', 'After done')}

    {#if rest || edit || bodyOpen}
      <section>
        <h3>Body</h3>
        {#if bodyOpen}
          {@render field('body', 'Body', ticket.body, true, '')}
          <button class="more" onclick={() => (editBody = false)} disabled={!!draftFor('body')}>Done</button>
        {:else}
          {#if rest}<div class="md">{@html rest}</div>{/if}
          {#if edit}<button class="more" onclick={() => (editBody = true)}>Edit body</button>{/if}
        {/if}
      </section>
    {/if}

    {#if notes.length > 0 || takes(ticket, 'note')}
      <section>
        <h3>Notes <small>{notes.length}</small></h3>
        {#if hiddenNotes > 0}
          <button class="more" onclick={() => (allNotes = true)}>Show all {notes.length} notes ({hiddenNotes} older)</button>
        {/if}
        <ol>
          {#each shown as note}
            <NoteItem {note} />
          {/each}
        </ol>
        {#if takes(ticket, 'note')}
          <NewText {repo} id={ticket.id} name="note" label="New note" placeholder="add a note (Ctrl+Enter)" button="Add note" multiline
            send={(r, i, text) => send(r, i, 'POST', '/notes', { text })} />
        {/if}
      </section>
    {/if}

    <Actions {repo} address={id} {ticket} {onopen} {onclose} />

    <section bind:this={links} id="links">
      <h3>Links</h3>
      {#if linkGroups.length === 0}
        <p class="muted">Nothing is linked to this ticket.</p>
      {/if}
      {#each linkGroups as [kind, list]}
        <h4>{kind}</h4>
        <ul class="links">
          {#each list as l}
            <li style:padding-left="{l.depth * 1}rem">
              <button class="ref" onclick={() => onopen(l.id)}>{l.handle}</button>
              <span class="ltitle">{l.title}</span>
              <span class="muted">{l.lane}{l.place !== 'board' ? ` · ${placeLabel(l.place)}` : ''}{l.done ? ' · done' : ''}</span>
            </li>
          {/each}
        </ul>
      {/each}
    </section>
  </article>
  {/key}
{:else if loading}
  <p class="muted pad">Loading…</p>
{:else if notFound}
  <p class="pad">Ticket {id} was not found.</p>
  <p class="muted pad">It is on no board, ref, logbook or archive of this repository.</p>
{:else if error}
  <p class="pad">The ticket could not be opened.</p>
  <p class="muted pad">{error}</p>
{/if}
{#if !ticket}<Unsaved list={homeless} />{/if}

<style>
  article { display: grid; grid-template-columns: minmax(0, 1fr); gap: 0.25rem; }
  h2 { margin: 0.25rem 0 0.75rem; font-size: 1.25rem; font-weight: 650; overflow-wrap: anywhere; }
  h3 { margin: 1.1rem 0 0.35rem; font-size: 0.8rem; font-weight: 650; color: var(--muted); text-transform: uppercase; letter-spacing: 0.03em; }
  h3 small { text-transform: none; letter-spacing: 0; font-weight: normal; margin-left: 0.35rem; }
  h4 { margin: 0.5rem 0 0.15rem; font-size: 0.8rem; font-weight: 600; }
  .pad { padding: 0.5rem 0; }
  .muted { color: var(--muted); }
  .ok { color: var(--accent); font-size: 0.85rem; margin-left: 0.4rem; }
  .text { white-space: pre-wrap; overflow-wrap: anywhere; margin: 0; }
  .meta { display: grid; grid-template-columns: max-content minmax(0, 1fr); gap: 0.35rem 1rem; margin: 0; }
  .meta dt { color: var(--muted); }
  .meta dd { margin: 0; min-width: 0; overflow-wrap: anywhere; display: flex; flex-wrap: wrap; align-items: baseline; gap: 0.1rem 0.5rem; }
  .id { font-family: var(--mono); font-size: 0.85rem; background: none; border: 0; padding: 0; color: inherit; overflow-wrap: anywhere; text-align: left; }
  .id:hover { color: var(--accent); }
  .wait { font-size: 0.85rem; }
  .wait.answer { color: var(--flag-answer); }
  .wait.signoff { color: var(--flag-signoff); }
  .flag { margin: 0.75rem 0 0; color: var(--waiting); font-size: 0.9rem; }
  .flag.err { color: var(--error); }
  .refs { margin: 0; display: flex; flex-wrap: wrap; gap: 0.4rem; }
  .ref { font-family: var(--mono); font-size: 0.85rem; padding: 0 0.35rem; border: 1px solid var(--line); border-radius: 4px; background: none; }
  button.ref { color: var(--accent); }
  button.ref:hover { background: var(--hover); }
  .ref.plain { color: var(--muted); }
  .gap { margin: 0 0 0.3rem; flex-basis: 100%; }
  .gap .tag { display: inline-block; margin-right: 0.5rem; padding: 0 0.35rem; font-size: 0.75rem; border: 1px solid currentColor; border-radius: 4px; }
  .gap.blocker .tag { color: var(--gap-blocker); }
  .gap.edge .tag { color: var(--gap-edge); }
  .gap.limit .tag { color: var(--gap-limit); }
  .gap.elsewhere .tag { color: var(--gap-elsewhere); }
  .stat, .shas { font-family: var(--mono); font-size: 0.78rem; margin: 0; overflow-x: auto; white-space: pre; }
  .shas { white-space: normal; overflow-wrap: anywhere; }
  .md { overflow-wrap: anywhere; }
  .md :global(pre) { overflow-x: auto; padding: 0.5rem; background: var(--well); border-radius: 4px; }
  .md :global(code) { font-family: var(--mono); font-size: 0.9em; }
  .md :global(h1), .md :global(h2), .md :global(h3), .md :global(h4) { font-size: 0.95rem; margin: 0.75rem 0 0.25rem; }
  ol { padding: 0; margin: 0; }
  .more { margin-bottom: 0.4rem; background: none; border: 1px solid var(--line); border-radius: 4px; padding: 0.2rem 0.6rem; }
  .links { list-style: none; margin: 0; padding: 0; display: grid; gap: 0.25rem; }
  .links li { display: flex; flex-wrap: wrap; gap: 0.1rem 0.5rem; align-items: baseline; }
  .ltitle { overflow-wrap: anywhere; }
</style>
