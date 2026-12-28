<script lang="ts">
  // The box under the title: what a person has to decide about this ticket,
  // in view without scrolling. A sign-off is accepted or given back, a question
  // is answered. Long text scrolls inside the box.
  import type { FullTicket } from '@/entities/ticket';
  import { ANSWER, sendAnswer } from '../model/actions.svelte';
  import { answerLanes, startLane } from '../model/panel';
  import { asks, signsOff } from '../model/places';
  import { busyOf, draftOf, drafts, pickedLane, pickLane, refusalOf } from '../model/store.svelte';
  import { autogrow } from './autogrow';

  let { repo, ticket, onaccept, ongiveback }: { repo: string; ticket: FullTicket; onaccept: () => void; ongiveback: () => void } = $props();

  const p = $derived(ticket.panel);
  const signoff = $derived(signsOff(ticket));
  const question = $derived(asks(ticket));
  const lanes = $derived(answerLanes(p.lanes, ticket.status));
  const to = $derived(startLane(lanes, pickedLane(repo, ticket.id, 'answer', ticket.question)));
  const draft = $derived(draftOf(repo, ticket.id, ANSWER));
  const text = $derived(draft?.text ?? '');
  const sending = $derived(draft?.status === 'saving');
  const refused = $derived(refusalOf(repo, ticket.id, 'accept'));
  const accepts = $derived(p.lanes.find((l) => l.id === p.accept_to)?.name ?? p.accept_to);

  // The pressed button goes disabled: with the focus on the page, its keys would
  // act on the ticket while the answer is on its way. Read-only keeps the focus.
  let field = $state<HTMLTextAreaElement>();
  function type(v: string) {
    drafts.type(repo, ticket.id, { kind: 'new', name: 'answer' }, v, '');
    // Set by the first character; a cleared box drops the draft and with it this.
    const d = drafts.get(repo, ticket.id, ANSWER);
    if (d) d.version ??= ticket.version;
  }
  function answer() {
    if (!text.trim() || !to || sending) return;
    field?.focus();
    void sendAnswer(repo, ticket, to);
  }
  function onkeydown(e: KeyboardEvent) {
    if (e.key === 'Enter' && (e.ctrlKey || e.metaKey) && !e.isComposing) {
      e.preventDefault();
      answer();
    }
  }
</script>

{#if signoff || question}
  <section class="ask" aria-label={signoff ? 'Sign-off' : 'Question'}>
    <h3>{signoff ? 'Waiting for your sign-off' : 'The agent asks'}</h3>
    <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
    <!-- Long text scrolls here, by the arrow keys too. -->
    <div class="said" data-scroll tabindex="0">
      {#if signoff}
        {#if ticket.question.trim()}<p>{ticket.question}</p>{/if}
        <p>{ticket.review.verdict.trim() || 'No review verdict is recorded.'}</p>
      {:else}<p>{ticket.question}</p>{/if}
    </div>
    {#if question}
      <textarea class="field" rows="2" aria-label="Your answer" placeholder="Your answer (Ctrl+Enter)" bind:this={field} value={text} readonly={sending}
        use:autogrow={text} oninput={(e) => type(e.currentTarget.value)} {onkeydown}></textarea>
      <div class="row">
        <label class="to">Move to
          <select class="field" value={to} disabled={sending} onchange={(e) => pickLane(repo, ticket.id, 'answer', ticket.question, e.currentTarget.value)}>
            {#if !to}<option value="">choose a lane</option>{/if}
            {#each lanes as l}<option value={l.id}>{l.name}{l.id === ticket.status ? ' (stays)' : ''}</option>{/each}
          </select>
        </label>
        <button class="btn primary" disabled={!text.trim() || !to || sending} onclick={answer}>
          {to === ticket.status ? 'Save answer' : 'Answer and resume'}
        </button>
      </div>
      {#if draft?.status === 'failed'}<p class="err" role="alert">Not sent: {draft.error}</p>{/if}
    {/if}
    {#if signoff}
      <div class="row">
        <button class="btn primary" disabled={busyOf(repo, ticket.id, 'accept')} onclick={onaccept}>Accept</button>
        <button class="btn" onclick={ongiveback}>Give back</button>
        <span class="hint">Accept moves it to {accepts}</span>
      </div>
    {/if}
  </section>
{/if}
<!-- Outside the box: a refused Accept is still told once the ticket has left signoff. -->
{#if refused}<p class="err" role="alert">{refused}</p>{/if}

<style>
  .ask {
    display: flex; flex-direction: column; gap: 10px; padding: 14px 16px; border-radius: var(--r-box);
    background: color-mix(in srgb, var(--b-orange) 50%, var(--surface)); color: var(--t-orange);
  }
  h3 { margin: 0; }
  .said { max-height: min(24vh, 220px); overflow: auto; overflow-wrap: anywhere; }
  p { margin: 0; white-space: pre-wrap; }
  textarea.field { width: 100%; resize: none; max-height: 20vh; }
  .row { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; }
  .to { display: flex; align-items: center; gap: 6px; min-width: 0; }
  .to select { max-width: 12rem; }
  .hint { font-size: 12px; }
  .err { color: var(--err-t); font-size: 0.85rem; margin: 0; overflow-wrap: anywhere; }
  @media (max-width: 759px) {
    .said { max-height: 18vh; }
    select.field { min-height: 44px; }
  }
</style>
