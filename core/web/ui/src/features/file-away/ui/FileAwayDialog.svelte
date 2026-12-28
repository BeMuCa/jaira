<script lang="ts">
  // The question, then what was done. Everything of the server is drawn as text.
  import { handleOf } from '@/entities/ticket';
  import { draftsOf, offerRestore } from '@/features/edit-ticket';
  import { message } from '@/shared/lib/message';
  import { pushFailure } from '@/shared/lib/push';
  import { postFileAway, type Filed } from '../api/file';
  import { fileAway } from '../model/form.svelte';

  let { onlogbook, ondone }: {
    onlogbook: (repo: string, board: string) => void;
    ondone: () => void; // something was written
  } = $props();

  // The dialog is mounted per question.
  const q = fileAway.ask!;
  let busy = $state(false);
  let error = $state('');
  let done = $state<Filed | null>(null);
  let dlg = $state<HTMLDialogElement>();
  $effect(() => dlg?.showModal());
  // The pressed button leaves with the question: the dialog takes the focus back.
  $effect(() => {
    if (done) dlg?.querySelector<HTMLElement>('button')?.focus();
  });

  // Typed text would be left behind on a ticket that leaves the board.
  const unsaved = $derived(q.ids.filter((id) => draftsOf(q.repo, id).length).map(handleOf));
  const n = q.ids.length;

  async function file() {
    busy = true;
    error = '';
    try {
      const answer = await postFileAway(q.repo, q.board, q.ids);
      ondone();
      const { filed } = answer;
      if (filed.length) {
        const what = filed.length === 1 ? `${filed[0].handle} is` : `${filed.length} tickets are`;
        offerRestore(q.repo, filed, `${what} in the logbook`, [{ label: 'Open logbook', run: () => onlogbook(q.repo, q.board) }]);
      }
      // The toast tells a clean result; anything more stays in the dialog.
      if (!filed.length || answer.kept.length || pushFailure(answer) || answer.not_queued) done = answer;
      else dlg?.close();
    } catch (e) {
      error = message(e);
    } finally {
      busy = false;
    }
  }
</script>

<!-- The request cannot be taken back, so the dialog that reports it stays: a
     second Esc closes a dialog whatever oncancel says, hence the reopening. -->
<dialog class="modal" bind:this={dlg} oncancel={(e) => busy && e.preventDefault()} onclose={() => (busy ? dlg?.showModal() : (fileAway.ask = null))} aria-labelledby="file-away-title">
  {#if done}
    <div role="status"><h2 id="file-away-title">{done.filed.length} filed in the logbook</h2></div>
    {#if done.kept.length}
      <p>Kept on the board:</p>
      <ul>{#each done.kept as line}<li>{line}</li>{/each}</ul>
    {/if}
    {#if pushFailure(done)}<p class="error" role="alert">Saved here, not pushed yet: {pushFailure(done)}</p>{/if}
    {#if done.not_queued}<p class="error" role="alert">{done.not_queued}</p>{/if}
    <div class="actions">
      <button class="btn" onclick={() => dlg?.close()}>Close</button>
      <button class="btn primary" onclick={() => { onlogbook(q.repo, q.board); dlg?.close(); }}>Open logbook</button>
    </div>
  {:else}
    <h2 id="file-away-title">File away {n} finished {n === 1 ? 'ticket' : 'tickets'}?</h2>
    <p>They leave {q.name} for the logbook. Each can be restored from there.</p>
    {#if q.hidden}<p class="muted">The filter hides {q.hidden} of them. They are filed too.</p>{/if}
    {#if unsaved.length}<p class="error" role="alert">Unsaved text on {unsaved.join(', ')}. Save or discard it first.</p>{/if}
    {#if error}<p class="error" role="alert">{error}</p>{/if}
    <div class="actions">
      <button class="btn" disabled={busy} onclick={() => dlg?.close()}>Cancel</button>
      <button class="btn primary" disabled={busy || unsaved.length > 0} onclick={file}>File away</button>
    </div>
  {/if}
</dialog>

<style>
  dialog { width: min(28rem, calc(100vw - 2rem)); overflow-wrap: anywhere; }
  p { margin: 0 0 0.6rem; }
  ul { margin: 0 0 0.6rem; padding-left: 1.1rem; }
  .muted { color: var(--text2); }
  .error { color: var(--err-t); }
  .actions { display: flex; gap: 0.5rem; justify-content: flex-end; flex-wrap: wrap; }
</style>
