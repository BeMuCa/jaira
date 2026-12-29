<script lang="ts">
  import { untrack } from 'svelte';
  import { firstBlocker, workOf, type FullTicket } from '@/entities/ticket';
  import { ticketState, type BoardData, type BoardSession, type BoardTicket } from '@/entities/board';
  import {
    Ask, Decide, FollowUp, SavedText, TABS, Unqueued, Unsaved, accept, agentLane, confirms, draftsOf, firstTab, itemsOf, noticeOf,
    readOnly, refusalOf, showing, shownInRow, signsOff, asks, tabOf, takes, type Draft, type Tab,
  } from '@/features/edit-ticket';
  import { panelKey } from '@/shared/lib/keys';
  import Foot from './Foot.svelte';
  import Links from './Links.svelte';
  import Notes from './Notes.svelte';
  import Overview from './Overview.svelte';
  import Review from './Review.svelte';

  let { ticket, id, loading, notFound, error, repo, project, data, sessions, staleAfterMs, onopen, onstep, onclose, mkey }: {
    repo: string;
    project: string;
    // The board on screen: its tags and milestones are the pickers' rows.
    data: BoardData | null;
    sessions: BoardSession[];
    staleAfterMs: number;
    onclose: () => void;
    ticket: FullTicket | null;
    id: string;
    loading: boolean;
    notFound: boolean;
    error: string;
    // Open another ticket in the panel (a blocker, a link).
    onopen: (id: string) => void;
    // j and k: the next or previous ticket of this one's lane.
    onstep: (dir: 1 | -1) => void;
    // The page on screen handles m, so Move may name it.
    mkey: boolean;
  } = $props();

  let tab = $state<Tab>('overview');
  // The open dialog, with the lane, question and version shown when it opened.
  let asked = $state<{ kind: 'accept' | 'give-back' | 'reject' | 'delete'; from: string; question: string; version: string } | null>(null);
  let menu = $state(false);
  let list: HTMLElement | undefined = $state();

  // A failure of the ticket on screen is told here, of any other in a toast.
  $effect(() => (ticket ? showing(repo, ticket.id) : undefined));

  // Chosen once per opened ticket, so a live update never switches the tab.
  let chosenFor = '';
  $effect.pre(() => {
    const key = ticket ? `${repo}/${ticket.id}` : '';
    if (!key || key === chosenFor) return;
    chosenFor = key;
    untrack(() => {
      tab = firstTab(ticket!.panel.waiting);
      asked = null;
      menu = false;
    });
  });

  const unsaved = $derived(draftsOf(repo, ticket?.id ?? id));
  const locked = $derived(ticket ? readOnly(ticket) : '');
  const p = $derived(ticket?.panel);

  // What was typed and has no box on this screen.
  const homeless = $derived(
    !ticket
      ? unsaved
      : unsaved.filter((d: Draft) => {
          const s = d.slot;
          if (s.kind === 'item') return !shownInRow(unsaved, itemsOf(ticket, s.section), d);
          if (s.kind !== 'new') return false;
          if (s.name === 'note') return !takes(ticket, 'note');
          // Typed in a dialog: listed while that dialog is closed.
          if (s.name === 'reject' || s.name === 'give-back') return asked?.kind !== s.name;
          if (s.name === 'answer') return !asks(ticket);
          if (s.name.startsWith('item/')) return !takes(ticket, 'add-item');
          return !takes(ticket, 'follow-up');
        }),
  );

  // A tab says when it holds unsaved or refused text.
  const marked = $derived(new Set<string>([
    ...unsaved.map((d) => tabOf(d.slot)),
    ...(ticket && ['tags', 'milestones', 'epics', 'claim'].some((n) => refusalOf(repo, ticket.id, n)) ? ['overview'] : []),
  ]));
  const NAMES: Record<Tab, string> = { overview: 'Overview', review: 'Review', notes: 'Notes', links: 'Links' };
  const count = $derived<Partial<Record<Tab, number>>>(
    p
      ? {
          notes: p.notes.length,
          links: Object.values(p.links).reduce((n, l) => n + l.length, 0),
        }
      : {},
  );

  // The ticket's lane parks work: its reason for waiting is current. Looked up
  // in its own board's lanes, which the board on screen may not have.
  const lane = $derived(p?.lanes.find((l) => l.id === ticket?.status));
  const parking = $derived(lane?.kind === 'parking');
  const stop = $derived(parking ? (ticket?.blocked_reason.trim() ?? '') : '');
  let now = $state(Date.now());
  $effect(() => {
    const t = setInterval(() => (now = Date.now()), 30_000);
    return () => clearInterval(t);
  });
  // The card's line, by the card's rule: who is at work, and only where ticketState says work.
  const judged = $derived(ticket ? agentLane(ticket) : undefined);
  const agent = $derived(ticket && judged && ticketState(ticket as unknown as BoardTicket, judged, true) === 'work'
    ? workOf(sessions, staleAfterMs, now).get(ticket.id) : undefined);

  function tabs(e: KeyboardEvent) {
    const at = TABS.indexOf(tab);
    const to = e.key === 'ArrowRight' ? at + 1 : e.key === 'ArrowLeft' ? at - 1 : e.key === 'Home' ? 0 : e.key === 'End' ? TABS.length - 1 : null;
    if (to === null) return;
    e.preventDefault();
    tab = TABS[(to + TABS.length) % TABS.length];
    list?.querySelector<HTMLElement>(`#tab-${tab}`)?.focus();
  }

  // Open criteria are confirmed in the dialog; else Accept goes at once.
  const pressAccept = () => ticket && (confirms(ticket).length ? ask('accept') : void accept(repo, ticket));
  const ask = (kind: 'accept' | 'give-back' | 'reject' | 'delete') => ticket && (asked = { kind, from: ticket.status, question: ticket.question, version: ticket.version });

  // Where the person is after an await: `id` is the address, an id or a handle,
  // '' once the panel is closed. `ticket` may be gone by then.
  const stillOn = (at: string, of: string) => repo === at && !!id && of.endsWith(id.toUpperCase());

  function key(e: KeyboardEvent) {
    const k = panelKey(e);
    if (!k || !ticket || k === 'y') return;
    if (menu && (k === 'accept' || k === 'reject' || k === 'delete')) return;
    e.preventDefault();
    if (k === 'j') onstep(1);
    else if (k === 'k') onstep(-1);
    else if (k === 'b') {
      const b = firstBlocker(ticket);
      if (b) onopen(b);
    } else if (k === 'l') tab = 'links';
    else if (k === 'accept') {
      if (signsOff(ticket)) pressAccept();
    } else if (takes(ticket, k)) ask(k);
  }
