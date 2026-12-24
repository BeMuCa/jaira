<script lang="ts">
  import { Badge } from '@/shared/ui/badge';
  import * as Card from '@/shared/ui/card';
  import type { Message } from '../model/message';
  import { roundText } from '../model/waiting';

  // isAlert: it is read out at once, for what a press just came to or what
  // went wrong.
  let { message: m, isAlert = false }: { message: Message; isAlert?: boolean } = $props();

  // To the minute: with the seconds the head takes a second row on a phone.
  const minute = (iso: string) => new Date(iso).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
</script>

<Card.Root size="sm" class="tone-{m.said.look} my-2 gap-1.5 border-l-4 border-l-(--tone) px-(--card-spacing)" role={isAlert ? 'alert' : 'status'}>
  <p class="flex flex-wrap items-center gap-x-2 gap-y-0.5">
    <span class={['text-background grid size-6 shrink-0 place-items-center rounded-full bg-(--tone) font-bold', m.said.look === 'way' && 'motion-safe:animate-[spin_1.5s_linear_infinite]']} aria-hidden="true">{m.said.sign}</span>
    {#if m.ticket}<span><b class="font-mono">{m.ticket}</b>{#if m.round !== undefined}{` · ${roundText(m.round)}`}{/if}</span>{/if}
    <strong class="text-(--tone)">{m.said.head}</strong>
    {#if m.at}<time class="text-muted-foreground ml-auto text-sm" datetime={m.at}>{minute(m.at)}</time>{/if}
  </p>
  {#if m.from && m.to}<p class="flex flex-wrap items-center gap-1.5"><Badge variant="secondary">{m.from}</Badge> <span role="img" aria-label="to">→</span> <Badge variant="secondary">{m.to}</Badge></p>{/if}
  {#if m.said.line}<p class={m.said.isWarning ? 'font-semibold' : ''}>{#if m.said.isWarning}<span class="text-look" aria-hidden="true">{'⚠ '}</span>{/if}{m.said.line}</p>{/if}
  {#if m.details}<details><summary class="text-muted-foreground touch:py-2.5 text-sm">details</summary><p class="text-muted-foreground whitespace-pre-line select-text">{m.details}</p></details>{/if}
</Card.Root>
