<script lang="ts">
  import type { OpenQuestion } from '@/entities/message';
  import { dateTime } from '@/shared/lib';
  import { olderThanADay } from '../model/close';
  import AskerNote from './AskerNote.svelte';

  // now is on the computer's clock.
  let { questions, now, isBusy, onclose }: { questions: readonly OpenQuestion[]; now: number; isBusy: boolean; onclose: (all: OpenQuestion[]) => void } = $props();

  let dlg = $state<HTMLDialogElement>();
  // As they were when the dialog opened: what is confirmed is what was read.
  let shown = $state.raw<readonly OpenQuestion[]>([]);
  let picked = $state<string[]>([]);

  function open() {
    shown = questions;
    picked = olderThanADay(shown, now);
    dlg!.showModal();
  }
  function confirm() {
    if (!dlg!.open || picked.length === 0) return;
    dlg!.close();
    onclose(shown.filter((q) => picked.includes(q.file)));
  }
</script>

{#if questions.length > 0}
  <button class="btn several" disabled={isBusy} onclick={open}>{isBusy ? 'Closing…' : `Close several questions… (${questions.length} open)`}</button>
{/if}

<dialog class="modal" bind:this={dlg} aria-label="Close questions without an answer?">
  <h2>Close questions without an answer?</h2>
  <p>No session gets an answer. The questions ticked here leave this page, <code>jaira board</code>, <code>jaira inbox</code> and the cockpit.</p>
  <div class="row">
    <button class="btn" onclick={() => (picked = olderThanADay(shown, now))}>Older than a day</button>
    <button class="btn" onclick={() => (picked = shown.map((q) => q.file))}>All</button>
    <button class="btn" onclick={() => (picked = [])}>None</button>
  </div>
  <ul>
    {#each shown as q (q.file)}
      <li><label>
        <input type="checkbox" value={q.file} bind:group={picked} />
        <span class="what">
          <span class="sub">{#if q.ticket}<b>{q.ticket}</b>{/if}{#if q.asked}<time datetime={q.asked}>{dateTime(q.asked)}</time>{/if}</span>
          <span>{q.question}</span>
          <AskerNote question={q} />
        </span>
      </label></li>
    {/each}
  </ul>
  <div class="row end">
    <button class="btn ghost" onclick={() => dlg!.close()}>Cancel</button>
    <button class="btn primary" disabled={picked.length === 0} onclick={confirm}>{picked.length === 1 ? 'Close 1 question' : `Close ${picked.length} questions`}</button>
  </div>
</dialog>

<style>
  .several { margin-bottom: 0.75rem; }
  dialog { width: min(36rem, calc(100vw - 2rem)); max-height: calc(100dvh - 2rem); overflow-wrap: anywhere; }
  h2 { margin: 0 0 0.6rem; }
  p { margin: 0 0 0.6rem; }
  ul { list-style: none; margin: 0.75rem 0; padding: 0; display: grid; gap: 8px; }
  label { display: flex; align-items: flex-start; gap: 10px; }
  input { flex: none; width: 18px; height: 18px; margin: 2px 0 0; }
  .what { display: grid; min-width: 0; }
  .sub { display: flex; flex-wrap: wrap; gap: 0 12px; font-size: 12px; color: var(--text2); }
  .sub b { font-family: var(--mono); color: var(--text); }
  .row { display: flex; flex-wrap: wrap; gap: 8px; }
  .end { justify-content: flex-end; }
  @media (max-width: 759px) {
    label { min-height: 44px; }
  }
</style>
