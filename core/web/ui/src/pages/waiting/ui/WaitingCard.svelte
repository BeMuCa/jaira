<script lang="ts">
  import type { Snippet } from 'svelte';
  import MessageCard from './MessageCard.svelte';
  import { askedMessage, asWritten, LABELS, stepText, type Asked, type Reader } from '../model/ask';
  import { CLASS_ORDER, NOTE_MARK, dodText, LAST_BACK, lightText, roundText, waited, type Card } from '../model/waiting';

  // decide draws the notes itself, each with its choices, where the person may
  // decide here; ontranslate is there then too. tr reads the head's texts as
  // translation, the last press on Translate, left them. chatOf is the last
  // press on Explain or Discuss on the whole ticket; the chat itself runs on
  // the computer.
  let { card, now, open, ontoggle, decide, tr = asWritten, translation, ontranslate, chatOf, onchat }: {
    card: Card; now: number; open: boolean; ontoggle: () => void; decide?: Snippet; tr?: Reader; translation?: Asked; ontranslate?: () => void;
    chatOf: (kind: Chat) => Asked | undefined; onchat: (kind: Chat) => void;
  } = $props();

  const TONES = { green: 'tone-good', yellow: 'tone-look', red: 'tone-bad' } as const;

  type Chat = 'explain-ticket' | 'discuss';
  // Discuss is about the ticket's question, as in the cockpit.
  const chats = $derived<[Chat, string][]>([['explain-ticket', LABELS.explainAll], ...(card.question ? [['discuss', LABELS.discuss] as [Chat, string]] : [])]);

  // "🔴 1 🟡 2": the notes by class, for the folded card.
  const marks = $derived(
    CLASS_ORDER.map((cls) => [cls, card.notes.filter((n) => n.cls === cls).length] as const).filter(([, n]) => n > 0),
  );
</script>

<article class="wait-card {TONES[card.light.color]}">
  <button class="head" aria-expanded={open} aria-controls="card-{card.key}" onclick={ontoggle}>
    <span class="num"><b class="mono">{card.id}</b> · {roundText(card.round)}</span>
    {#if card.lastBack}<span class={['back', !open && 'short']}>↩ {LAST_BACK} {card.lastBack}</span>{/if}
    <span class="light"><span aria-hidden="true">●</span> {lightText(card.light, tr)}</span>
    {#if card.shortPath}<span class="tone-look mark strong">{card.shortPath.left}</span>{/if}
    <span class="title">{tr(card.title)}</span>
    <span class="meta muted">
      <span>{card.lane}{card.board ? ` (${card.board})` : ''}</span>
      {#if card.since}<span>waits {waited(card.since, now)}</span>{/if}
      <span>{dodText(card.dod)}</span>
      {#each marks as [cls, n] (cls)}<span aria-label="{n} {cls}">{NOTE_MARK[cls]} {n}</span>{/each}
    </span>
  </button>
  {#if open}
    <div class="body" id="card-{card.key}">
      {#if ontranslate}
        <div class="row">
          <button class="btn" disabled={translation?.state === 'asking'} onclick={ontranslate}>
            {translation?.state === 'asking' ? stepText(translation, LABELS.translating) : translation?.state === 'done' ? LABELS.original : LABELS.translate}
          </button>
          {#each chats as [kind, label] (kind)}
            {@const chat = chatOf(kind)}
            <button class="btn" disabled={chat?.state === 'asking'} onclick={() => onchat(kind)}>{chat?.state === 'asking' ? stepText(chat, 'starting…') : label}</button>
          {/each}
        </div>
        {#if translation?.state === 'failed'}<MessageCard message={askedMessage(translation, card.id)} isAlert />{/if}
        {#each chats as [kind, label] (kind)}
          {@const chat = chatOf(kind)}
          {#if chat && chat.state !== 'asking'}<MessageCard message={askedMessage(chat, card.id, `${label}:`)} />{/if}
        {/each}
      {/if}
      {#if card.isAsking}<p><b class="tone-look mark">Question:</b> {card.question}</p>{/if}
      {#if card.goal}<p><b class="tone-back mark">Goal:</b> {tr(card.goal)}</p>{/if}
      {#if card.what}<p><b class="tone-good mark">Done:</b> {tr(card.what)}</p>{/if}
      {#if card.why}<p><b class="tone-look mark">Why:</b> {tr(card.why)}</p>{/if}
      {#if card.question && !card.isAsking}<p class="tone-look mark">? {card.question}</p>{/if}
      {#if card.shortPath}<p><b class="tone-look mark">Why the short path:</b> {tr(card.shortPath.why)}</p>{/if}
      <p class="muted">{card.hunt} · review: {card.verdict || 'none yet'}</p>
      {#if card.notesLost}<p class="muted">The notes of that review were not kept: a later lane rewrote them.</p>{/if}
      {#if card.notes.length > 0 && !decide}
        <ul>
          {#each card.notes as note, i (i)}<li class={note.cls}>{NOTE_MARK[note.cls]} {note.text}</li>{/each}
        </ul>
      {/if}
      {#if card.recommendation}<p class="recommendation"><b>Recommendation:</b> {card.recommendation}</p>{/if}
      {#if decide}<div>{@render decide()}</div>{/if}
    </div>
  {/if}
</article>

<style>
  article { gap: 0; padding: 0; }
  .head {
    display: grid; gap: 0.3rem; width: 100%; min-width: 0; min-height: 44px; padding: 0.75rem; font: inherit; color: inherit;
    text-align: start; background: none; border: 0; border-radius: var(--r-box); overflow-wrap: anywhere;
  }
  .num { font-size: 1.25rem; font-weight: 600; }
  .back, .mark { color: var(--tone, var(--info-t)); }
  .back { color: var(--info-t); }
  .short { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .light, .strong { font-weight: 600; }
  .light span { color: var(--tone); }
  .title { font-size: 1.15rem; line-height: 1.3; font-weight: 600; }
  .meta { display: flex; flex-wrap: wrap; gap: 0.1rem 0.75rem; font-size: 0.95rem; }
  .body { display: grid; gap: 0.6rem; padding: 0 0.75rem 0.75rem; }
  .body .row { margin: 0; }
  ul { list-style: none; margin: 0; padding: 0; }
  li { padding: 0.55rem 0 0.55rem 0.6rem; border-top: 1px solid var(--line); }
  li.blocker { box-shadow: inset 3px 0 var(--err); }
  li.edge { box-shadow: inset 3px 0 var(--orange); }
  li.limit { box-shadow: inset 3px 0 var(--line2); }
  li.elsewhere { box-shadow: inset 3px 0 var(--info); }
  .recommendation { padding: 0.6rem 0.7rem; background: var(--neutral); border-radius: var(--r-el); }
</style>
