<script lang="ts">
  import { CHAT_QUESTION, type Notice } from '@/entities/message';
  import { AskerNote } from '@/features/close-questions';
  import { age, dateTime } from '@/shared/lib';
  import Icon from '@/shared/ui/Icon.svelte';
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
  <section class="group" aria-label={s.title}>
    <h3 class:quiet={!s.notices[0].your_move}>{s.title} <span class="count">{s.notices.length}</span></h3>
    <ul>
      {#each s.notices as n (n.key)}
        {@const isOpen = unfolded === n.key}
        <li class="notice" class:new={!n.read}>
          <button class="body" class:quiet={!n.your_move} aria-expanded={leads(n) ? undefined : isOpen} onclick={() => press(n)}>
            <span class="sub">
              <span>{n.label}</span>{#if n.from}<span>{n.from}</span>{/if}
              {#if n.at}<time datetime={n.at} title={dateTime(n.at)}>{age(n.at)}</time>{/if}
              {#if !n.read}<span class="badge orange">new</span>{/if}
            </span>
            {#if headOf(n)}<strong>{headOf(n)}</strong>{/if}
            {#if n.text}<span class="text" class:cut={!isOpen}>{n.text}</span>{/if}
            {#if isOpen}
              {#if n.about}<span class="sub">about {n.about}</span>{/if}
              {#if n.branch}<span class="sub">branch {n.branch}</span>{/if}
              {#if n.commit}<span class="sub mono">{n.commit}</span>{/if}
            {/if}
          </button>
          {#if !n.chat}<button class="btn ghost ico" aria-label="Done: {headOf(n) || `${n.label} from ${n.from}`}" title="Done: takes it off this list" onclick={() => ondone(n)}><Icon name="check" /></button>{/if}
          {#if n.chat}
            <div class="close">
              <button class="btn" disabled={isClosing} aria-label="Close without an answer: {headOf(n)}" onclick={() => onclose(n)}>Close without an answer</button>
              <AskerNote question={n.chat} />
            </div>
          {/if}
          {#if isOpen && n.kind === CHAT_QUESTION}
            <div class="answer">
              {#if n.options?.length}<ul class="options">{#each n.options as o, i (i)}<li>{o}</li>{/each}</ul>{/if}
              {#if answerAt}<a class="btn" href={answerAt}>Answer under Waiting</a>
              {:else}<p class="muted">Answer it in the chat on the computer, or under Waiting on a registered device.</p>{/if}
            </div>
          {/if}
        </li>
      {/each}
    </ul>
  </section>
{:else}<p class="muted">Nothing waiting for you.</p>{/each}

<style>
  .group { width: 100%; }
  h3 { margin: 8px 0; }
  .count { color: var(--text2); font-weight: 400; }
  .quiet { color: var(--text2); }
  .group > ul { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: 8px; }
  .notice {
    display: grid; grid-template-columns: minmax(0, 1fr) auto; align-items: start; gap: 4px; padding: 8px 6px 8px 12px;
    border-radius: var(--r-box); background: var(--surface); box-shadow: 0 0 0 1px var(--line); border-left: 4px solid transparent;
  }
  .notice.new { border-left-color: var(--orange); }
  .body { display: flex; flex-direction: column; gap: 2px; min-width: 0; padding: 0; border: 0; background: none; text-align: start; }
  strong { font-weight: 600; }
  .sub { display: flex; flex-wrap: wrap; align-items: center; gap: 0 8px; font-size: 12px; color: var(--text2); }
  .mono { font-family: var(--mono); }
  .text { white-space: pre-line; }
  .text.cut { display: -webkit-box; -webkit-box-orient: vertical; -webkit-line-clamp: 3; line-clamp: 3; overflow: hidden; }
  .answer .btn { text-decoration: none; }
  .answer { grid-column: 1 / -1; display: flex; flex-direction: column; align-items: flex-start; gap: 8px; }
  .close { grid-column: 1 / -1; display: flex; flex-wrap: wrap; align-items: center; gap: 4px 12px; }
  .options { margin: 0; padding-left: 20px; }
  .options li { white-space: pre-line; }
</style>
