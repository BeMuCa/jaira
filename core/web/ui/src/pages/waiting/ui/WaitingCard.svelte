<script lang="ts">
  import type { Snippet } from 'svelte';
  import { Button } from '@/shared/ui/button';
  import { Root as CardRoot } from '@/shared/ui/card';
  import MessageCard from './MessageCard.svelte';
  import { words } from '@/shared/lang';
  import { askedMessage, asWritten, labelsOf, stepText, type Asked, type Reader } from '../model/ask';
  import { CLASS_ORDER, NOTE_MARK, dodText, lightText, type Card } from '../model/waiting';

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
  const NOTE_TONES = { blocker: 'border-l-bad', edge: 'border-l-look', limit: 'border-l-border', elsewhere: 'border-l-back' } as const;

  type Chat = 'explain-ticket' | 'discuss';
  // Discuss is about the ticket's question, as in the cockpit.
  const w = $derived(words());
  const labels = $derived(labelsOf(w));
  const chats = $derived<[Chat, string][]>([['explain-ticket', labels.explainAll], ...(card.question ? [['discuss', labels.discuss] as [Chat, string]] : [])]);

  // "🔴 1 🟡 2": the notes by class, for the folded card.
  const marks = $derived(
    CLASS_ORDER.map((cls) => [cls, card.notes.filter((n) => n.cls === cls).length] as const).filter(([, n]) => n > 0),
  );
</script>

<CardRoot size="sm" class="{TONES[card.light.color]} mb-3 gap-0 border-l-4 border-l-(--tone) py-0">
  <button class="hover:bg-accent/50 focus-visible:ring-ring/50 grid w-full grid-cols-1 gap-1 rounded-r-xl p-3 text-left outline-none focus-visible:ring-3 focus-visible:ring-inset" aria-expanded={open} aria-controls="card-{card.key}" onclick={ontoggle}>
    <span class="text-xl font-semibold"><b class="font-mono">{card.id}</b> · {w.round(card.round)}</span>
    {#if card.lastBack}<span class={['text-back', !open && 'truncate']}>↩ {w.lastBack} {card.lastBack}</span>{/if}
    <span class="font-semibold"><span class="text-(--tone)" aria-hidden="true">●</span> {lightText(card.light, w, tr)}</span>
    {#if card.shortPath}<span class="text-look font-semibold">{w.notChecked(card.shortPath.name, card.shortPath.notChecked)}</span>{/if}
    <span class="text-lg leading-snug font-semibold md:text-base">{tr(card.title)}</span>
    <span class="text-muted-foreground flex flex-wrap gap-x-3 text-sm">
      <span>{card.lane}{card.board ? ` (${card.board})` : ''}</span>
      {#if card.since}<span>{w.waits(w.age(now - Date.parse(card.since)))}</span>{/if}
      <span>{dodText(card.dod, w)}</span>
      {#each marks as [cls, n] (cls)}<span aria-label="{n} {cls}">{NOTE_MARK[cls]} {n}</span>{/each}
    </span>
  </button>
  {#if open}
    <div class="grid gap-2.5 px-3 pb-3" id="card-{card.key}">
      {#if ontranslate}
        <div class="flex flex-wrap gap-2">
        <Button variant="outline" disabled={translation?.state === 'asking'} onclick={ontranslate}>
          {translation?.state === 'asking' ? stepText(translation, labels.translating, w) : translation?.state === 'done' ? labels.original : labels.translate}
        </Button>
        {#each chats as [kind, label] (kind)}
          {@const chat = chatOf(kind)}
          <Button variant="outline" disabled={chat?.state === 'asking'} onclick={() => onchat(kind)}>{chat?.state === 'asking' ? stepText(chat, w.starting, w) : label}</Button>
        {/each}
        </div>
        {#if translation?.state === 'failed'}<MessageCard message={askedMessage(translation, card.id)} isAlert />{/if}
        {#each chats as [kind, label] (kind)}
          {@const chat = chatOf(kind)}
          {#if chat && chat.state !== 'asking'}<MessageCard message={askedMessage(chat, card.id, `${label}:`)} />{/if}
        {/each}
      {/if}
      {#if card.isAsking}<p><b class="text-look">{w.question}</b> {card.question}</p>{/if}
      {#if card.goal}<p><b class="text-back">{w.goal}</b> {tr(card.goal)}</p>{/if}
      {#if card.what}<p><b class="text-good">{w.done}</b> {tr(card.what)}</p>{/if}
      {#if card.why}<p><b class="text-look">{w.why}</b> {tr(card.why)}</p>{/if}
      {#if card.question && !card.isAsking}<p class="text-look">? {card.question}</p>{/if}
      {#if card.shortPath}<p><b class="text-look">{w.shortPathWhy}</b> {tr(card.shortPath.why)}</p>{/if}
      <p class="text-muted-foreground">{w.huntOnHead(card.hunt)} · {w.review(card.verdict)}</p>
      {#if card.notesLost}<p class="text-muted-foreground">{w.notesNotKept}</p>{/if}
      {#if card.notes.length > 0 && !decide}
        <ul>
          {#each card.notes as note, i (i)}<li class={['border-t border-l-4 py-2 pl-2.5', NOTE_TONES[note.cls]]}>{NOTE_MARK[note.cls]} {note.text}</li>{/each}
        </ul>
      {/if}
      {#if card.recommendation}<p class="bg-muted rounded-lg px-3 py-2"><b>{w.recommendation}</b> {card.recommendation}</p>{/if}
      {#if decide}<div class="mt-1">{@render decide()}</div>{/if}
    </div>
  {/if}
</CardRoot>
