<script lang="ts">
  import MessageCard from './MessageCard.svelte';
  import { askedMessage, stepText, type Asked } from '../model/ask';
  import { messageOf } from '../model/message';
  import { answerOf, drafted, isChanged, looked, NO_TICKET, recommendedOf, type Draft, type Question } from '../model/question';
  import { waited } from '../model/waiting';

  // asked is what became of the answer last sent. An option is picked first and
  // sent by Send: a finger that scrolls must not start an agent. The draft is the
  // page's, which keeps it while it is locked.
  let { question, now, asked, draft = $bindable(), onsend }: { question: Question; now: number; asked?: Asked; draft: Draft; onsend: (answer: string) => void } = $props();

  const ask = $derived(question.ask);
  const recommended = $derived(recommendedOf(ask.options));
  const answer = $derived(answerOf(question, draft));
  const changed = $derived(isChanged(question, draft));
  const isOver = $derived(asked?.state === 'asking' || asked?.state === 'done');
  const id = $props.id();
</script>

<article>
  <p class="which"><b>{ask.ticket ?? NO_TICKET}</b></p>
  <p class="meta"><span>{question.title}</span>{#if ask.askedAt} <span>asked {waited(new Date(ask.askedAt).toISOString(), now)} ago</span>{/if}</p>
  <h3 id="{id}-question">{ask.question}</h3>
  {#if ask.body}<p class="body">{ask.body}</p>{/if}
  {#if ask.options.length > 0}
    <div class="options" role="group" aria-labelledby="{id}-question">
      {#each ask.options as option, i (i)}
        <button class:recommended={option === recommended} aria-pressed={draft.picked === option} disabled={isOver} onclick={() => (draft = drafted(question, draft, { picked: draft.picked === option ? undefined : option, typed: draft.typed }))}>{option}</button>
      {/each}
    </div>
  {/if}
  <label for="{id}-typed">{ask.options.length > 0 ? 'Or in your own words' : 'Your answer'}</label>
  <textarea id="{id}-typed" rows="2" disabled={isOver} value={draft.typed} oninput={(e) => (draft = drafted(question, draft, { typed: e.currentTarget.value }))}></textarea>
  {#if answer}<p class="sends"><b>Sends:</b> {answer}</p>{/if}
  {#if changed && !isOver}
    <MessageCard message={messageOf({ kind: 'lookAgain' }, 'This question changed while you were answering it. Your answer is kept; read the question again before you send it.')} isAlert />
    <button class="looked" onclick={() => (draft = looked(question, draft))}>I have looked</button>
  {/if}
  <button class="send" disabled={isOver || changed || answer === ''} onclick={() => onsend(answer)}>{asked?.state === 'asking' ? stepText(asked, 'passing it on…') : 'Send answer'}</button>
  {#if asked && asked.state !== 'asking'}<MessageCard message={askedMessage(asked, ask.ticket)} />{/if}
</article>

<style>
  article { margin-bottom: 0.75rem; padding: 0.75rem; background: var(--panel); border: 1px solid var(--line); border-left: 5px solid var(--ask); border-radius: 12px; }
  p { margin: 0 0 0.6rem; }
  h3 { margin: 0 0 0.6rem; font-size: 1.15rem; line-height: 1.3; }
  .meta { display: flex; flex-wrap: wrap; gap: 0.1rem 0.75rem; color: var(--muted); font-size: 0.95rem; }
  .which { margin-bottom: 0.1rem; font-size: 1.35rem; line-height: 1.2; }
  .which b { font-family: ui-monospace, monospace; }
  .body, .sends, .options button { white-space: pre-line; }
  .options { display: grid; gap: 0.5rem; margin-bottom: 0.6rem; }
  label { display: block; margin-bottom: 0.3rem; }
  textarea { width: 100%; box-sizing: border-box; margin-bottom: 0.6rem; padding: 0.6rem; font: inherit; color: inherit; background: var(--track); border: 1px solid var(--line); border-radius: 10px; }
  button { width: 100%; min-height: 44px; padding: 0.4rem 0.7rem; font: inherit; color: inherit; text-align: start; background: var(--panel); border: 1px solid var(--line); border-radius: 10px; cursor: pointer; overflow-wrap: anywhere; }
  button:disabled { opacity: 0.5; }
  .recommended { border-color: var(--ok); }
  button[aria-pressed='true'] { font-weight: 600; box-shadow: inset 0 0 0 2px var(--accent); }
  .send { text-align: center; background: var(--text); border-color: var(--text); color: var(--bg); font-weight: 600; }
  .looked { margin-bottom: 0.6rem; text-align: center; }
  button:focus-visible, textarea:focus-visible { outline: 3px solid var(--accent); outline-offset: 2px; }
</style>
