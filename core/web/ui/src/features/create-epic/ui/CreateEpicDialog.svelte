<script lang="ts">
  import { HttpError } from '@/shared/api';
  import CreateDialog from '@/shared/ui/CreateDialog.svelte';
  import { createEpic } from '../api/create';
  import { shortName } from '../model/name';

  let { repo, oncreated, onclose }: {
    // The repository the dialog writes to, fixed while it is open.
    repo: string;
    oncreated: (name: string) => void;
    onclose: () => void;
  } = $props();

  let name = $state('');
  let typed = $state(''); // the Short name field, for a name nothing can be derived from
  let goal = $state('');
  let error = $state('');
  let busy = $state(false);

  const derived = $derived(shortName(name));
  const asks = $derived(!derived && name.trim() !== '');
  // A typed name is repaired the same way; one that cannot be goes as typed, and the server says why not.
  const short = $derived(derived || shortName(typed) || typed.trim());
  const ready = $derived(name.trim() !== '' && goal.trim() !== '' && short !== '');

  async function submit() {
    busy = true;
    error = '';
    const sent = short;
    try {
      await createEpic(repo, sent, name.trim(), goal.trim());
      oncreated(sent);
    } catch (err) {
      const e = err as Error;
      // No answer, or a success that broke off: the write may have happened.
      if (!(e instanceof HttpError) || e.status < 300) {
        const what = e instanceof HttpError ? e.message : `jaira web did not answer (${e.message})`;
        error = `${what}. The epic may already exist: look on the Epics page before you try again.`;
      } else if (e.status === 409) error = `The short name ${sent} is taken. Choose another name.`;
      else error = e.message;
    } finally {
      busy = false;
    }
  }

  const focus = (node: HTMLInputElement) => node.focus();
</script>

<CreateDialog title="Create epic" {busy} {ready} {error} onsubmit={submit} {onclose}>
  <label>Name <input class="field" bind:value={name} autocomplete="off" aria-describedby="epic-short" use:focus /></label>
  <div id="epic-short">
    {#if short}<p class="hint">Short name: <code>{short}</code></p>{/if}
  </div>
  {#if asks}
    <label>Short name <input class="field" bind:value={typed} autocomplete="off" placeholder="pay-later" aria-describedby="epic-short-why" /></label>
    <p class="hint" id="epic-short-why">The terminal knows the epic by this. Letters a to z, digits and dashes.</p>
  {/if}
  <label><span>What it should achieve <span class="hint">your teamlead writes the tickets from this</span></span>
    <textarea class="field" rows="3" bind:value={goal}></textarea>
  </label>
</CreateDialog>

<style>
  code { font-family: var(--mono); }
  #epic-short:empty { display: none; }
</style>
