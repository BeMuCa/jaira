<script lang="ts">
  import type { Decided } from '@/entities/phone';
  import CheckIcon from '@lucide/svelte/icons/check';
  import { Button } from '@/shared/ui/button';
  import { Textarea } from '@/shared/ui/textarea';
  import MessageCard from './MessageCard.svelte';
  import { words } from '@/shared/lang';
  import { askedMessage, labelsOf, stepText, type Asked, type Reader } from '../model/ask';
  import { choiceWords, choicesOf, executeText, planOf, type Marked } from '../model/decide';
  import { kindOf, messageOf, type Message } from '../model/message';
  import { NOTE_MARK, type Card } from '../model/waiting';

  // tr is only how the notes read here: what is signed is the card, as written.
  let { card, marks = $bindable(), typed = $bindable(), last, isOver, blocked, onexecute, tr, explained, onexplain }: {
    card: Card; marks: Marked; typed: string; last?: Decided; isOver: boolean; blocked: boolean; onexecute: () => Promise<void>;
    tr: Reader; explained: (note: string) => Asked | undefined; onexplain: (note: string) => void;
  } = $props();

  let refusal = $state.raw<Message>();
  let busy = $state(false);
  const w = $derived(words());
  const labels = $derived(labelsOf(w));
  const plan = $derived(planOf(card, marks, typed, w));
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
  <p class="mb-1"><b>{w.checkYourself}</b></p>
  {#each card.seen as item (item.n)}
    <label class="flex min-h-11 items-center gap-2.5"><input class="size-5 shrink-0" type="checkbox" value={item.n} bind:group={marks.seen} /> <span>{item.n}. {item.text}</span></label>
  {/each}
{/if}
{#if card.notes.length > 0}
  <ul class="mb-3">
    {#each card.notes as note, i (i)}
      {@const why = explained(note.text)}
      <li class="border-t py-3">
        <p class="mb-2" id="note-{card.key}-{i}">{NOTE_MARK[note.cls]} {tr(note.text)}</p>
        <div class="grid grid-cols-2 gap-1.5 sm:flex" role="group" aria-labelledby="note-{card.key}-{i}">
          {#each choiceWords(w) as [choice, label] (choice)}
            <Button variant="outline" class="min-w-0 flex-1 gap-1 px-0.5" aria-pressed={choices[i] === choice} onclick={() => (marks.choices[i] = choice)}>{#if choices[i] === choice}<CheckIcon aria-hidden="true" />{/if}{label}</Button>
          {/each}
          <Button variant="ghost" class="min-w-0 flex-1 px-1" aria-describedby="note-{card.key}-{i}" disabled={why?.state === 'asking'} onclick={() => onexplain(note.text)}>{why?.state === 'asking' ? stepText(why, labels.explaining, w) : labels.explain}</Button>
        </div>
        {#if why && why.state !== 'asking'}
          {#if why.state === 'failed'}<MessageCard message={askedMessage(why, card.id)} />{:else}<p class="text-muted-foreground mt-2" role="status">{why.answer}</p>{/if}
        {/if}
      </li>
    {/each}
  </ul>
{/if}
<label class="mb-1 block font-medium" for="typed-{card.key}">{plan.field.label}</label>
<Textarea id="typed-{card.key}" rows={3} bind:value={typed} placeholder={plan.field.placeholder} />
<p class="my-3 font-semibold">{plan.summary}</p>
{#if marks.isChanged}
  <MessageCard message={messageOf({ kind: 'lookAgain' }, 'This ticket changed while you had it open. Your marks are kept; look at it again before you press the button.', { ticket: card.id, round: card.round })} isAlert />
  <Button variant="outline" class="mb-3 w-full" onclick={() => { marks.isChanged = false; refusal = undefined; }}>{w.looked}</Button>
{/if}
{#if refusal}<MessageCard message={refusal} isAlert />{/if}
<Button size="lg" class="w-full" disabled={busy || blocked || marks.isChanged} onclick={execute}>{executeText(busy, last, isOver, plan.label, w)}</Button>
