<script lang="ts">
  import {
    NoteItem, PLACE_LABELS, blockers, commitsLabel, firstBlocker, placeOf,
    type FullTicket, type Item,
  } from '@/entities/ticket';
  import { LaneBadge } from '@/entities/lane';
  import { age, dateTime, renderMarkdown } from '@/shared/lib';
  import { gapsOf } from '@/shared/lib/gaps';
  import { panelKey } from '@/shared/lib/keys';

  let { ticket, id, loading, notFound, error, parking = false, onopen, onstep }: {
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

  // Another ticket starts folded and uncopied.
  $effect(() => {
    void id;
    allNotes = false;
    copied = false;
  });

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
  const goalShown = $derived(!!ticket && declared('goal', ticket.goal));

  const when = $derived(
    ticket?.created_at
      ? `${dateTime(ticket.created_at)} · ${age(ticket.created_at)} old` +
          (ticket.updated_at && Date.parse(ticket.updated_at) - Date.parse(ticket.created_at) > 60_000
            ? `, touched ${age(ticket.updated_at)} ago`
            : '')
      : '',
  );

  const MARK: Record<string, string> = { todo: ' ', doing: '~', done: 'x', superseded: '-' };
  const mark = (it: Item) => MARK[it.state] ?? ' ';
  const progress = (items: Item[]) => `${items.filter((i) => i.state === 'done').length}/${items.length}`;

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

{#snippet checks(title: string, items: Item[] | null)}
  {#if items && items.length > 0}
    <section>
      <h3>{title} <small>{progress(items)}</small></h3>
      <ul class="checks">
        {#each items as it (it.n)}
          <li class={it.state}>
            <span class="mark" aria-label={it.state}>[{mark(it)}]</span>
            <span class="text">{it.text}</span>
            {#if it.proof}<span class="proof">proof: {it.proof}</span>{/if}
          </li>
        {/each}
      </ul>
    </section>
  {/if}
{/snippet}

{#if ticket}
  <article aria-labelledby="ticket-title">
    <h2 id="ticket-title">{ticket.title}</h2>
    {#if ticket['behind-ref']}<p class="flag">The file in this checkout is older than the ref; this is the ref.</p>{/if}
    {#if ticket.rejected?.kind}
      <p class="flag err">Rejected: {ticket.rejected.kind}{ticket.rejected.why ? ` - ${ticket.rejected.why}` : ''}</p>
    {/if}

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
        {#if place !== 'board'}<span class="muted">{PLACE_LABELS[place]}</span>{/if}
      </dd>
      {#if ticket.assignee}<dt>assignee</dt><dd>{ticket.assignee}</dd>{/if}
      {#if ticket.creator}<dt>creator</dt><dd>{ticket.creator}</dd>{/if}
      {#if when}<dt>when</dt><dd>{when}</dd>{/if}
      {#if ticket.executed_by}<dt>executed-by</dt><dd>{ticket.executed_by}</dd>{/if}
      {#if ticket.model_tier}<dt>tier</dt><dd>{ticket.model_tier}</dd>{/if}
      {#if ticket.mode}<dt>mode</dt><dd>{ticket.mode}</dd>{/if}
      {#if ticket.tags?.length}<dt>tags</dt><dd>{ticket.tags.join(' ')}</dd>{/if}
    </dl>

    {#if goalShown}
      <section>
        <h3>Goal</h3>
        {#if ticket.goal.trim()}<p class="text">{ticket.goal}</p>{:else}<p class="muted">owed by {owed('goal')}</p>{/if}
      </section>
    {/if}
    {#if ticket.context.trim()}<section><h3>Context</h3><p class="text">{ticket.context}</p></section>{/if}
    {#if !ticket.dod_items?.length && ticket.definition_of_done.trim()}
      <section><h3>Done when</h3><p class="text">{ticket.definition_of_done}</p></section>
    {/if}
    {#if blocked.length > 0}
      <section>
        <h3>Blocked by</h3>
        <p class="refs">
          {#each blocked as b, i (i)}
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
      {#if p?.links.follows?.some((l) => l.id === ticket.follows)}
        <button class="ref" onclick={() => onopen(ticket.follows)}>{ticket.follows.slice(-6)}</button>
      {:else}<span class="ref plain">{ticket.follows.slice(-6)}</span>{/if}
    </p></section>{/if}
    {#if ticket.blocked_reason.trim() && parking}
      <section><h3>Waiting on</h3><p class="text">{ticket.blocked_reason}</p></section>
    {/if}
    {#if ticket.question.trim()}<section><h3>Question</h3><p class="text">{ticket.question}</p></section>{/if}

    {#if outcome.length > 0}
      <section>
        <h3>Outcome</h3>
        <dl class="meta">
          {#each outcome as [label, field, value] (field)}
            <dt>{label}</dt>
            <dd>
              {#if value.trim()}
                {#if src(field)}<span class="muted">({src(field)})</span>{/if}
                <span class="text">{value}</span>
              {:else}<span class="muted">owed by {owed(field)}</span>{/if}
            </dd>
          {/each}
        </dl>
      </section>
    {/if}

    {#if showReview}
      <section>
        <h3>Review</h3>
        <dl class="meta">
          {#each reviewRows.slice(0, 1) as [label, field, value] (field)}
            <dt>{label}</dt>
            <dd>{#if value.trim()}<span class="text">{value}</span>{:else}<span class="muted">owed by {owed(field)}</span>{/if}</dd>
          {/each}
          {#if gaps.length > 0 || owed('review-gaps')}
            <dt>gaps</dt>
            <dd>
              {#each gaps as g, i (i)}
                <p class="gap {g.cls}">
                  {#if g.cls}<span class="tag">{g.cls}</span>{/if}<span class="text">{g.text}</span>
                </p>
              {:else}
                <span class="muted">owed by {owed('review-gaps')}</span>
              {/each}
            </dd>
          {/if}
          {#each reviewRows.slice(1) as [label, field, value] (field)}
            <dt>{label}</dt>
            <dd>{#if value.trim()}<span class="text">{value}</span>{:else}<span class="muted">owed by {owed(field)}</span>{/if}</dd>
          {/each}
        </dl>
      </section>
    {/if}

    {#if p && p.lane_fields.length > 0}
      <section>
        <h3>Lane fields</h3>
        <dl class="meta">
          {#each p.lane_fields as f (f.field)}
            <dt>{f.field}</dt>
            <dd>
              {#if f.value.trim()}
                {#if src(f.field)}<span class="muted">({src(f.field)})</span>{/if}
                <span class="text">{f.value}</span>
              {:else}<span class="muted">owed by {owed(f.field)}</span>{/if}
            </dd>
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

    {@render checks('Plan', ticket.plan_items)}
    {@render checks('Done when', ticket.dod_items)}
    {@render checks('After done', ticket.after_done_items)}

    {#if rest}<section><h3>Body</h3><div class="md">{@html rest}</div></section>{/if}

    {#if notes.length > 0}
      <section>
        <h3>Notes <small>{notes.length}</small></h3>
        {#if hiddenNotes > 0}
          <button class="more" onclick={() => (allNotes = true)}>Show all {notes.length} notes ({hiddenNotes} older)</button>
        {/if}
        <ol>
          {#each shown as note, i (hiddenNotes + i)}
            <NoteItem {note} />
          {/each}
        </ol>
      </section>
    {/if}

    <section bind:this={links} id="links">
      <h3>Links</h3>
      {#if linkGroups.length === 0}
        <p class="muted">Nothing is linked to this ticket.</p>
      {/if}
      {#each linkGroups as [kind, list] (kind)}
        <h4>{kind}</h4>
        <ul class="links">
          {#each list as l (l.id + ':' + l.depth)}
            <li style:padding-left="{l.depth * 1}rem">
              <button class="ref" onclick={() => onopen(l.id)}>{l.handle}</button>
              <span class="ltitle">{l.title}</span>
              <span class="muted">{l.lane}{l.place !== 'board' ? ` · ${PLACE_LABELS[l.place]}` : ''}{l.done ? ' · done' : ''}</span>
            </li>
          {/each}
        </ul>
      {/each}
    </section>
  </article>
{:else if loading}
  <p class="muted pad">Loading…</p>
{:else if notFound}
  <p class="pad">Ticket {id} was not found.</p>
  <p class="muted pad">It is on no board, ref, logbook or archive of this repository.</p>
{:else if error}
  <p class="pad">The ticket could not be opened.</p>
  <p class="muted pad">{error}</p>
{/if}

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
  .checks { list-style: none; margin: 0; padding: 0; display: grid; gap: 0.3rem; }
  .checks li { display: grid; grid-template-columns: max-content minmax(0, 1fr); gap: 0 0.5rem; }
  .checks .mark { font-family: var(--mono); font-size: 0.85rem; color: var(--muted); }
  .checks .done .mark { color: var(--accent); }
  .checks .doing .mark { color: var(--waiting); }
  .checks .text { overflow-wrap: anywhere; }
  .checks .proof { grid-column: 2; font-size: 0.8rem; color: var(--muted); overflow-wrap: anywhere; }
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
