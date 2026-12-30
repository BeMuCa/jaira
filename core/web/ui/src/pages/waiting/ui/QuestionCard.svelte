<script lang="ts">
  import type { OpenQuestion } from '@/entities/message';
  import { AskerNote } from '@/features/close-questions';
  import { Button } from '@/shared/ui/button';
  import * as Card from '@/shared/ui/card';
  import { Textarea } from '@/shared/ui/textarea';
  import MessageCard from './MessageCard.svelte';
  import { askedMessage, stepText, type Asked } from '../model/ask';
  import { messageOf } from '../model/message';
  import { answerOf, drafted, isChanged, looked, NO_TICKET, recommendedOf, type Draft, type Question } from '../model/question';
  import { waited } from '../model/waiting';
  import { words } from '@/shared/lang';

  // asked is what became of the answer last sent. An option is picked first and
  // sent by Send: a finger that scrolls must not start an agent. The draft is the
  // page's, which keeps it while it is locked. record is undefined until it was read:
  // closing takes it.
  let { question, record, now, asked, draft = $bindable(), isClosing, onsend, onclose }: { question: Question; record?: OpenQuestion; now: number; asked?: Asked; draft: Draft; isClosing: boolean; onsend: (answer: string) => void; onclose: (record: OpenQuestion) => void } = $props();

  const ask = $derived(question.ask);
  const recommended = $derived(recommendedOf(ask.options));
  const answer = $derived(answerOf(question, draft));
  const changed = $derived(isChanged(question, draft));
  const isOver = $derived(asked?.state === 'asking' || asked?.state === 'done');
  const id = $props.id();
</script>

<Card.Root size="sm" class="tone-look mb-3 gap-2 border-l-4 border-l-(--tone) px-(--card-spacing)">
  <p class="text-xl"><b class="font-mono">{ask.ticket ?? NO_TICKET}</b></p>
  <p class="text-muted-foreground flex flex-wrap gap-x-3 text-sm"><span>{question.title}</span>{#if ask.askedAt} <span>asked {waited(new Date(ask.askedAt).toISOString(), now)} ago</span>{/if}</p>
  <h3 class="text-lg leading-snug" id="{id}-question">{ask.question}</h3>
  {#if ask.body}<p class="whitespace-pre-line">{ask.body}</p>{/if}
  {#if record}<AskerNote question={record} />{/if}
  {#if ask.options.length > 0}
    <div class="grid gap-2" role="group" aria-labelledby="{id}-question">
      {#each ask.options as option, i (i)}
        <Button variant="outline" class={['h-auto min-h-9 touch:h-auto touch:min-h-11 justify-start py-2 text-left text-[length:inherit] whitespace-pre-line shrink', option === recommended && 'border-good dark:border-good']} aria-pressed={draft.picked === option} disabled={isOver} onclick={() => (draft = drafted(question, draft, { picked: draft.picked === option ? undefined : option, typed: draft.typed }))}>{option}</Button>
      {/each}
    </div>
  {/if}
  <label for="{id}-typed">{ask.options.length > 0 ? 'Or in your own words' : 'Your answer'}</label>
  <Textarea id="{id}-typed" rows={2} disabled={isOver} value={draft.typed} oninput={(e) => (draft = drafted(question, draft, { typed: e.currentTarget.value }))} />
  {#if answer}<p class="whitespace-pre-line"><b>Sends:</b> {answer}</p>{/if}
  {#if changed && !isOver}
    <MessageCard message={messageOf({ kind: 'lookAgain' }, 'This question changed while you were answering it. Your answer is kept; read the question again before you send it.')} isAlert />
    <Button variant="outline" onclick={() => (draft = looked(question, draft))}>{words().looked}</Button>
  {/if}
  <Button size="lg" disabled={isOver || changed || answer === ''} onclick={() => onsend(answer)}>{asked?.state === 'asking' ? stepText(asked, words().passing, words()) : words().sendAnswer}</Button>
  {#if record}<Button variant="outline" disabled={isOver || isClosing} onclick={() => onclose(record)}>{words().dropQuestion}</Button>{/if}
  {#if asked && asked.state !== 'asking'}<MessageCard message={askedMessage(asked, ask.ticket)} />{/if}
</Card.Root>
