<script lang="ts">
  import type { Message } from '../model/message';
  import { roundText } from '../model/waiting';

  // isAlert: it is read out at once, for what a press just came to or what
  // went wrong.
  let { message: m, isAlert = false }: { message: Message; isAlert?: boolean } = $props();

  // To the minute: with the seconds the head takes a second row on a phone.
  const minute = (iso: string) => new Date(iso).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
</script>

<div class="wait-card tone-{m.said.look}" role={isAlert ? 'alert' : 'status'}>
  <p class="head">
    <span class={['sign', m.said.look === 'way' && 'spin']} aria-hidden="true">{m.said.sign}</span>
    {#if m.ticket}<span><b class="mono">{m.ticket}</b>{#if m.round !== undefined}{` · ${roundText(m.round)}`}{/if}</span>{/if}
    <strong>{m.said.head}</strong>
    {#if m.at}<time class="muted" datetime={m.at}>{minute(m.at)}</time>{/if}
  </p>
  {#if m.from && m.to}<p class="way"><span class="lane">{m.from}</span> <span role="img" aria-label="to">→</span> <span class="lane">{m.to}</span></p>{/if}
  {#if m.said.line}<p class:warning={m.said.isWarning}>{#if m.said.isWarning}<span class="tone-look mark" aria-hidden="true">{'⚠ '}</span>{/if}{m.said.line}</p>{/if}
  {#if m.details}<details><summary class="muted">details</summary><p class="muted details">{m.details}</p></details>{/if}
</div>

<style>
  .head, .way { display: flex; flex-wrap: wrap; align-items: center; gap: 0.2rem 0.5rem; }
  .head strong, .mark { color: var(--tone); }
  .sign { flex: none; display: grid; place-items: center; width: 24px; height: 24px; border-radius: 99px; font-weight: 700; color: var(--surface); background: var(--tone); }
  .spin { animation: spin 1.5s linear infinite; }
  @media (prefers-reduced-motion: reduce) { .spin { animation: none; } }
  @keyframes spin { to { transform: rotate(1turn); } }
  time { margin-left: auto; font-size: 0.9rem; }
  .lane { padding: 0 0.45rem; border-radius: var(--r-in); background: var(--neutral); }
  .warning { font-weight: 600; }
  summary { padding: 0.5rem 0; cursor: pointer; }
  .details { white-space: pre-line; user-select: text; }
</style>
