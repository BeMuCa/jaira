<script lang="ts">
  import type { OpenQuestion } from '@/entities/message';
  import { AskerNote } from '@/features/close-questions';
  import MessageCard from './MessageCard.svelte';
  import { askedMessage, stepText, type Asked } from '../model/ask';
  import { messageOf } from '../model/message';
  import { answerOf, drafted, isChanged, looked, NO_TICKET, recommendedOf, type Draft, type Question } from '../model/question';
  import { waited } from '../model/waiting';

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

<article class="wait-card tone-look">
  <p class="num"><b class="mono">{ask.ticket ?? NO_TICKET}</b></p>
  <p class="meta muted"><span>{question.title}</span>{#if ask.askedAt} <span>asked {waited(new Date(ask.askedAt).toISOString(), now)} ago</span>{/if}</p>
  <h3 id="{id}-question">{ask.question}</h3>
  {#if ask.body}<p class="pre">{ask.body}</p>{/if}
  {#if record}<AskerNote question={record} />{/if}
  {#if ask.options.length > 0}
    <div class="options" role="group" aria-labelledby="{id}-question">
      {#each ask.options as option, i (i)}
        <button class={['btn', option === recommended && 'recommended']} aria-pressed={draft.picked === option} disabled={isOver} onclick={() => (draft = drafted(question, draft, { picked: draft.picked === option ? undefined : option, typed: draft.typed }))}>{option}</button>
      {/each}
    </div>
  {/if}
  <label for="{id}-typed">{ask.options.length > 0 ? 'Or in your own words' : 'Your answer'}</label>
  <textarea id="{id}-typed" class="field" rows="2" disabled={isOver} value={draft.typed} oninput={(e) => (draft = drafted(question, draft, { typed: e.currentTarget.value }))}></textarea>
  {#if answer}<p class="pre"><b>Sends:</b> {answer}</p>{/if}
  {#if changed && !isOver}
    <MessageCard message={messageOf({ kind: 'lookAgain' }, 'This question changed while you were answering it. Your answer is kept; read the question again before you send it.')} isAlert />
    <button class="btn" onclick={() => (draft = looked(question, draft))}>I have looked</button>
  {/if}
  <button class="btn primary" disabled={isOver || changed || answer === ''} onclick={() => onsend(answer)}>{asked?.state === 'asking' ? stepText(asked, 'passing it on…') : 'Send answer'}</button>
  {#if record}<button class="btn" disabled={isOver || isClosing} onclick={() => onclose(record)}>Close without an answer</button>{/if}
  {#if asked && asked.state !== 'asking'}<MessageCard message={askedMessage(asked, ask.ticket)} />{/if}
</article>

<style>
  .num { font-size: 1.25rem; }
  .meta { display: flex; flex-wrap: wrap; gap: 0.1rem 0.75rem; font-size: 0.95rem; }
  h3 { margin: 0; font-size: 1.1rem; line-height: 1.3; }
  .pre { white-space: pre-line; }
  .options { display: grid; gap: 0.5rem; }
  .options button { justify-content: flex-start; padding: 0.5rem 0.75rem; text-align: start; white-space: pre-line; }
  .recommended { border: 1px solid var(--ok); }
</style>
