<script lang="ts">
  import type { Message } from '../model/message';
  import { roundText } from '../model/waiting';

  // isAlert: it is read out at once, for what a press just came to or what
  // went wrong.
  let { message: m, isAlert = false }: { message: Message; isAlert?: boolean } = $props();

  // To the minute: with the seconds the head takes a second row on a phone.
  const minute = (iso: string) => new Date(iso).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
</script>

<div class="message {m.said.look}" role={isAlert ? 'alert' : 'status'}>
  <p class="head">
    <span class="sign" aria-hidden="true">{m.said.sign}</span>
    {#if m.ticket}<span class="ticket"><b>{m.ticket}</b>{#if m.round !== undefined}{` · ${roundText(m.round)}`}{/if}</span>{/if}
    <strong>{m.said.head}</strong>
    {#if m.at}<time datetime={m.at}>{minute(m.at)}</time>{/if}
  </p>
  {#if m.from && m.to}<p class="way"><span>{m.from}</span> <span class="arrow" aria-label="to">→</span> <span>{m.to}</span></p>{/if}
  {#if m.said.line}<p class="line" class:warning={m.said.isWarning}>{#if m.said.isWarning}<span aria-hidden="true">{'⚠ '}</span>{/if}{m.said.line}</p>{/if}
  {#if m.details}<details><summary>details</summary><p>{m.details}</p></details>{/if}
</div>

<style>
  .message { margin: 0.5rem 0; padding: 0.6rem 0.75rem 0; background: var(--panel); border: 1px solid var(--line); border-left: 5px solid var(--look); border-radius: 12px; overflow-wrap: anywhere; }
  .message:not(:has(details)) { padding-bottom: 0.6rem; }
  .way { --look: var(--muted); }
  .good { --look: var(--ok); }
  .back { --look: var(--accent); }
  .look { --look: var(--waiting); }
  .bad, .unsure { --look: var(--error); }
  p { margin: 0; }
  .head { display: flex; flex-wrap: wrap; align-items: center; gap: 0.1rem 0.5rem; }
  .sign { flex: none; width: 1.5rem; height: 1.5rem; line-height: 1.5rem; text-align: center; font-weight: 700; color: var(--bg); background: var(--look); border-radius: 50%; }
  .message.way .sign { animation: turn 1.5s linear infinite; }
  @keyframes turn { to { transform: rotate(1turn); } }
  @media (prefers-reduced-motion: reduce) { .message.way .sign { animation: none; } }
  .ticket b { font-family: ui-monospace, monospace; }
  strong { color: var(--look); }
  time { margin-left: auto; color: var(--muted); font-size: 0.95rem; }
  p.way { display: flex; flex-wrap: wrap; align-items: center; gap: 0.4rem; margin-top: 0.4rem; }
  p.way span:not(.arrow) { padding: 0.1rem 0.6rem; background: var(--track); border-radius: 999px; font-size: 0.95rem; }
  .line { margin-top: 0.4rem; }
  .warning span { color: var(--waiting); }
  .warning { font-weight: 600; }
  summary { display: flex; align-items: center; min-height: 44px; color: var(--muted); font-size: 0.95rem; cursor: pointer; }
  summary::before { content: '▸'; margin-right: 0.4rem; }
  details[open] summary::before { content: '▾'; }
  summary::-webkit-details-marker { display: none; }
  summary:focus-visible { outline: 3px solid var(--accent); outline-offset: 2px; }
  details p { padding-bottom: 0.6rem; color: var(--muted); white-space: pre-line; user-select: text; }
</style>
