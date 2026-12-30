<script lang="ts">
  import CheckIcon from '@lucide/svelte/icons/check';
  import { CHAT_QUESTION, type Notice } from '@/entities/message';
  import { AskerNote } from '@/features/close-questions';
  import { age, dateTime } from '@/shared/lib';
  import { Badge } from '@/shared/ui/badge';
  import { Button } from '@/shared/ui/button';
  import * as Card from '@/shared/ui/card';
  import { sectionsOf } from '../model/text';

  // answerAt: where a question of a chat is answered, undefined where this
  // address cannot. onclose settles one without an answer, for every session: done
  // would take it off this list alone.
  let { notices, answerAt, isClosing, onopen, ondone, onclose }: { notices: Notice[]; answerAt?: string; isClosing: boolean; onopen: (n: Notice) => void; ondone: (n: Notice) => void; onclose: (n: Notice) => void } = $props();

  // What leads nowhere else unfolds here.
  let unfolded = $state('');
  const leads = (n: Notice) => !!(n.person || n.ticket);
  function press(n: Notice) {
    if (!leads(n)) unfolded = unfolded === n.key ? '' : n.key;
    onopen(n);
  }
  const headOf = (n: Notice) => [n.handle, n.title].filter(Boolean).join(' ');
</script>

{#each sectionsOf(notices) as s (s.title)}
  <h2 class={['mt-4 mb-2 text-sm first:mt-0', !s.notices[0].your_move && 'text-muted-foreground']}>{s.title} <span class="text-muted-foreground font-normal">{s.notices.length}</span></h2>
  <ul class="grid gap-2">
    {#each s.notices as n (n.key)}
      {@const isOpen = unfolded === n.key}
      <li>
        <Card.Root size="sm" class={['flex-row items-start gap-1 pr-1.5 pl-(--card-spacing)', !n.read && 'border-l-look border-l-4', !n.your_move && 'text-muted-foreground']}>
          <button type="button" class="focus-visible:ring-ring/50 grid min-w-0 flex-1 gap-0.5 rounded-sm text-left outline-none focus-visible:ring-3" aria-expanded={leads(n) ? undefined : isOpen} onclick={() => press(n)}>
            <span class="text-muted-foreground flex flex-wrap items-center gap-x-2 text-sm">
              <span>{n.label}</span>{#if n.from}<span>{n.from}</span>{/if}
              {#if n.at}<time datetime={n.at} title={dateTime(n.at)}>{age(n.at)}</time>{/if}
              {#if !n.read}<Badge variant="outline" class="border-look text-look">new</Badge>{/if}
            </span>
            {#if headOf(n)}<strong class="font-semibold">{headOf(n)}</strong>{/if}
            {#if n.text}<span class={['whitespace-pre-line', !isOpen && 'line-clamp-3']}>{n.text}</span>{/if}
            {#if isOpen}
              {#if n.about}<span class="text-sm">about {n.about}</span>{/if}
              {#if n.branch}<span class="text-sm">branch {n.branch}</span>{/if}
              {#if n.commit}<span class="font-mono text-sm">{n.commit}</span>{/if}
            {/if}
          </button>
          {#if !n.chat}<Button variant="ghost" size="icon" aria-label="Done: {headOf(n) || `${n.label} from ${n.from}`}" title="Done: takes it off this list" onclick={() => ondone(n)}><CheckIcon /></Button>{/if}
        </Card.Root>
        {#if n.chat}
          <div class="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1 px-(--card-spacing,1rem)">
            <Button variant="outline" size="sm" disabled={isClosing} aria-label="Close without an answer: {headOf(n)}" onclick={() => onclose(n)}>Close without an answer</Button>
            <AskerNote question={n.chat} />
          </div>
        {/if}
        {#if isOpen && n.kind === CHAT_QUESTION}
          <div class="mt-1 mb-2 grid gap-1 px-(--card-spacing,1rem)">
            {#if n.options?.length}<ul class="list-disc pl-5">{#each n.options as o, i (i)}<li class="whitespace-pre-line">{o}</li>{/each}</ul>{/if}
            {#if answerAt}<p><a class="text-back touch:min-h-11 inline-flex items-center underline" href={answerAt}>Answer under Waiting</a></p>
            {:else}<p class="text-muted-foreground">Answer it in the chat on the computer, or under Waiting on a registered device.</p>{/if}
          </div>
        {/if}
      </li>
    {/each}
  </ul>
{:else}<p class="text-muted-foreground px-4 py-12 text-center">Nothing waiting for you.</p>{/each}
