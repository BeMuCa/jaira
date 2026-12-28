<script lang="ts">
  import { onMount } from 'svelte';
  import { fetchEpics, type Epic } from '@/entities/epic';
  import { newId, usePhoneAccess } from '@/entities/phone';
  import { assignToEpic } from '@/features/assign-to-epic';
  import { createByPhone, createTicket, type Created } from '@/features/edit-ticket';
  import { HttpError, Refused } from '@/shared/api';
  import { isLocalHost } from '@/shared/lib/host';
  import { message } from '@/shared/lib/message';
  import { pushFailure } from '@/shared/lib/push';
  import { say } from '@/shared/lib/toast.svelte';
  import CreateDialog from '@/shared/ui/CreateDialog.svelte';
  import { dropDraft, isUntouched, keepDraft, readDraft } from '../model/draft';
  import { body, missing } from '../model/ticket';

  let { repo, project, board, me, people, tags, onmade, onopen, onclose }: {
    // What the dialog writes to and offers, fixed while it is open.
    repo: string;
    project: string; // repo's main checkout
    board: string;
    me: string; // the preset assignee
    people: string[];
    tags: string[];
    onmade: (id: string) => void; // the ticket is written
    onopen: (id: string) => void;
    onclose: () => void;
  } = $props();

  // From outside only a registered phone writes: it signs what it sends.
  const outside = !isLocalHost();
  const signing = outside ? usePhoneAccess(() => repo, () => project) : undefined;
  const access = $derived(signing ? signing.access : 'open');

  // svelte-ignore state_referenced_locally
  let draft = $state(readDraft(repo, me, tags));
  // Nothing puts the draft back once the ticket is made.
  let isMade = false;
  $effect(() => {
    const d = $state.snapshot(draft);
    // An emptied form is a new one: the send before it is forgotten.
    if (isUntouched(d, me)) draft.sent = false;
    if (!isMade) keepDraft(repo, d, me);
  });

  let epics = $state<Epic[]>([]);
  let epicsError = $state('');
  // Sent under no number, or under one nobody knows the end of: the person is
  // asked to look.
  const look = 'The ticket may already exist: look on the board before you try again.';
  // svelte-ignore state_referenced_locally
  let error = $state(draft.sent ? `This was sent before and no answer arrived. ${look}` : '');
  let busy = $state(false);
  // What went wrong with a send, always said through here: with an earlier send
  // nobody knows the end of, no message may drop the warning. once is the
  // promise that holds only without one.
  function tell(text: string, once = '') {
    error = draft.sent ? `${text.replace(/\.$/, '')}. ${look}` : text + once;
  }
  let half = $state<{ id: string; text: string } | null>(null);

  const lacks = $derived(missing(draft));
  const hasFields = $derived(access === 'open' || access === 'locked');

  onMount(() => {
    fetchEpics(repo).then(
      (all) => {
        epics = all.filter((e) => !e.closed);
        if (!epics.some((e) => e.name === draft.epic)) draft.epic = '';
      },
      (e) => (epicsError = message(e)),
    );
  });

  // The ticket is there: the draft goes, and what did not follow it is said.
  async function made(t: { id: string; handle: string }, epic: string, into: () => Promise<string>) {
    isMade = true;
    dropDraft(repo);
    onmade(t.id);
    const failed = await into();
    if (failed) half = { id: t.id, text: `${t.handle} is created, but not put into ${epic}: ${failed}. Set the epic in the ticket${outside ? ' on the computer' : ''}.` };
    else onopen(t.id);
  }

  async function byComputer() {
    const epic = draft.epic;
    let t: { id: string; handle: string };
    const sentBefore = draft.sent;
    draft.sent = true;
    keepDraft(repo, $state.snapshot(draft), me);
    try {
      t = await createTicket(repo, body($state.snapshot(draft), board));
    } catch (e) {
      // No answer, a success that broke off or a failure inside the server:
      // the write may have happened.
      const lost = !(e instanceof HttpError) || e.status < 300 || e.status >= 500;
      const what = e instanceof HttpError ? e.message : `jaira web did not answer (${message(e)})`;
      // A refusal now says nothing about an earlier send.
      draft.sent = sentBefore || lost;
      tell(what);
      return;
    }
    await made(t, epic, async () => {
      if (!epic) return '';
      try {
        const failed = pushFailure(await assignToEpic(repo, epic, t.id));
        if (failed) say(`${t.handle} is in ${epic} here, but not pushed: ${failed}`, [], true);
        return '';
      } catch (e) {
        return message(e);
      }
    });
  }

  async function byPhone() {
    const { phone } = signing!;
    const epic = draft.epic;
    let t: Created;
    try {
      const open = await phone.read();
      if (!open) {
        tell('The page is locked. Unlock it with Face ID and press Create ticket again.');
        return;
      }
      t = await createByPhone(repo, open, { ...body($state.snapshot(draft), board), epic }, draft.id, phone.here());
    } catch (e) {
      if (!(e instanceof Refused)) {
        tell(`jaira web did not answer (${message(e)})`, '. Press Create ticket again: it is made once.');
      } else if (e.before) {
        const was = e.before as Created;
        draft.id = newId();
        onmade(was.id);
        half = { id: was.id, text: `${was.handle} is there already, with the text as it was then. What you changed is kept in this form.` };
      } else {
        // Nobody knows how it ended: after a look, it is a new one.
        if (e.kind === 'unclear') {
          draft.id = newId();
          draft.sent = true;
        }
        tell(e.message);
      }
      return;
    }
    const failed = pushFailure(t);
    if (failed) say(`${t.handle} is created here, but not pushed: ${failed}`, [], true);
    await made(t, epic, async () => t.epic_error ?? '');
  }

  async function submit() {
    busy = true;
    error = '';
    try {
      await (outside ? byPhone() : byComputer());
    } finally {
      busy = false;
    }
  }
