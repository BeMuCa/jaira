<script lang="ts">
  // The assignee of a page opened through --allow-host: read, and written with
  // the signature of a registered phone.
  import { onMount } from 'svelte';
  import { newId, usePhone } from '@/entities/phone';
  import { putPanel, type FullTicket } from '@/entities/ticket';
  import type { RepoInfo } from '@/entities/board';
  import { Refused, request } from '@/shared/api';
  import { assignByPhone } from '../api/phone';
  import { server } from '../api/write';
  import { message } from '../model/drafts';
  import { act, busyOf, refusalOf } from '../model/store.svelte';

  let { repo, ticket, names }: { repo: string; ticket: FullTicket; names: string[] } = $props();

  const listId = $props.id();
  const phone = usePhone();
  let isRead = $state(false);
  // A linked worktree: what a phone signs for it would be written in the main
  // checkout, not on the board shown.
  let isWorktree = $state(false);
  let unread = $state('');

  async function load() {
    try {
      const shown = (await request<RepoInfo[]>('/api/repos')).find((r) => r.key === repo);
      isWorktree = shown?.project !== repo;
      // read only after load: before, no phone counts and it would lock.
      if (!isWorktree && (await phone.load(repo))) await phone.read();
      isRead = true;
      unread = '';
    } catch (e) {
      unread = message(e);
    }
  }
  onMount(load);

  const access = $derived(
    !isRead ? '' : isWorktree ? 'worktree' : !phone.info?.phones.length ? 'unregistered' : phone.until === undefined ? 'locked' : 'open',
  );

  // What was typed and over which name; undefined while the box follows the ticket.
  let edit = $state<{ text: string; was: string }>();
  const text = $derived(edit?.text ?? ticket.assignee);
  // The number of a write whose outcome is unknown, kept with what it wrote:
  // pressed again, jaira carries it out once.
  let pending: { body: string; id: string } | undefined;

  async function save() {
    if (!edit || edit.text === ticket.assignee) return;
    const { id } = ticket;
    const body = { ticket: id, assignee: edit.text, was: edit.was };
    await act(repo, id, 'assignee', async () => {
      const open = await phone.read();
      if (!open) throw new Refused('The page is locked. Unlock it with Face ID and press Save again.', 'locked');
      if (pending?.body !== JSON.stringify(body)) pending = { body: JSON.stringify(body), id: newId() };
      const read = () => server.read(repo, id).then((t) => (putPanel(repo, t), t), () => undefined);
      try {
        const answer = await assignByPhone(repo, open, body, pending.id, phone.here());
        pending = edit = undefined;
        await read();
        return answer;
      } catch (e) {
        const now = await read();
        if (!(e instanceof Refused)) {
          // Only the answer was lost: the ticket carries the name.
          if (now?.assignee === body.assignee) {
            pending = edit = undefined;
            return now;
          }
          throw new Error(`jaira web did not answer (${message(e)}). It may be saved all the same; pressed again, it is written once.`);
        }
        if (e.kind !== 'busy') pending = undefined;
        // A rule of the board, somebody else's write for one: the box shows what stands now.
        if (e.status === 409 && !e.kind) edit = undefined;
        throw e;
      }
    });
  }

  const unlock = () => phone.unlock().then(() => (unread = ''), (e) => (unread = message(e)));
  const busy = $derived(busyOf(repo, ticket.id, 'assignee'));
  const error = $derived(refusalOf(repo, ticket.id, 'assignee') || unread);
</script>

<svelte:document onvisibilitychange={() => { if (document.visibilityState === 'visible') void load(); }} />

<div class="who">
  {#if access === 'open'}
    <form onsubmit={(e) => { e.preventDefault(); void save(); }}>
      <input aria-label="Assignee" list={listId} value={text} placeholder="nobody" disabled={busy}
        oninput={(e) => (edit = { text: e.currentTarget.value, was: edit?.was ?? ticket.assignee })} />
      <button class="btn sm" disabled={busy || !edit || edit.text === ticket.assignee}>{busy ? 'Saving…' : 'Save'}</button>
    </form>
    <datalist id={listId}>{#each names as name (name)}<option value={name}></option>{/each}</datalist>
  {:else}
    <span>{ticket.assignee || 'nobody'}</span>
    {#if access === 'locked'}
      <button class="btn sm" onclick={unlock} disabled={!phone.isReady}>Unlock with Face ID to change it</button>
    {:else if access === 'unregistered'}
      <span class="hint">To change it here: run 'jaira web phone add' on the computer, and type the code at /waiting over HTTPS.</span>
    {:else if access === 'worktree'}
      <span class="hint">To change it here: open the board of the main checkout.</span>
    {/if}
  {/if}
  {#if error}<p class="err" role="alert">{error}</p>{/if}
</div>

<style>
  .who { flex: 1; min-width: 0; display: flex; flex-wrap: wrap; align-items: center; gap: 0.35rem 0.5rem; }
  form { flex: 1; min-width: 0; display: flex; gap: 0.35rem; }
  input {
    flex: 1; min-width: 0; margin: 0; padding: 0.15rem 0.35rem; font: inherit; color: inherit;
    background: var(--body); border: 1px solid var(--line); border-radius: var(--r-in);
  }
  .hint { color: var(--text2); font-size: 0.85rem; }
  .err { flex-basis: 100%; margin: 0; color: var(--err-t); font-size: 0.85rem; overflow-wrap: anywhere; }
</style>
