<script lang="ts">
  import type { Snippet } from 'svelte';

  // The frame of a create dialog: a modal form that stays while it writes.
  let { title, busy, ready, error, missing = '', made = null, onsubmit, onclose, children }: {
    title: string; // the heading and the submit button
    busy: boolean;
    ready: boolean;
    error: string;
    missing?: string; // why Create is off, in words
    // Written, but not all of it: what happened and the one press left. The
    // form is gone, so nothing is written a second time.
    made?: { text: string; action: string; onact: () => void } | null;
    onsubmit: () => void;
    onclose: () => void;
    children: Snippet;
  } = $props();

  function submit(e: SubmitEvent) {
    e.preventDefault();
    if (!busy && ready && !made) onsubmit();
  }

  let dlg = $state<HTMLDialogElement>();
  function open(el: HTMLDialogElement) {
    dlg = el;
    el.showModal();
    // A phone's keyboard covers the page without resizing it: the dialog keeps
    // to what is left, so that every field and the button can be scrolled to.
    const vv = window.visualViewport;
    const fit = () => {
      el.style.setProperty('--vvh', `${vv!.height}px`);
      el.style.setProperty('--vvt', `${vv!.offsetTop}px`);
    };
    if (!vv) return;
    fit();
    vv.addEventListener('resize', fit);
    vv.addEventListener('scroll', fit);
    return {
      destroy() {
        vv.removeEventListener('resize', fit);
        vv.removeEventListener('scroll', fit);
      },
    };
  }
  // While the write runs the dialog stays: Chrome closes on a second Esc
  // whatever oncancel says, so it is opened again.
  const closed = () => (busy ? dlg!.showModal() : onclose());
  // A button that is disabled drops the focus to the page, where the page keys
  // would work again: the dialog takes it back.
  $effect(() => {
    void [busy, made];
    const a = document.activeElement as HTMLButtonElement | null;
    if (dlg && (a?.disabled || !dlg.contains(a) || a?.closest('[inert]'))) dlg.focus();
  });
</script>

<dialog class="modal create" tabindex="-1" use:open onclose={closed} oncancel={(e) => busy && e.preventDefault()} aria-label={title}>
  <form onsubmit={submit}>
    <h2>{title}</h2>
    {#if made}
      <p class="error" role="alert">{made.text}</p>
      <div class="actions">
        <button class="btn ghost" type="button" onclick={() => dlg!.close()}>Close</button>
        <button class="btn primary" type="button" onclick={made.onact}>{made.action}</button>
      </div>
    {:else}
      <!-- No letter is typed into a form that is about to go. -->
      <div class="fields" inert={busy}>{@render children()}</div>
      {#if error}<p class="error" role="alert">{error}</p>{/if}
      {#if missing}<p class="hint">Still missing: {missing}.</p>{/if}
      <div class="actions">
        <button class="btn ghost" type="button" disabled={busy} onclick={() => dlg!.close()}>Cancel</button>
        <button class="btn primary" type="submit" disabled={busy || !ready}>{title}</button>
      </div>
    {/if}
  </form>
</dialog>

<style>
  dialog.create { width: min(28rem, calc(100vw - 2rem)); max-height: calc(100dvh - 2rem); }
  form { display: grid; grid-template-columns: minmax(0, 1fr); gap: 10px; }
  h2 { margin: 0; }
  form :global(label) { display: grid; gap: 4px; font-size: 12px; font-weight: 500; }
  form :global(.field) { width: 100%; font-size: 14px; font-weight: 400; }
  form :global(textarea) { resize: vertical; }
  form :global(.hint) { margin: 0; font-size: 12px; font-weight: 400; color: var(--text2); overflow-wrap: anywhere; }
  .fields { display: contents; }
  /* iOS zooms into a field with smaller text than 16px. */
  @media (max-width: 759px) {
    dialog.create { margin-top: calc(var(--vvt, 0px) + 8px); margin-bottom: auto; max-height: calc(var(--vvh, 100dvh) - 16px); }
    form :global(.field) { min-height: 44px; font-size: 16px; }
  }
  .error { margin: 0; color: var(--err-t); overflow-wrap: anywhere; }
  .actions { display: flex; gap: 8px; justify-content: flex-end; }
</style>
