<script lang="ts">
  import type { OpenQuestion } from '@/entities/message';
  import { dateTime } from '@/shared/lib';
  import { Button } from '@/shared/ui/button';
  import * as Dialog from '@/shared/ui/dialog';
  import { olderThanADay } from '../model/close';
  import AskerNote from './AskerNote.svelte';

  // now is on the computer's clock.
  let { questions, now, isBusy, onclose }: { questions: readonly OpenQuestion[]; now: number; isBusy: boolean; onclose: (all: OpenQuestion[]) => void } = $props();

  let isOpen = $state(false);
  // As they were when the dialog opened: what is confirmed is what was read.
  let shown = $state.raw<readonly OpenQuestion[]>([]);
  let picked = $state<string[]>([]);

  function open() {
    shown = questions;
    picked = olderThanADay(shown, now);
    isOpen = true;
  }
  function confirm() {
    // Once: the button can still be pressed while the dialog fades out.
    if (!isOpen || picked.length === 0) return;
    isOpen = false;
    onclose(shown.filter((q) => picked.includes(q.file)));
  }
</script>

{#if questions.length > 0}
  <Button variant="outline" disabled={isBusy} onclick={open}>{isBusy ? 'Closing…' : `Close several questions… (${questions.length} open)`}</Button>
{/if}

<Dialog.Root bind:open={isOpen}>
  <Dialog.Content showCloseButton={false} class="grid-cols-1 sm:max-w-xl">
    <Dialog.Title>Close questions without an answer?</Dialog.Title>
    <p>No session gets an answer. The questions ticked here leave this page, <code>jaira board</code>, <code>jaira inbox</code> and the cockpit.</p>
    <div class="flex flex-wrap gap-2">
      <Button variant="outline" size="sm" onclick={() => (picked = olderThanADay(shown, now))}>Older than a day</Button>
      <Button variant="outline" size="sm" onclick={() => (picked = shown.map((q) => q.file))}>All</Button>
      <Button variant="outline" size="sm" onclick={() => (picked = [])}>None</Button>
    </div>
    <ul class="grid gap-2">
      {#each shown as q (q.file)}
        <li><label class="touch:min-h-11 flex items-start gap-3">
          <input type="checkbox" class="mt-1 size-4 shrink-0" value={q.file} bind:group={picked} />
          <span class="min-w-0">
            <span class="text-muted-foreground flex flex-wrap gap-x-3 text-sm">{#if q.ticket}<b class="text-foreground font-mono">{q.ticket}</b>{/if}{#if q.asked}<time datetime={q.asked}>{dateTime(q.asked)}</time>{/if}</span>
            <span class="break-words">{q.question}</span>
            <AskerNote question={q} />
          </span>
        </label></li>
      {/each}
    </ul>
    <Dialog.Footer>
      <Button variant="outline" onclick={() => (isOpen = false)}>Cancel</Button>
      <Button disabled={picked.length === 0} onclick={confirm}>{picked.length === 1 ? 'Close 1 question' : `Close ${picked.length} questions`}</Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>
