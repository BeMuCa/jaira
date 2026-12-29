<script lang="ts">
  import { tick, untrack } from 'svelte';
  import type { Person, Ref, Talk } from '@/entities/message';
  import { dateTime } from '@/shared/lib';
  import Icon from '@/shared/ui/Icon.svelte';
  import { piecesOf } from '../model/text';

  // person is whose conversation is open, '' for none; talk is undefined until it
  // was read. typed is the text to them that is not sent.
  let { people, person, talk, typed, isSending, outcome, onchoose, ontype, onsend, onref }: {
    people: Person[]; person: string; talk?: Talk; typed: string; isSending: boolean; outcome?: { text: string; isProblem: boolean };
    onchoose: (id: string) => void; ontype: (text: string) => void; onsend: () => void; onref: (r: Ref) => void;
  } = $props();

  const other = $derived(people.find((p) => p.id === person));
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

<div class="chat" class:open={person !== ''}>
  <!-- On a phone the people or the conversation, side by side on a computer. -->
  <ul class="people" aria-label="People">
    {#each people as p (p.id)}
      <li><button class="person" class:quiet={!p.talked} aria-current={p.id === person ? 'true' : undefined} onclick={() => onchoose(p.id)}>
        <span class="name">{p.name}</span>
        {#if p.unread > 0}<span class="badge orange" role="img" aria-label="{p.unread} unread">{p.unread}</span>{/if}
      </button></li>
    {:else}<li class="muted">Nobody else is active in this repository yet.</li>{/each}
  </ul>

  {#if person}
    <section class="talk" aria-label="Conversation">
      <div class="head">
        <button class="btn ghost ico back" aria-label="Back to the people" onclick={() => onchoose('')}><Icon name="back" /></button>
        <h2>{other?.name ?? 'This person is not on the board any more'}</h2>
      </div>
      {#if talk}
        <ol bind:this={list} class="lines">
          {#each talk.lines as l, i (i)}
            <li class="line" class:out={l.out}>
              <span class="sub">{l.out ? 'You' : l.from}{#if l.at}{' · '}<time datetime={l.at}>{dateTime(l.at)}</time>{/if}{#if l.about}{' · '}about {l.about}{/if}</span>
              <!-- Text and buttons only: nothing a message holds is ever markup. -->
              <p class="text">{#each piecesOf(l.text, l.refs) as piece, j (j)}{@const ref = piece.ref}{#if ref}<button class="ref" title={ref.label} onclick={() => onref(ref)}>{piece.text}</button>{:else}{piece.text}{/if}{/each}</p>
            </li>
          {:else}<li class="muted">No messages with this person yet.</li>{/each}
          <li bind:this={end} aria-hidden="true"></li>
        </ol>
        {#if talk.blocked}<p class="blocked" role="status">{talk.blocked}</p>{/if}
        <form onsubmit={(e) => { e.preventDefault(); onsend(); }}>
          <textarea class="field" rows="3" aria-label="Message to {other?.name}" value={typed} disabled={isSending}
            placeholder="Message to {other?.name}. @ and a ticket, milestone or person links it." oninput={(e) => ontype(e.currentTarget.value)} onkeydown={key}></textarea>
          <div class="send">
            <button class="btn primary" disabled={isSending || !!talk.blocked || typed.trim() === ''}>{isSending ? 'Sending…' : 'Send'}</button>
            <span class="sub">Encrypted for {other?.name} and you</span>
          </div>
        </form>
      {:else if other}<p class="muted">Loading…</p>{/if}
      <p class="outcome" class:error={outcome?.isProblem} role={outcome?.isProblem ? 'alert' : 'status'}>{outcome?.text ?? ''}</p>
    </section>
  {:else if people.length > 0}<p class="muted hint">Choose somebody to read and write.</p>{/if}
</div>

<style>
  .chat { width: 100%; display: grid; grid-template-columns: 14rem minmax(0, 1fr); align-items: start; gap: 20px; }
  .people, .lines { list-style: none; margin: 0; padding: 0; }
  .person {
    display: flex; align-items: center; gap: 8px; width: 100%; min-height: 32px; padding: 0 8px; border: 0; border-radius: var(--r-el);
    background: none; text-align: start; transition: background-color var(--fast);
  }
  .person:hover { background: var(--hover); }
  .person[aria-current] { background: var(--neutral); font-weight: 600; }
  .person.quiet { color: var(--text2); }
  .name { flex: 1; min-width: 0; }
  .talk { display: flex; flex-direction: column; gap: 12px; min-width: 0; }
  .head { display: flex; align-items: center; gap: 4px; }
  h2 { margin: 0; }
  .back { display: none; }
  .lines { display: flex; flex-direction: column; gap: 8px; max-height: 55dvh; overflow-y: auto; padding: 1px; }
  .line { align-self: flex-start; max-width: 85%; padding: 8px 12px; border-radius: var(--r-box); background: var(--surface); box-shadow: 0 0 0 1px var(--line); }
  .line.out { align-self: flex-end; background: var(--neutral); box-shadow: none; }
  .sub { font-size: 12px; color: var(--text2); }
  .text { white-space: pre-wrap; }
  .ref { display: inline; padding: 0; border: 0; background: none; color: var(--info-t); text-decoration: underline; }
  .blocked { padding: 8px 12px; border-radius: var(--r-el); background: var(--b-orange); color: var(--t-orange); }
  form { display: flex; flex-direction: column; gap: 8px; }
  textarea { width: 100%; resize: vertical; }
  .send { display: flex; flex-wrap: wrap; align-items: center; gap: 12px; }
  .outcome { white-space: pre-line; }
  .outcome:empty { display: none; }
  @media (max-width: 759px) {
    .chat { grid-template-columns: minmax(0, 1fr); }
    .chat.open .people, .hint { display: none; }
    .back { display: inline-flex; }
    .person { min-height: 44px; }
    .lines { max-height: none; }
    /* iOS zooms into a field with smaller text than 16px. */
    textarea { font-size: 16px; }
  }
</style>
