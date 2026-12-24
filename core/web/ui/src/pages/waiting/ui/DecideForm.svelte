<script lang="ts">
  import MessageCard from './MessageCard.svelte';
  import { askedMessage, LABELS, stepText, type Asked, type Reader } from '../model/ask';
  import { CHOICES, choicesOf, executeText, planOf, type Decided, SEEN_HEADING, type Marked } from '../model/decide';
  import { kindOf, messageOf, type Message } from '../model/message';
  import { NOTE_MARK, type Card } from '../model/waiting';

  // tr is only how the notes read here: what is signed is the card, as written.
  let { card, marks = $bindable(), typed = $bindable(), last, isOver, blocked, onexecute, tr, explained, onexplain }: {
    card: Card; marks: Marked; typed: string; last?: Decided; isOver: boolean; blocked: boolean; onexecute: () => Promise<void>;
    tr: Reader; explained: (note: string) => Asked | undefined; onexplain: (note: string) => void;
  } = $props();

  let refusal = $state.raw<Message>();
  let busy = $state(false);
  const plan = $derived(planOf(card, marks, typed));
  const choices = $derived(choicesOf(card, marks));

  async function execute() {
    const say = (outcome: { kind: string; what?: string }, text: string) => { refusal = messageOf(outcome, text, { ticket: card.id, round: card.round, at: new Date().toISOString() }); };
    refusal = undefined;
    if (plan.refusal) return say(plan.refusal.reason, plan.refusal.text);
    busy = true;
    try {
      await onexecute();
    } catch (e) {
      // Without a word from jaira web it may have arrived.
      say({ kind: kindOf(e, 'unclear') }, (e as Error).message);
    }
    busy = false;
  }
</script>

{#if card.seen.length > 0}
  <p><b>{SEEN_HEADING}</b></p>
  {#each card.seen as item (item.n)}
    <label class="seen"><input type="checkbox" value={item.n} bind:group={marks.seen} /> <span>{item.n}. {item.text}</span></label>
  {/each}
{/if}
{#if card.notes.length > 0}
  <ul>
    {#each card.notes as note, i (i)}
      {@const why = explained(note.text)}
      <li>
        <p id="note-{card.key}-{i}">{NOTE_MARK[note.cls]} {tr(note.text)}</p>
        <div role="group" aria-labelledby="note-{card.key}-{i}">
          {#each CHOICES as [choice, label] (choice)}
            <button class={choice} aria-pressed={choices[i] === choice} onclick={() => (marks.choices[i] = choice)}>{label}</button>
          {/each}
          <button aria-describedby="note-{card.key}-{i}" disabled={why?.state === 'asking'} onclick={() => onexplain(note.text)}>{why?.state === 'asking' ? stepText(why, LABELS.explaining) : LABELS.explain}</button>
        </div>
        {#if why && why.state !== 'asking'}
          {#if why.state === 'failed'}<MessageCard message={askedMessage(why, card.id)} />{:else}<p class="why" role="status">{why.answer}</p>{/if}
        {/if}
      </li>
    {/each}
  </ul>
{/if}
<label class="field" for="typed-{card.key}">{plan.field.label}</label>
<textarea id="typed-{card.key}" rows="3" bind:value={typed} placeholder={plan.field.placeholder}></textarea>
<p class="summary">{plan.summary}</p>
{#if marks.isChanged}
  <MessageCard message={messageOf({ kind: 'lookAgain' }, 'This ticket changed while you had it open. Your marks are kept; look at it again before you press Execute.', { ticket: card.id, round: card.round })} isAlert />
  <button class="looked" onclick={() => { marks.isChanged = false; refusal = undefined; }}>I have looked</button>
{/if}
{#if refusal}<MessageCard message={refusal} isAlert />{/if}
<button class="execute" disabled={busy || blocked || marks.isChanged} onclick={execute}>{executeText(busy, last, isOver)}</button>

<style>
  p { margin: 0 0 0.5rem; }
  ul { list-style: none; margin: 0 0 0.6rem; padding: 0; }
  li { padding: 0.55rem 0; border-top: 1px solid var(--line); }
  li div { display: flex; gap: 0.5rem; }
  button { flex: 1 1 0; min-height: 44px; font: inherit; color: inherit; background: var(--panel); border: 1px solid var(--line); border-radius: 10px; cursor: pointer; }
  button:disabled { opacity: 0.5; }
  .why { margin: 0.5rem 0 0; color: var(--muted); }
  button[aria-pressed='true'] { font-weight: 600; box-shadow: inset 0 0 0 2px var(--mark); }
  .accept { --mark: var(--ok); }
  .now { --mark: var(--error); }
  .later { --mark: var(--accent); }
  .seen { display: flex; align-items: center; gap: 0.6rem; min-height: 44px; }
  .seen input { flex: none; width: 22px; height: 22px; }
  .field { display: block; margin-bottom: 0.3rem; }
  textarea { width: 100%; box-sizing: border-box; padding: 0.6rem; font: inherit; color: inherit; background: var(--track); border: 1px solid var(--line); border-radius: 10px; }
  .summary { margin: 0.6rem 0; font-weight: 600; }
  .looked { width: 100%; margin-bottom: 0.6rem; }
  .execute { width: 100%; background: var(--text); border-color: var(--text); color: var(--bg); font-weight: 600; }
  button:focus-visible, textarea:focus-visible, .seen input:focus-visible { outline: 3px solid var(--accent); outline-offset: 2px; }
</style>
