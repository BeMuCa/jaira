<script lang="ts">
  // What moves a ticket on or off the board: Move at the bottom, the rest under
  // "...". Each is offered where the API takes it.
  import type { FullTicket } from '@/entities/ticket';
  import type { BoardData } from '@/entities/board';
  import { busyOf, closing, draftOf, keyOf, offerRestore, post, raiseFollowUp, readOnly, refusalOf, takes } from '@/features/edit-ticket';
  import { draggable, move, openPicker, overlay } from '@/features/move-ticket';
  import Icon from '@/shared/ui/Icon.svelte';

  let { repo, ticket, data, open = $bindable(false), onask, mkey }: {
    repo: string;
    ticket: FullTicket;
    data: BoardData | null;
    open?: boolean;
    onask: (kind: 'reject' | 'delete') => void;
    mkey: boolean;
  } = $props();

  const p = $derived(ticket.panel);
  const id = $derived(ticket.id);
  const busy = (name: string) => busyOf(repo, id, name);
  const errors = $derived(['archive', 'logbook', 'restore'].map((n) => refusalOf(repo, id, n)).filter(Boolean));

  // Move takes the card the board on screen shows, so never one out of sight.
  const shown = $derived(data ? overlay(data, move.pending) : null);
  const movable = $derived(!!shown && takes(ticket, 'move') && draggable(shown, move.pending).has(id));
  // A ticket on its ref is decided in the box above; Move and dragging stay off.
  const why = $derived(movable ? '' : readOnly(ticket) || 'Not on the board on screen');

  const follows = $derived(!!p.follow_up && takes(ticket, 'follow-up') && !draftOf(repo, id, keyOf({ kind: 'new', name: 'follow-up:open' })));
  const any = $derived(follows || takes(ticket, 'archive') || takes(ticket, 'restore') || takes(ticket, 'reject') || takes(ticket, 'delete'));

  // repo, id and handle are those at the click: the panel may show another ticket
  // by the time the write lands.
  async function leave(name: 'logbook' | 'archive') {
    const [at, t] = [repo, { id, handle: ticket.handle }];
    const where = name === 'logbook' ? 'is in the logbook' : 'is archived';
    if (await closing(at, t.id, name, `/${name}`)) offerRestore(at, [t], `${t.handle} ${where}`);
  }

  let menu = $state<HTMLElement>();
  let more = $state<HTMLButtonElement>();
  function shut() {
    open = false;
    more?.focus();
  }
  // Before the panel's own Esc, which would close the panel with the menu open.
  function escape(e: KeyboardEvent) {
    if (!open || e.key !== 'Escape') return;
    e.preventDefault();
    shut();
  }
  function beside(e: PointerEvent) {
    if (open && !menu?.contains(e.target as Node)) open = false;
  }
  // The button keeps the focus, so a dialog gives it back to something there.
  const pick = (run: () => void) => () => {
    shut();
    run();
  };
</script>

<svelte:window onkeydowncapture={escape} onpointerdown={beside} />

{#each errors as e}<p class="err" role="alert">{e}</p>{/each}
<div class="foot" role="group" aria-label="Actions">
  <button class="btn" disabled={!movable} title={why || (mkey ? 'Move (m)' : 'Move')} onclick={() => shown && openPicker(shown.tickets, [id])}>
    Move{#if mkey}<span class="kbd" aria-hidden="true">m</span>{/if}
  </button>
  {#if why}<span class="why">{why}</span>{/if}
  <span class="grow"></span>
  {#if any}
    <div class="anchor" bind:this={menu}>
      <button class="btn ghost ico" bind:this={more} aria-label="More actions" aria-expanded={open} onclick={() => (open = !open)}>
        <Icon name="more" size={20} />
      </button>
      {#if open}
        <div class="pop">
          {#if follows}<button onclick={pick(() => raiseFollowUp(repo, ticket))}>Raise follow-up</button>{/if}
          {#if takes(ticket, 'restore')}
            <button disabled={busy('restore')} onclick={pick(() => post(repo, id, 'restore', '/restore'))}>Restore</button>
          {/if}
          {#if p.terminal && takes(ticket, 'archive')}
            <button disabled={busy('logbook')} onclick={pick(() => leave('logbook'))}>File away</button>
          {/if}
          {#if takes(ticket, 'archive')}
            <button disabled={busy('archive')} onclick={pick(() => leave('archive'))}>Archive</button>
          {/if}
          {#if takes(ticket, 'reject')}<button onclick={pick(() => onask('reject'))}>Reject…</button>{/if}
          {#if takes(ticket, 'delete')}<button class="bad" onclick={pick(() => onask('delete'))}>Delete…</button>{/if}
        </div>
      {/if}
    </div>
  {/if}
</div>

<style>
  .foot { display: flex; align-items: center; gap: 8px; padding: 12px 20px; border-top: 1px solid var(--line); flex: none; }
  .why { font-size: 12px; color: var(--text2); min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .grow { flex: 1; }
  .anchor { position: relative; }
  .pop {
    position: absolute; bottom: calc(100% + 6px); right: 0; z-index: 30; width: 220px; padding: 8px;
    display: flex; flex-direction: column; border-radius: var(--r-box); background: var(--pop); box-shadow: var(--sh-high);
  }
  .pop button { display: flex; align-items: center; min-height: 32px; padding: 6px 8px; border: 0; border-radius: var(--r-in); background: none; text-align: left; }
  .pop button:hover { background: var(--hover); }
  .pop button.bad { color: var(--err-t); }
  .err { color: var(--err-t); font-size: 0.85rem; margin: 0; padding: 4px 20px; overflow-wrap: anywhere; flex: none; }
  @media (max-width: 759px) {
    .pop button { min-height: 44px; }
    .foot { padding: 8px 16px; }
  }
</style>
