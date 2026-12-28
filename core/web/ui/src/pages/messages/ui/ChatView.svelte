<script lang="ts">
  import { tick, untrack } from 'svelte';
  import ArrowLeftIcon from '@lucide/svelte/icons/arrow-left';
  import type { Person, Ref, Talk } from '@/entities/message';
  import { dateTime } from '@/shared/lib';
  import { Badge } from '@/shared/ui/badge';
  import { Button } from '@/shared/ui/button';
  import { Textarea } from '@/shared/ui/textarea';
  import { piecesOf } from '../model/text';

  // person is whose conversation is open, '' for none; talk is undefined until it
  // was read. typed is the text to them that is not sent.
  let { people, person, talk, typed, isSending, outcome, onchoose, ontype, onsend, onref }: {
    people: Person[]; person: string; talk?: Talk; typed: string; isSending: boolean; outcome?: { text: string; isProblem: boolean };
    onchoose: (id: string) => void; ontype: (text: string) => void; onsend: () => void; onref: (r: Ref) => void;
  } = $props();

  const other = $derived(people.find((p) => p.id === person));
  const id = $props.id();
  const NEAR_PX = 48;

  // The newest message is in view when a conversation opens, when one is sent, and
  // when one comes while the end is on screen: whoever reads further up stays there.
  let list = $state<HTMLElement>();
  let end = $state<HTMLElement>();
  const newest = $derived(talk?.lines.length ? `${talk.with} ${talk.lines.length} ${talk.lines.at(-1)!.at ?? ''}` : '');
  let shownOf = '';
  $effect.pre(() => {
    if (newest === '') return;
    untrack(() => {
      const isOther = shownOf !== talk!.with;
      shownOf = talk!.with;
      const bottom = Math.min(innerHeight, list?.getBoundingClientRect().bottom ?? 0);
      const isAtEnd = !!end && end.getBoundingClientRect().top <= bottom + NEAR_PX;
      if (isOther || isAtEnd || talk!.lines.at(-1)!.out) void tick().then(() => end?.scrollIntoView({ block: 'nearest' }));
    });
  });
  function key(e: KeyboardEvent) {
    if (e.key !== 'Enter' || !(e.ctrlKey || e.metaKey) || e.isComposing) return;
    e.preventDefault();
    onsend();
  }
</script>

<div class="grid gap-4 md:grid-cols-[14rem_minmax(0,1fr)]">
  <!-- On a phone the people or the conversation, side by side on a computer. -->
  <ul class={['grid content-start gap-1', person && 'max-md:hidden']} aria-label="People">
    {#each people as p (p.id)}
      <li><button type="button" aria-current={p.id === person ? 'true' : undefined} onclick={() => onchoose(p.id)}
        class={['hover:bg-accent aria-[current]:bg-accent focus-visible:ring-ring/50 touch:min-h-11 flex min-h-9 w-full items-center gap-2 rounded-lg px-3 text-left outline-none focus-visible:ring-3', !p.talked && 'text-muted-foreground']}>
        <span class="min-w-0 flex-1">{p.name}</span>
        {#if p.unread > 0}<Badge><span aria-hidden="true">{p.unread}</span><span class="sr-only">{p.unread} unread</span></Badge>{/if}
      </button></li>
    {:else}<li class="text-muted-foreground">Nobody else is active in this repository yet.</li>{/each}
  </ul>

  {#if person}
    <section class="grid min-w-0 content-start gap-3" aria-label="Conversation">
      <div class="flex items-center gap-1">
        <Button variant="ghost" size="icon" class="md:hidden" aria-label="Back to the people" onclick={() => onchoose('')}><ArrowLeftIcon /></Button>
        <h2>{other?.name ?? 'This person is not on the board any more'}</h2>
      </div>
      {#if talk}
        <ol bind:this={list} class="grid gap-2 md:max-h-[55dvh] md:overflow-y-auto">
          {#each talk.lines as l, i (i)}
            <li class={['grid max-w-[85%] gap-0.5 rounded-lg px-3 py-2', l.out ? 'bg-accent justify-self-end' : 'justify-self-start border']}>
              <span class="text-muted-foreground text-xs">{l.out ? 'You' : l.from}{#if l.at}{' · '}<time datetime={l.at}>{dateTime(l.at)}</time>{/if}{#if l.about}{' · '}about {l.about}{/if}</span>
              <!-- Text and buttons only: nothing a message holds is ever markup. -->
              <p class="whitespace-pre-wrap">{#each piecesOf(l.text, l.refs) as piece, j (j)}{@const ref = piece.ref}{#if ref}<button type="button" class="text-back focus-visible:ring-ring/50 rounded-sm underline outline-none focus-visible:ring-3" title={ref.label} onclick={() => onref(ref)}>{piece.text}</button>{:else}{piece.text}{/if}{/each}</p>
            </li>
          {:else}<li class="text-muted-foreground">No messages with this person yet.</li>{/each}
          <li bind:this={end} aria-hidden="true"></li>
        </ol>
        {#if talk.blocked}<p class="border-look rounded-lg border px-3 py-2" role="status">{talk.blocked}</p>{/if}
        <form class="grid gap-2" onsubmit={(e) => { e.preventDefault(); onsend(); }}>
          <label class="sr-only" for="{id}-text">Message to {other?.name}</label>
          <Textarea id="{id}-text" rows={3} value={typed} disabled={isSending} placeholder="Message to {other?.name}. @ and a ticket, milestone or person links it." oninput={(e) => ontype(e.currentTarget.value)} onkeydown={key} />
          <div class="flex flex-wrap items-center gap-3">
            <Button type="submit" disabled={isSending || !!talk.blocked || typed.trim() === ''}>{isSending ? 'Sending…' : 'Send'}</Button>
            <span class="text-muted-foreground text-sm">Encrypted for {other?.name} and you</span>
          </div>
        </form>
      {:else if other}<p class="text-muted-foreground">Loading…</p>{/if}
      <p class={['whitespace-pre-line empty:hidden', outcome?.isProblem && 'text-destructive']} role={outcome?.isProblem ? 'alert' : 'status'}>{outcome?.text ?? ''}</p>
    </section>
  {:else if people.length > 0}<p class="text-muted-foreground max-md:hidden">Choose somebody to read and write.</p>{/if}
</div>