</script>

<CreateDialog
  title="Create ticket" {busy} ready={access === 'open' && lacks.length === 0} error={error || signing?.unread || ''} missing={hasFields ? lacks.join(', ') : ''}
  made={half && { text: half.text, action: 'Open ticket', onact: () => onopen(half!.id) }}
  onsubmit={submit} {onclose}
>
  {#if access === 'unregistered'}
    <p class="hint">To create a ticket here: run 'jaira web phone add' on the computer, and type the code at /waiting over HTTPS.</p>
  {:else if access === 'worktree'}
    <p class="hint">To create a ticket here: open the board of the main checkout.</p>
  {:else if access === ''}
    <p class="hint">Loading…</p>
  {:else}
    {#if access === 'locked'}
      <button class="btn" type="button" onclick={signing!.unlock} disabled={!signing!.phone.isReady}>Unlock with Face ID to create</button>
    {/if}
    <label>Title <input class="field" bind:value={draft.title} autocomplete="off" /></label>
    <label>Goal <textarea class="field" rows="2" bind:value={draft.goal}></textarea></label>
    <label><span>Context <span class="hint">what is wrong today, for someone who reads this in weeks</span></span>
      <textarea class="field" rows="4" bind:value={draft.context}></textarea>
    </label>
    <label>Done when (one per line) <textarea class="field" rows="3" bind:value={draft.dod}></textarea></label>
    <label>Assignee <input class="field" bind:value={draft.assignee} list="new-ticket-people" autocomplete="off" /></label>
    <datalist id="new-ticket-people">{#each people as p}<option value={p}></option>{/each}</datalist>
    {#if tags.length}
      <fieldset>
        <legend>Tags</legend>
        {#each tags as tag (tag)}<label class="tick"><input type="checkbox" value={tag} bind:group={draft.tags} />{tag}</label>{/each}
      </fieldset>
    {/if}
    {#if epics.length}
      <label>Epic
        <select class="field" bind:value={draft.epic}>
          <option value="">None</option>
          {#each epics as e (e.name)}<option value={e.name}>{e.title || e.name}</option>{/each}
        </select>
      </label>
    {:else if epicsError}
      <p class="hint">The epics could not be read: {epicsError}. {draft.epic ? `The ticket goes into ${draft.epic}, as chosen before.` : 'The ticket can be created without one.'}</p>
    {/if}
  {/if}
</CreateDialog>

<style>
  fieldset { display: flex; flex-wrap: wrap; gap: 4px 12px; margin: 0; padding: 0; border: 0; min-width: 0; }
  legend { padding: 0 0 4px; font-size: 12px; font-weight: 500; }
  fieldset label.tick { display: flex; align-items: center; min-height: 28px; font-weight: 400; overflow-wrap: anywhere; }
  @media (max-width: 759px) { fieldset label.tick { min-height: 44px; } }
</style>
