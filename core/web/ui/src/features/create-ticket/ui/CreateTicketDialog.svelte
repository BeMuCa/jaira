<script lang="ts">
  import { onMount } from 'svelte';
  import { fetchEpics, type Epic } from '@/entities/epic';
  import { assignToEpic } from '@/features/assign-to-epic';
  import { createTicket } from '@/features/edit-ticket';
  import { HttpError } from '@/shared/api';
  import { message } from '@/shared/lib/message';
  import { pushFailure } from '@/shared/lib/push';
  import { say } from '@/shared/lib/toast.svelte';
  import CreateDialog from '@/shared/ui/CreateDialog.svelte';
  import { body, missing } from '../model/ticket';

  let { repo, board, me, people, tags, onmade, onopen, onclose }: {
    // What the dialog writes to and offers, fixed while it is open.
    repo: string;
    board: string;
    me: string; // the preset assignee
    people: string[];
    tags: string[];
    onmade: (id: string) => void; // the ticket is written
    onopen: (id: string) => void;
    onclose: () => void;
  } = $props();

  let title = $state('');
  let goal = $state('');
  let context = $state('');
  let dod = $state('');
  // svelte-ignore state_referenced_locally
  let assignee = $state(me);
  let chosen = $state<string[]>([]);
  let epic = $state('');
  let epics = $state<Epic[]>([]);
  let epicsError = $state('');
  let error = $state('');
  let busy = $state(false);
  let half = $state<{ id: string; text: string } | null>(null);

  const form = $derived({ title, goal, context, dod, assignee, tags: chosen });
  const lacks = $derived(missing(form));

  onMount(() => {
    fetchEpics(repo).then(
      (all) => (epics = all.filter((e) => !e.closed)),
      (e) => (epicsError = message(e)),
    );
  });

  async function submit() {
    busy = true;
    error = '';
    const into = epic;
    try {
      let t;
      try {
        t = await createTicket(repo, body($state.snapshot(form), board));
      } catch (e) {
        // No answer, a success that broke off or a failure inside the server:
        // the write may have happened.
        const lost = !(e instanceof HttpError) || e.status < 300 || e.status >= 500;
        const what = e instanceof HttpError ? e.message : `jaira web did not answer (${message(e)})`;
        error = lost ? `${what}. The ticket may already exist: look on the board before you try again.` : what;
        return;
      }
      onmade(t.id);
      if (into) {
        try {
          const failed = pushFailure(await assignToEpic(repo, into, t.id));
          if (failed) say(`${t.handle} is in ${into} here, but not pushed: ${failed}`, [], true);
        } catch (e) {
          half = { id: t.id, text: `${t.handle} is created, but not put into ${into}: ${message(e)}. Set the epic in the ticket.` };
          return;
        }
      }
      onopen(t.id);
    } finally {
      busy = false;
    }
  }

  const focus = (node: HTMLInputElement) => node.focus();
</script>

<CreateDialog
  title="Create ticket" {busy} ready={lacks.length === 0} {error} missing={lacks.join(', ')}
  made={half && { text: half.text, action: 'Open ticket', onact: () => onopen(half!.id) }}
  onsubmit={submit} {onclose}
>
  <label>Title <input class="field" bind:value={title} autocomplete="off" use:focus /></label>
  <label>Goal <textarea class="field" rows="2" bind:value={goal}></textarea></label>
  <label><span>Context <span class="hint">what is wrong today, for someone who reads this in weeks</span></span>
    <textarea class="field" rows="4" bind:value={context}></textarea>
  </label>
  <label>Done when (one per line) <textarea class="field" rows="3" bind:value={dod}></textarea></label>
  <label>Assignee <input class="field" bind:value={assignee} list="new-ticket-people" autocomplete="off" /></label>
  <datalist id="new-ticket-people">{#each people as p}<option value={p}></option>{/each}</datalist>
  {#if tags.length}
    <fieldset>
      <legend>Tags</legend>
      {#each tags as tag (tag)}<label class="tick"><input type="checkbox" value={tag} bind:group={chosen} />{tag}</label>{/each}
    </fieldset>
  {/if}
  {#if epics.length}
    <label>Epic
      <select class="field" bind:value={epic}>
        <option value="">None</option>
        {#each epics as e (e.name)}<option value={e.name}>{e.title || e.name}</option>{/each}
      </select>
    </label>
  {:else if epicsError}
    <p class="hint">The epics could not be read: {epicsError}. The ticket can be created without one.</p>
  {/if}
</CreateDialog>

<style>
  fieldset { display: flex; flex-wrap: wrap; gap: 4px 12px; margin: 0; padding: 0; border: 0; min-width: 0; }
  legend { padding: 0 0 4px; font-size: 12px; font-weight: 500; }
  fieldset label.tick { display: flex; align-items: center; min-height: 28px; font-weight: 400; overflow-wrap: anywhere; }
</style>
