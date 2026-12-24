<script lang="ts">
  import type { Snippet } from 'svelte';
  import { CLASS_ORDER, NOTE_MARK, dodText, huntText, lightText, waited, type Card } from '../model/waiting';

  // decide draws the notes itself, each with its choices, where the person may
  // decide here.
  let { card, now, open, ontoggle, decide }: { card: Card; now: number; open: boolean; ontoggle: () => void; decide?: Snippet } = $props();

  // "🔴 1 🟡 2": the notes by class, for the folded card.
  const marks = $derived(
    CLASS_ORDER.map((cls) => [cls, card.notes.filter((n) => n.cls === cls).length] as const).filter(([, n]) => n > 0),
  );
</script>

<article class={card.light.color}>
  <button class="head" aria-expanded={open} aria-controls="card-{card.key}" onclick={ontoggle}>
    <span class="light"><span aria-hidden="true">●</span> {lightText(card.light)}</span>
    <span class="title">{card.title}</span>
    <span class="meta">
      <b>{card.id}</b>
      <span>{card.lane}{card.board ? ` (${card.board})` : ''}</span>
      {#if card.since}<span>waits {waited(card.since, now)}</span>{/if}
      <span>{dodText(card.dod)}</span>
      {#each marks as [cls, n] (cls)}<span aria-label="{n} {cls}">{NOTE_MARK[cls]} {n}</span>{/each}
    </span>
  </button>
  {#if open}
    <div class="body" id="card-{card.key}">
      {#if card.isAsking}<p><b class="asks">Question:</b> {card.question}</p>{/if}
      {#if card.goal}<p><b class="goal">Goal:</b> {card.goal}</p>{/if}
      {#if card.what}<p><b class="done">Done:</b> {card.what}</p>{/if}
      {#if card.why}<p><b class="asks">Why:</b> {card.why}</p>{/if}
      {#if card.question && !card.isAsking}<p class="asks">? {card.question}</p>{/if}
      <p class="muted">{huntText(card.hunt)} · review: {card.verdict || 'none yet'}</p>
      {#if card.notesLost}<p class="muted">The notes of that review were not kept: a later lane rewrote them.</p>{/if}
      {#if card.notes.length > 0 && !decide}
        <ul>
          {#each card.notes as note, i (i)}<li class={note.cls}>{NOTE_MARK[note.cls]} {note.text}</li>{/each}
        </ul>
      {/if}
      {#if card.recommendation}<p class="recommendation"><b>Recommendation:</b> {card.recommendation}</p>{/if}
      {#if decide}<div class="decide">{@render decide()}</div>{/if}
    </div>
  {/if}
</article>

<style>
  article { margin-bottom: 0.75rem; background: var(--panel); border: 1px solid var(--line); border-left: 5px solid var(--light); border-radius: 12px; }
  .green { --light: var(--ok); }
  .yellow { --light: var(--waiting); }
  .red { --light: var(--error); }
  .head {
    display: grid; gap: 0.3rem; width: 100%; min-height: 44px; padding: 0.75rem; font: inherit; color: inherit;
    text-align: start; background: none; border: none; border-radius: 12px; cursor: pointer; overflow-wrap: anywhere;
  }
  .head:focus-visible { outline: 3px solid var(--accent); outline-offset: 2px; }
  .light { font-weight: 600; }
  .light span { color: var(--light); }
  .title { font-size: 1.15rem; line-height: 1.3; font-weight: 600; }
  .meta { display: flex; flex-wrap: wrap; gap: 0.1rem 0.75rem; color: var(--muted); font-size: 0.95rem; }
  .meta b { color: var(--text); font-family: ui-monospace, monospace; }
  .body { padding: 0 0.75rem 0.75rem; }
  p { margin: 0 0 0.6rem; }
  .muted { color: var(--muted); }
  .goal { color: var(--accent); }
  .done { color: var(--ok); }
  .asks { color: var(--ask); }
  ul { list-style: none; margin: 0 0 0.6rem; padding: 0; }
  li { padding: 0.55rem 0 0.55rem 0.6rem; border-top: 1px solid var(--line); }
  li.blocker { box-shadow: inset 3px 0 var(--error); }
  li.edge { box-shadow: inset 3px 0 var(--waiting); }
  li.limit { box-shadow: inset 3px 0 var(--line); }
  li.elsewhere { box-shadow: inset 3px 0 var(--accent); }
  .decide { margin-top: 0.75rem; }
  .recommendation { margin: 0; padding: 0.6rem 0.7rem; background: var(--track); border-radius: 8px; }
</style>