</script>

<svelte:window onkeydown={key} />

{#if ticket}
  {#key `${repo}/${ticket.id}`}
  <article aria-label={ticket.title}>
    <div class="scroll">
      <h2>
        <SavedText {repo} id={ticket.id} target={{ kind: 'field', name: 'title' }} value={ticket.title} label="Title"
          multiline oneLine big emptyReverts readonly={!takes(ticket, 'fields')} />
      </h2>
      {#if locked}<p class="flag">{locked}</p>{/if}
      {#if noticeOf(repo, ticket.id)}<p class="flag err" role="status">{noticeOf(repo, ticket.id)}</p>{/if}
      <Unqueued {repo} id={ticket.id} />
      {#if ticket.short_path}
        <p class="flag">{ticket.short_path}: not checked: {ticket.not_checked?.join(', ')}{ticket.short_path_why ? ` - ${ticket.short_path_why}` : ''}</p>
      {/if}
      {#if ticket.rejected?.kind}
        <p class="flag err">Rejected: {ticket.rejected.kind}{ticket.rejected.why ? ` - ${ticket.rejected.why}` : ''}</p>
      {/if}
      <Decide {repo} {ticket} onaccept={pressAccept} ongiveback={() => ask('give-back')} />
      <!-- Where no box stands: an empty question, or a ticket that takes no move. -->
      {#if p?.waiting && !signsOff(ticket) && !asks(ticket)}<p class="flag">waiting on your {p.waiting}</p>{/if}
      {#if stop}<p class="stop"><span class="badge red">blocked</span> {stop}</p>{/if}
      {#if agent}
        <p class="working"><span class="dot" aria-hidden="true">●</span> {agent.model || 'An agent'}{agent.doing ? `: ${agent.doing}` : ' is working on this'}</p>
      {/if}
      {#if p && p.missing.length > 0}<p class="flag">Before this can start: {p.missing.join(', ')}</p>{/if}
      <Unsaved list={homeless} />
      <FollowUp {repo} {stillOn} {ticket} {onopen} />

      <!-- svelte-ignore a11y_no_static_element_interactions, a11y_interactive_supports_focus -->
      <div class="tabs" role="tablist" aria-label="Ticket sections" bind:this={list} onkeydown={tabs}>
        {#each TABS as t}
          <button role="tab" id="tab-{t}" aria-controls="panel-{t}" aria-selected={tab === t} tabindex={tab === t ? 0 : -1} onclick={() => (tab = t)}>
            {NAMES[t]}{#if count[t]}<span class="n">{count[t]}</span>{/if}
            {#if marked.has(t)}<span class="mark" aria-hidden="true">•</span><span class="sr">, unsaved text</span>{/if}
          </button>
        {/each}
      </div>
      <!-- All four stay mounted: a half-typed field and an open picker survive. -->
      <div class="tabpanel" role="tabpanel" id="panel-overview" aria-labelledby="tab-overview" hidden={tab !== 'overview'}>
        <Overview {repo} {project} {ticket} {data} {parking} {unsaved} />
      </div>
      <div class="tabpanel" role="tabpanel" id="panel-review" aria-labelledby="tab-review" hidden={tab !== 'review'}>
        <Review {ticket} />
      </div>
      <div class="tabpanel" role="tabpanel" id="panel-notes" aria-labelledby="tab-notes" hidden={tab !== 'notes'}>
        <Notes {repo} {ticket} />
      </div>
      <div class="tabpanel" role="tabpanel" id="panel-links" aria-labelledby="tab-links" hidden={tab !== 'links'}>
        <Links {ticket} {onopen} />
      </div>
    </div>
    <Foot {repo} {ticket} {data} {mkey} bind:open={menu} onask={ask} />
    {#key asked}
      {#if asked}
        <Ask {repo} {ticket} kind={asked.kind} from={asked.from} shown={asked.question} seen={asked} onclose={() => (asked = null)} ongone={(at, of) => stillOn(at, of) && onclose()} />
      {/if}
    {/key}
  </article>
  {/key}
{:else}
  <div class="scroll">
    {#if loading}
      <p class="muted">Loading…</p>
    {:else if notFound}
      <p>Ticket {id} was not found.</p>
      <p class="muted">It is on no board, ref, logbook or archive of this repository.</p>
    {:else if error}
      <p>The ticket could not be opened.</p>
      <p class="muted">{error}</p>
    {/if}
    <Unsaved list={homeless} />
  </div>
{/if}

<style>
  article { display: flex; flex-direction: column; flex: 1; min-height: 0; }
  .scroll { flex: 1; min-height: 0; min-width: 0; overflow-y: auto; padding: 0 20px 28px; display: flex; flex-direction: column; gap: 16px; }
  .scroll > :global(*) { flex: none; }
  h2 { margin: 0; font-size: 20px; font-weight: 600; line-height: 1.3; overflow-wrap: anywhere; }
  h2 :global(textarea) { max-height: 24vh !important; }
  p { margin: 0; }
  .muted { color: var(--text2); }
  .flag { color: var(--t-orange); font-size: 0.9rem; overflow-wrap: anywhere; }
  .flag.err { color: var(--err-t); }
  .stop { overflow-wrap: anywhere; max-height: 20vh; overflow: auto; }
  .working { color: var(--text2); overflow-wrap: anywhere; }
  .working .dot { color: var(--ok); }
  .tabs { display: flex; gap: 20px; border-bottom: 1px solid var(--line); position: sticky; top: 0; background: var(--surface); z-index: 3; }
  .tabs button { position: relative; display: inline-flex; align-items: center; gap: 4px; height: 36px; padding: 0; border: 0; background: none; color: var(--text2); font-weight: 500; }
  .tabs button[aria-selected='true'] { color: var(--text); }
  .tabs button[aria-selected='true']::after { content: ''; position: absolute; inset: auto 0 -1px; height: 2px; background: var(--accent); }
  .n { font-size: 12px; color: var(--text2); font-variant-numeric: tabular-nums; }
  .mark { color: var(--t-orange); }
  .sr { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); white-space: nowrap; }
  .tabpanel { display: flex; flex-direction: column; gap: 20px; min-width: 0; }
  .tabpanel[hidden] { display: none; }
  @media (max-width: 759px) {
    .scroll { padding: 0 16px 24px; }
    .tabs button { height: 44px; min-width: 44px; }
  }
  @media (forced-colors: active) { .tabs button[aria-selected='true']::after { background: Highlight; forced-color-adjust: none; } }
</style>
